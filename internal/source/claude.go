package source

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type claude struct{ home string }

func (claude) Agent() string { return "claude" }

func (c claude) Files() []File {
	return walk("claude", filepath.Join(c.home, ".claude", "projects"), func(p string) bool { return strings.HasSuffix(p, ".jsonl") })
}

type claudeRecord struct {
	Type      string `json:"type"`
	UUID      string `json:"uuid"`
	Timestamp string `json:"timestamp"`
	Cwd       string `json:"cwd"`
	GitBranch string `json:"gitBranch"`
	IsMeta    bool   `json:"isMeta"`
	IsSummary bool   `json:"isCompactSummary"`
	AITitle   string `json:"aiTitle"`
	Title     string `json:"customTitle"`
	Origin    struct {
		Kind string `json:"kind"`
	} `json:"origin"`
	Message struct {
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type claudeBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	IsError   bool            `json:"is_error"`
	Content   json.RawMessage `json:"content"`
}

type claudeState struct {
	Asks map[string]bool `json:"asks,omitempty"`
}

func blocks(raw json.RawMessage) []claudeBlock {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return []claudeBlock{{Type: "text", Text: s}}
	}
	var b []claudeBlock
	_ = json.Unmarshal(raw, &b)
	return b
}

func (claude) Parse(f File, offset int64, state json.RawMessage) (Batch, error) {
	b := Batch{Session: claudeSession(f.Path)}
	st := claudeState{}
	_ = json.Unmarshal(state, &st)
	if st.Asks == nil {
		st.Asks = map[string]bool{}
	}
	end, err := readLines(f.Path, offset, func(_ int64, line []byte) {
		var r claudeRecord
		if json.Unmarshal(line, &r) != nil {
			return
		}
		s := &b.Session
		if r.AITitle != "" && s.Title == "" {
			s.Title = r.AITitle
		}
		if r.Title != "" {
			s.Title = r.Title
		}
		if s.Cwd == "" {
			s.Cwd = r.Cwd
		}
		if r.GitBranch != "" && r.GitBranch != "HEAD" {
			s.Branch = r.GitBranch
		}
		ts := millis(r.Timestamp)
		switch r.Type {
		case "assistant":
			if m := r.Message.Model; m != "" && !strings.HasPrefix(m, "<") {
				s.Model = m
			}
			for i, bl := range blocks(r.Message.Content) {
				switch bl.Type {
				case "text":
					if t := strings.TrimSpace(bl.Text); t != "" {
						b.Messages = append(b.Messages, Message{Key: r.UUID + "." + strconv.Itoa(i), Role: RoleAssistant, Text: t, TS: ts})
					}
				case "tool_use":
					in, edits := claudeTool(bl.Name, bl.Input)
					b.Messages = append(b.Messages, Message{Key: bl.ID, Role: RoleTool, Tool: bl.Name, Input: in, Edits: edits, TS: ts})
					if bl.Name == "AskUserQuestion" {
						st.Asks[bl.ID] = true
					}
				}
			}
		case "user":
			for i, bl := range blocks(r.Message.Content) {
				switch bl.Type {
				case "text":
					role := RoleUser
					if r.Origin.Kind == "peer" || r.Origin.Kind == "coordinator" {
						role = RoleAgent
					} else if r.IsMeta || r.IsSummary {
						continue
					}
					if t := claudeUserText(bl.Text); t != "" {
						b.Messages = append(b.Messages, Message{Key: r.UUID + "." + strconv.Itoa(i), Role: role, Text: t, TS: ts})
					}
				case "tool_result":
					out := resultText(bl.Content)
					b.Results = append(b.Results, Result{Key: bl.ToolUseID, Output: out, Failed: bl.IsError, TS: ts})
					if st.Asks[bl.ToolUseID] {
						delete(st.Asks, bl.ToolUseID)
						if bl.IsError {
							continue
						}
						b.Messages = append(b.Messages, Message{Key: bl.ToolUseID + ".answer", Role: RoleUser, Text: out, TS: ts})
					}
				}
			}
		}
	})
	b.Offset = end
	b.State, _ = json.Marshal(st)
	return b, err
}

func claudeSession(path string) Session {
	name := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	s := Session{Agent: "claude", NativeID: name}
	head, _, ok := strings.Cut(path, "/subagents/")
	if !ok {
		return s
	}
	parent := filepath.Base(head)
	s.NativeID, s.ParentUID, s.Child = parent+"/"+name, "claude:"+parent, true
	var meta struct {
		Description string `json:"description"`
		ToolUseID   string `json:"toolUseId"`
	}
	if raw, err := os.ReadFile(strings.TrimSuffix(path, ".jsonl") + ".meta.json"); err == nil {
		_ = json.Unmarshal(raw, &meta)
	}
	s.Title, s.ParentKey = meta.Description, meta.ToolUseID
	return s
}

func claudeUserText(t string) string {
	t = strings.TrimSpace(pasted.ReplaceAllString(reminder.ReplaceAllString(t, ""), ""))
	if name, ok := tag(t, "command-name"); ok {
		args, _ := tag(t, "command-args")
		if args == "" {
			return ""
		}
		return name + " " + args
	}
	for _, p := range []string{"<local-command", "<task-notification", "<bash-", "<fork-boilerplate", "[Request interrupted", "Caveat:"} {
		if strings.HasPrefix(t, p) {
			return ""
		}
	}
	return t
}

func resultText(raw json.RawMessage) string {
	var parts []string
	for _, b := range blocks(raw) {
		if b.Text != "" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func claudeTool(name string, raw json.RawMessage) (string, []Edit) {
	var in struct {
		Command  string `json:"command"`
		FilePath string `json:"file_path"`
		Old      string `json:"old_string"`
		New      string `json:"new_string"`
		Content  string `json:"content"`
		Edits    []struct {
			Old string `json:"old_string"`
			New string `json:"new_string"`
		} `json:"edits"`
	}
	_ = json.Unmarshal(raw, &in)
	switch name {
	case "Bash":
		return in.Command, shellEdits(in.Command)
	case "Read":
		return in.FilePath, nil
	case "Write":
		return in.FilePath, []Edit{{in.FilePath, in.Content}}
	case "Edit":
		return in.FilePath, []Edit{{in.FilePath, addedLines(in.Old, in.New)}}
	case "MultiEdit":
		var e []Edit
		for _, x := range in.Edits {
			e = append(e, Edit{in.FilePath, addedLines(x.Old, x.New)})
		}
		return in.FilePath, e
	}
	return compact(raw), nil
}
