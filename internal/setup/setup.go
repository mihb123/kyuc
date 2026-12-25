package setup

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
)

//go:embed kyuc.service
var unit string

//go:embed SKILL.md
var skillVI string

//go:embed SKILL.en.md
var skillEN string

//go:embed guide.md
var guideVI string

//go:embed guide.en.md
var guideEN string

const (
	startMark = "<!-- KYUC_START -->"
	endMark   = "<!-- KYUC_END -->"
)

func section() string { return startMark + "\n" + i18n.T(guideVI, guideEN) + endMark + "\n" }

type Installer struct {
	Home string
	Bin  string
	GPU  bool
	Log  func(format string, args ...any)
}

func (i Installer) Agents() []string {
	var out []string
	for _, a := range []struct{ name, dir string }{{"claude", ".claude"}, {"codex", ".codex"}, {"agy", ".gemini"}} {
		if _, err := os.Stat(filepath.Join(i.Home, a.dir)); err == nil {
			out = append(out, a.name)
		}
	}
	return out
}

func (i Installer) Install(ctx context.Context, agents []string) error {
	done := map[string]bool{}
	for _, a := range agents {
		if err := i.mcp(ctx, a, true); err != nil {
			return fmt.Errorf("%s: %w", a, err)
		}
		if err := i.instructions(a, section(), done); err != nil {
			return fmt.Errorf("%s: %w", a, err)
		}
		if err := i.skill(a, true, done); err != nil {
			return fmt.Errorf("%s: %w", a, err)
		}
	}
	return nil
}

func (i Installer) Uninstall(ctx context.Context, agents []string) error {
	done := map[string]bool{}
	var errs []error
	for _, a := range agents {
		errs = append(errs, i.mcp(ctx, a, false), i.instructions(a, "", done), i.skill(a, false, done))
	}
	return errors.Join(errs...)
}

func (i Installer) mcp(ctx context.Context, agent string, add bool) error {
	if err := i.server(ctx, agent, "kyuc", []string{i.Bin, "mcp"}, add); err != nil {
		return err
	}
	return i.server(ctx, agent, "kyuc-central", nil, false)
}

func (i Installer) server(ctx context.Context, agent, name string, argv []string, add bool) error {
	if agent == "agy" {
		return i.agyMCP(name, argv, add)
	}
	args := []string{"mcp", "remove", name}
	if agent == "claude" {
		args = []string{"mcp", "remove", "-s", "user", name}
	}
	err := exec.CommandContext(ctx, agent, args...).Run()
	if !add {
		if err != nil && name == "kyuc" {
			i.Log(i18n.T("%s: chưa đăng ký MCP kyuc", "%s: the kyuc MCP server was not registered"), agent)
		}
		return nil
	}
	args = []string{"mcp", "add", name, "--"}
	if agent == "claude" {
		args = []string{"mcp", "add", "-s", "user", name, "--"}
	}
	args = append(args, argv...)
	if out, err := exec.CommandContext(ctx, agent, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	i.Log(i18n.T("%s: đã đăng ký MCP %s", "%s: registered MCP server %s"), agent, name)
	return nil
}

func (i Installer) agyMCP(name string, argv []string, add bool) error {
	path := filepath.Join(i.Home, ".gemini", "config", "mcp_config.json")
	cfg := map[string]any{}
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	servers, _ := cfg["mcpServers"].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	if add {
		servers[name] = map[string]any{"command": argv[0], "args": argv[1:]}
	} else if _, ok := servers[name]; ok {
		delete(servers, name)
	} else {
		return nil
	}
	cfg["mcpServers"] = servers
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	i.Log(i18n.T("agy: MCP %s trong %s", "agy: MCP server %s in %s"), name, path)
	return write(path, append(b, '\n'))
}

func (i Installer) guide(agent string) string {
	return map[string]string{
		"claude": filepath.Join(i.Home, ".claude", "CLAUDE.md"),
		"codex":  filepath.Join(i.Home, ".codex", "AGENTS.md"),
		"agy":    filepath.Join(i.Home, ".gemini", "GEMINI.md"),
	}[agent]
}

func (i Installer) Connected() []string { return i.having(startMark) }

func (i Installer) InVietnamese() bool {
	title, _, _ := strings.Cut(guideVI, "\n")
	return len(i.having(startMark+"\n"+title)) > 0
}

func (i Installer) having(text string) []string {
	var out []string
	for _, a := range i.Agents() {
		if b, err := os.ReadFile(i.guide(a)); err == nil && strings.Contains(string(b), text) {
			out = append(out, a)
		}
	}
	return out
}

func (i Installer) skill(agent string, add bool, done map[string]bool) error {
	dir := map[string]string{
		"claude": filepath.Join(i.Home, ".claude", "skills"),
		"codex":  filepath.Join(i.Home, ".codex", "skills"),
		"agy":    filepath.Join(i.Home, ".gemini", "config", "skills"),
	}[agent]
	if dir == "" {
		return nil
	}
	if _, err := os.Stat(dir); agent == "codex" && err != nil {
		dir = filepath.Join(i.Home, ".agents", "skills")
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	path := filepath.Join(dir, "kyuc", "SKILL.md")
	if done[path] {
		return nil
	}
	done[path] = true
	if add {
		i.Log("%s: skill %s", agent, path)
		return write(path, []byte(i18n.T(skillVI, skillEN)))
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	_ = os.Remove(filepath.Dir(path))
	return nil
}

func (i Installer) instructions(agent, body string, done map[string]bool) error {
	path := i.guide(agent)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if done[path] {
		return nil
	}
	done[path] = true
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	next, err := replaceSection(string(raw), body)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if next == string(raw) {
		return nil
	}
	i.Log(i18n.T("%s: hướng dẫn trong %s", "%s: guidance in %s"), agent, path)
	return write(path, []byte(next))
}

func replaceSection(doc, body string) (string, error) {
	head, rest, ok := strings.Cut(doc, startMark)
	if !ok {
		if body == "" {
			return doc, nil
		}
		if doc = strings.TrimRight(doc, "\n"); doc != "" {
			doc += "\n\n"
		}
		return doc + body, nil
	}
	_, tail, ok := strings.Cut(rest, endMark)
	if !ok {
		return "", i18n.Errorf("thiếu dấu KYUC_END, sửa tay rồi chạy lại", "the KYUC_END mark is missing, fix it by hand and run again")
	}
	if body == "" {
		return strings.TrimRight(head, "\n") + "\n" + strings.TrimLeft(tail, "\n"), nil
	}
	return head + body + strings.TrimPrefix(tail, "\n"), nil
}

func write(path string, b []byte) error {
	mode := fs.FileMode(0o644)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".kyuc.tmp"
	if err := os.WriteFile(tmp, b, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (i Installer) Service(ctx context.Context) error {
	path := filepath.Join(i.Home, ".config", "systemd", "user", "kyuc.service")
	memory := "1200M"
	if i.GPU {
		memory = "6G"
	}
	if err := write(path, []byte(strings.NewReplacer("__BIN__", i.Bin, "__MEMORY__", memory, "__ABOUT__", i18n.T("lưu và lập chỉ mục lịch sử chat của agent", "save and index agent chat history")).Replace(unit))); err != nil {
		return err
	}
	if err := systemctl(ctx, "daemon-reload"); err != nil {
		return err
	}
	if err := systemctl(ctx, "enable", "-q", "kyuc"); err != nil {
		return err
	}
	i.Log("systemd: %s", path)
	i.warnLinger()
	return i.Restart(ctx)
}

func (i Installer) warnLinger() {
	u, err := user.Current()
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join("/var/lib/systemd/linger", u.Username)); errors.Is(err, fs.ErrNotExist) {
		i.Log(i18n.T("systemd: kyuc sẽ dừng khi bạn thoát hết phiên đăng nhập; để chạy liên tục: sudo loginctl enable-linger %s", "systemd: kyuc stops when you log out of every session; to keep it running: sudo loginctl enable-linger %s"), u.Username)
	}
}

func (i Installer) Restart(ctx context.Context) error { return systemctl(ctx, "restart", "kyuc") }

func systemctl(ctx context.Context, args ...string) error {
	out, err := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl --user %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (i Installer) RemoveService(ctx context.Context) error {
	path := filepath.Join(i.Home, ".config", "systemd", "user", "kyuc.service")
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	if out, err := exec.CommandContext(ctx, "systemctl", "--user", "disable", "--now", "kyuc").CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return os.Remove(path)
}
