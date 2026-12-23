package source

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type agy struct {
	home  string
	mtime int64
	cwds  map[string]string
}

func (*agy) Agent() string { return "agy" }

func (a *agy) Files() []File {
	root := filepath.Join(a.home, ".gemini")
	var out []File
	for _, app := range []string{"antigravity-cli", "antigravity", "antigravity-ide"} {
		dirs, _ := filepath.Glob(filepath.Join(root, app, "brain", "*", ".system_generated", "logs"))
		for _, d := range dirs {
			for _, n := range []string{"transcript_full.jsonl", "transcript.jsonl"} {
				if st, err := os.Stat(filepath.Join(d, n)); err == nil {
					out = append(out, File{"agy", filepath.Join(d, n), st.Size(), st.ModTime().UnixNano()})
					break
				}
			}
		}
	}
	return out
}

type agyState struct {
	Session Session  `json:"session"`
	Pending []string `json:"pending,omitempty"`
}

type agyRecord struct {
	Step      int    `json:"step_index"`
	Source    string `json:"source"`
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
	Content   string `json:"content"`
	Model     string `json:"model"`
	ExitCode  *int   `json:"exit_code"`
	Calls     []struct {
		Name string                     `json:"name"`
		Args map[string]json.RawMessage `json:"args"`
	} `json:"tool_calls"`
}

func (a *agy) Parse(f File, offset int64, state json.RawMessage) (Batch, error) {
	st := agyState{}
	_ = json.Unmarshal(state, &st)
	s := &st.Session
	if s.NativeID == "" {
		dir := filepath.Dir(filepath.Dir(filepath.Dir(f.Path)))
		s.Agent, s.NativeID = "agy", filepath.Base(dir)
		s.Cwd = a.workspace(filepath.Dir(filepath.Dir(dir)), s.NativeID)
	}
	b := Batch{}
	end, err := readLines(f.Path, offset, func(_ int64, line []byte) {
		var r agyRecord
		if json.Unmarshal(line, &r) != nil {
			return
		}
		ts, key := millis(r.CreatedAt), "s"+strconv.Itoa(r.Step)
		if r.Model != "" {
			s.Model = r.Model
		}
		switch {
		case r.Type == "USER_INPUT":
			st.Pending = nil
			t, ok := tag(r.Content, "USER_REQUEST")
			if !ok {
				t = strings.TrimSpace(r.Content)
			}
			if t != "" {
				b.Messages = append(b.Messages, Message{Key: key, Role: RoleUser, Text: t, TS: ts})
			}
		case r.Type == "PLANNER_RESPONSE":
			st.Pending = nil
			if t := strings.TrimSpace(r.Content); t != "" {
				b.Messages = append(b.Messages, Message{Key: key, Role: RoleAssistant, Text: t, TS: ts})
			}
			for i, c := range r.Calls {
				k := key + "." + strconv.Itoa(i)
				in, edits := agyTool(c.Name, c.Args)
				if s.Cwd == "" {
					s.Cwd = a.guess(c.Args)
				}
				b.Messages = append(b.Messages, Message{Key: k, Role: RoleTool, Tool: c.Name, Input: in, Edits: edits, TS: ts})
				st.Pending = append(st.Pending, k)
			}
		case r.Source == "MODEL" && len(st.Pending) > 0:
			b.Results = append(b.Results, Result{Key: st.Pending[0], Output: r.Content, Failed: r.ExitCode != nil && *r.ExitCode != 0, TS: ts})
			st.Pending = st.Pending[1:]
		}
	})
	b.Session, b.Offset = *s, end
	b.State, _ = json.Marshal(st)
	return b, err
}

func (a *agy) guess(args map[string]json.RawMessage) string {
	dir := arg(args, "Cwd")
	if dir == "" {
		if p := arg(args, "TargetFile", "Path", "AbsolutePath"); p != "" {
			dir = filepath.Dir(p)
		}
	}
	rel, err := filepath.Rel(a.home, dir)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || strings.HasPrefix(rel, ".gemini") {
		return ""
	}
	return dir
}

func arg(m map[string]json.RawMessage, names ...string) string {
	for _, n := range names {
		var s string
		if json.Unmarshal(m[n], &s) != nil || s == "" {
			continue
		}
		var inner string
		if strings.HasPrefix(s, `"`) && json.Unmarshal([]byte(s), &inner) == nil {
			return inner
		}
		return s
	}
	return ""
}

func argList(raw json.RawMessage, out any) {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		raw = json.RawMessage(s)
	}
	_ = json.Unmarshal(raw, out)
}

func agyTool(name string, a map[string]json.RawMessage) (string, []Edit) {
	path := arg(a, "TargetFile", "Path", "AbsolutePath")
	switch name {
	case "run_command":
		cmd := arg(a, "CommandLine")
		return cmd, shellEdits(cmd)
	case "write_file", "write_to_file":
		return path, []Edit{{path, arg(a, "Content", "CodeContent")}}
	case "replace_file_content":
		return path, []Edit{{path, addedLines(arg(a, "TargetContent"), arg(a, "ReplacementContent"))}}
	case "edit_file", "multi_replace_file_content":
		var chunks []struct {
			Target      string
			Content     string `json:"TargetContent"`
			Replacement string
			New         string `json:"ReplacementContent"`
		}
		argList(a["Edits"], &chunks)
		if len(chunks) == 0 {
			argList(a["ReplacementChunks"], &chunks)
		}
		var e []Edit
		for _, c := range chunks {
			e = append(e, Edit{path, addedLines(c.Target+c.Content, c.Replacement+c.New)})
		}
		return path, e
	case "read_file", "view_file":
		return path, nil
	}
	raw, _ := json.Marshal(a)
	return string(raw), nil
}

var fileURI = regexp.MustCompile(`file://(/[^\x00-\x1f"]*)`)

func (a *agy) workspace(app, id string) string {
	meta := filepath.Join(a.home, ".gemini", "antigravity-cli", "cache", "conversation_metadata.json")
	if st, err := os.Stat(meta); err == nil && st.ModTime().UnixNano() != a.mtime {
		a.mtime, a.cwds = st.ModTime().UnixNano(), map[string]string{}
		var v struct {
			Conversations map[string]struct {
				Summary struct{ WorkspaceURIs []string } `json:"summary"`
			} `json:"conversations"`
		}
		if raw, err := os.ReadFile(meta); err == nil && json.Unmarshal(raw, &v) == nil {
			for k, c := range v.Conversations {
				if len(c.Summary.WorkspaceURIs) > 0 {
					a.cwds[k] = uriPath(c.Summary.WorkspaceURIs[0])
				}
			}
		}
	}
	if c := a.cwds[id]; c != "" {
		return c
	}
	for _, dir := range []string{app, filepath.Join(a.home, ".gemini", "antigravity-cli"), filepath.Join(a.home, ".gemini", "antigravity")} {
		p := filepath.Join(dir, "conversations", id+".db")
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if c := workspaceFromDB(p); c != "" {
			return c
		}
	}
	return ""
}

func workspaceFromDB(path string) string {
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?mode=ro", url.PathEscape(path)))
	if err != nil {
		return ""
	}
	defer db.Close()
	var blob []byte
	if db.QueryRowContext(context.Background(), `SELECT data FROM trajectory_metadata_blob WHERE id = 'main'`).Scan(&blob) != nil {
		return ""
	}
	if m := fileURI.FindSubmatch(blob); m != nil {
		return uriPath("file://" + string(m[1]))
	}
	return ""
}

func uriPath(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return strings.TrimPrefix(s, "file://")
	}
	return u.Path
}
