package source

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	RoleUser      = "user"
	RoleAgent     = "agent"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

type Session struct {
	Agent, NativeID, Cwd, Title, Model, Branch string
	ParentUID, ParentKey                       string
	Child                                      bool
}

func (s Session) UID() string { return s.Agent + ":" + s.NativeID }

type Edit struct{ Path, Added string }

type Message struct {
	Key, Role, Text, Tool, Input string
	TS                           int64
	Edits                        []Edit
}

type Result struct {
	Key, Output string
	Failed      bool
	TS          int64
}

type Batch struct {
	Session  Session
	Messages []Message
	Results  []Result
	Offset   int64
	State    json.RawMessage
}

type File struct {
	Agent, Path string
	Size, MTime int64
}

type Parser interface {
	Agent() string
	Files() []File
	Parse(f File, offset int64, state json.RawMessage) (Batch, error)
}

func All(home string) []Parser {
	return []Parser{claude{home}, codex{home}, &agy{home: home}}
}

const maxRead = 32 << 20

func readLines(path string, offset int64, each func(at int64, line []byte)) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return offset, err
	}
	defer f.Close()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return offset, err
	}
	var buf []byte
	chunk := make([]byte, 1<<20)
	read := int64(0)
	for {
		n, err := f.Read(chunk)
		buf = append(buf, chunk[:n]...)
		read += int64(n)
		start := 0
		for {
			i := bytes.IndexByte(buf[start:], '\n')
			if i < 0 {
				break
			}
			if i > 0 {
				each(offset, buf[start:start+i])
			}
			start += i + 1
			offset += int64(i + 1)
		}
		buf = append(buf[:0], buf[start:]...)
		if errors.Is(err, io.EOF) || (read >= maxRead && start > 0) {
			return offset, nil
		}
		if err != nil {
			return offset, err
		}
	}
}

func walk(agent, root string, match func(path string) bool) []File {
	var out []File
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !match(p) {
			return nil
		}
		if st, err := d.Info(); err == nil {
			out = append(out, File{agent, p, st.Size(), st.ModTime().UnixNano()})
		}
		return nil
	})
	return out
}

func millis(s string) int64 {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return 0
	}
	return t.UnixMilli()
}

var (
	reminder = regexp.MustCompile(`(?s)<system-reminder[^>]*>.*?</system-reminder[^>]*>`)
	pasted   = regexp.MustCompile(`</?pasted_content[^>]*>`)
	image    = regexp.MustCompile(`</?image[^>]*>`)
)

func tag(s, name string) (string, bool) {
	_, rest, ok := strings.Cut(s, "<"+name+">")
	if !ok {
		return "", false
	}
	in, _, _ := strings.Cut(rest, "</"+name+">")
	return strings.TrimSpace(in), true
}

func compact(raw json.RawMessage) string {
	var b bytes.Buffer
	if json.Compact(&b, raw) != nil {
		return string(raw)
	}
	return b.String()
}

func addedLines(before, after string) string {
	old := map[string]int{}
	for _, l := range strings.Split(before, "\n") {
		old[l]++
	}
	var out []string
	for _, l := range strings.Split(after, "\n") {
		if old[l] > 0 {
			old[l]--
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

var shellWrite = regexp.MustCompile(`<<-?\s*['"\\]?\w|\bsed\s+(-\S+\s+)*(-\w*i|--in-place)|\bperl\s+-\w*i|\b(echo|printf)\b.*>|\btee\b|write_text|writeFile|\.write\(`)

func shellEdits(cmd string) []Edit {
	if e := parsePatch(cmd); e != nil {
		return e
	}
	if shellWrite.MatchString(cmd) {
		return []Edit{{"", cmd}}
	}
	return nil
}

func parsePatch(s string) []Edit {
	i := strings.Index(s, "*** Begin Patch")
	if i < 0 {
		return nil
	}
	s = s[i:]
	if nl := strings.IndexByte(s, '\n'); nl < 0 || nl > 40 {
		s = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "\t", `\"`, `"`, `\'`, `'`, "\\`", "`", `\$`, `$`).Replace(s)
	}
	var out []Edit
	var add []string
	path := ""
	flush := func() {
		if path != "" && len(add) > 0 {
			out = append(out, Edit{path, strings.Join(add, "\n")})
		}
		add = nil
	}
	for _, l := range strings.Split(s, "\n") {
		switch {
		case strings.HasPrefix(l, "*** Add File: "), strings.HasPrefix(l, "*** Update File: "):
			flush()
			_, path, _ = strings.Cut(l, ": ")
			path = strings.TrimSpace(path)
		case strings.HasPrefix(l, "*** Move to: "):
			path = strings.TrimSpace(strings.TrimPrefix(l, "*** Move to: "))
		case strings.HasPrefix(l, "*** End Patch"):
			flush()
			path = ""
		case strings.HasPrefix(l, "*** Delete File: "):
			flush()
			path = ""
		case strings.HasPrefix(l, "+") && path != "":
			add = append(add, l[1:])
		}
	}
	flush()
	return out
}
