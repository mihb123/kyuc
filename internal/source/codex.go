package source

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
)

type codex struct{ home string }

func (codex) Agent() string { return "codex" }

func (c codex) Files() []File {
	ok := func(p string) bool { return strings.HasSuffix(p, ".jsonl") }
	return append(walk("codex", filepath.Join(c.home, ".codex", "sessions"), ok), walk("codex", filepath.Join(c.home, ".codex", "archived_sessions"), ok)...)
}

type codexState struct {
	Session Session         `json:"session"`
	Asks    map[string]bool `json:"asks,omitempty"`
}

type codexPayload struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Role      string          `json:"role"`
	Cwd       string          `json:"cwd"`
	Model     string          `json:"model"`
	Name      string          `json:"name"`
	CallID    string          `json:"call_id"`
	Arguments string          `json:"arguments"`
	Input     string          `json:"input"`
	Output    json.RawMessage `json:"output"`
	Source    json.RawMessage `json:"source"`
	Git       struct {
		Branch string `json:"branch"`
	} `json:"git"`
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

func (codex) Parse(f File, offset int64, state json.RawMessage) (Batch, error) {
	st := codexState{}
	_ = json.Unmarshal(state, &st)
	if st.Asks == nil {
		st.Asks = map[string]bool{}
	}
	s := &st.Session
	if s.NativeID == "" {
		name := strings.TrimSuffix(filepath.Base(f.Path), ".jsonl")
		s.Agent, s.NativeID = "codex", name[max(0, len(name)-36):]
	}
	b := Batch{}
	metaSeen := s.Cwd != ""
	end, err := readLines(f.Path, offset, func(at int64, line []byte) {
		var r struct {
			Timestamp string       `json:"timestamp"`
			Type      string       `json:"type"`
			Payload   codexPayload `json:"payload"`
		}
		if json.Unmarshal(line, &r) != nil {
			return
		}
		p, ts := r.Payload, millis(r.Timestamp)
		key := func(id string) string {
			if id != "" {
				return id
			}
			return "@" + strconv.FormatInt(at, 10)
		}
		switch r.Type {
		case "session_meta":
			if !metaSeen {
				metaSeen = true
				if p.ID != "" {
					s.NativeID = p.ID
				}
				s.Cwd, s.Branch = p.Cwd, p.Git.Branch
				codexSource(s, p.Source)
			}
		case "turn_context":
			s.Model = p.Model
			if s.Cwd == "" {
				s.Cwd = p.Cwd
			}
		case "response_item":
			switch p.Type {
			case "message":
				role := map[string]string{"user": RoleUser, "assistant": RoleAssistant}[p.Role]
				if role == "" {
					return
				}
				for i, c := range p.Content {
					t := strings.TrimSpace(c.Text)
					if role == RoleUser {
						t = codexUserText(t)
					}
					if t != "" {
						b.Messages = append(b.Messages, Message{Key: key(p.ID) + "." + strconv.Itoa(i), Role: role, Text: t, TS: ts})
					}
				}
			case "function_call", "custom_tool_call":
				in, edits := codexTool(p)
				b.Messages = append(b.Messages, Message{Key: key(p.CallID), Role: RoleTool, Tool: p.Name, Input: in, Edits: edits, TS: ts})
				if strings.HasPrefix(p.Name, "request_user_input") {
					st.Asks[p.CallID] = true
				}
			case "function_call_output", "custom_tool_call_output":
				out := codexOutput(p.Output)
				b.Results = append(b.Results, Result{Key: p.CallID, Output: out, TS: ts})
				if st.Asks[p.CallID] {
					delete(st.Asks, p.CallID)
					b.Messages = append(b.Messages, Message{Key: p.CallID + ".answer", Role: RoleUser, Text: out, TS: ts})
				}
			}
		}
	})
	b.Session, b.Offset = *s, end
	b.State, _ = json.Marshal(st)
	return b, err
}

func codexSource(s *Session, raw json.RawMessage) {
	var v struct {
		Subagent json.RawMessage `json:"subagent"`
	}
	if json.Unmarshal(raw, &v) != nil || len(v.Subagent) == 0 {
		return
	}
	s.Child = true
	var sub struct {
		Spawn struct {
			Parent   string `json:"parent_thread_id"`
			Nickname string `json:"agent_nickname"`
			Path     string `json:"agent_path"`
		} `json:"thread_spawn"`
	}
	if json.Unmarshal(v.Subagent, &sub) == nil && sub.Spawn.Parent != "" {
		s.ParentUID = "codex:" + sub.Spawn.Parent
		s.Title = strings.TrimSpace(sub.Spawn.Nickname + " " + sub.Spawn.Path)
	}
}

func codexUserText(t string) string {
	t = strings.TrimSpace(image.ReplaceAllString(t, ""))
	for _, p := range []string{"# AGENTS.md instructions", "<environment_context", "<user_instructions", "<INSTRUCTIONS", "<skill>", "<turn_aborted", "<codex_internal", "<recommended_plugins", "<user_action", "<permissions"} {
		if strings.HasPrefix(t, p) {
			return ""
		}
	}
	return t
}

func codexTool(p codexPayload) (string, []Edit) {
	in := p.Input
	if in == "" {
		in = p.Arguments
	}
	var a struct {
		Cmd     string          `json:"cmd"`
		Command json.RawMessage `json:"command"`
	}
	if json.Unmarshal([]byte(in), &a) == nil {
		if a.Cmd != "" {
			in = a.Cmd
		} else if len(a.Command) > 0 {
			var parts []string
			if json.Unmarshal(a.Command, &parts) == nil {
				in = strings.Join(parts, " ")
			}
		}
	}
	return in, shellEdits(in)
}

func codexOutput(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return resultText(raw)
	}
	var o struct {
		Output string `json:"output"`
	}
	if json.Unmarshal([]byte(s), &o) == nil && o.Output != "" {
		return o.Output
	}
	return s
}
