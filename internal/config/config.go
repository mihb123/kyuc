package config

import (
	"cmp"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
)

type Config struct {
	Host        string   `json:"host,omitempty"`
	KeepDays    int      `json:"keep_days"`
	Ignore      []string `json:"ignore,omitempty"`
	RedactExtra []string `json:"redact_extra,omitempty"`
	Embedding   *bool    `json:"embedding,omitempty"`
	Threads     int      `json:"threads,omitempty"`
	AskCommand  []string `json:"ask_command,omitempty"`
	Central     string   `json:"central,omitempty"`
	Lang        string   `json:"lang,omitempty"`
}

func DataDir() string {
	if d := os.Getenv("KYUC_HOME"); d != "" {
		return d
	}
	return filepath.Join(home(), ".local", "share", "kyuc")
}

func File() string {
	if d := os.Getenv("KYUC_HOME"); d != "" {
		return filepath.Join(d, "config.json")
	}
	return filepath.Join(home(), ".config", "kyuc", "config.json")
}

func DB() string     { return filepath.Join(DataDir(), "kyuc.db") }
func Socket() string { return filepath.Join(DataDir(), "run", "kyuc.sock") }
func AskDir() string { return filepath.Join(DataDir(), "ask") }

func home() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return h
}

func Load() (Config, error) {
	c := Config{}
	b, err := os.ReadFile(File())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return c, err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &c); err != nil {
			return c, i18n.Errorf("đọc %s: %w", "read %s: %w", File(), err)
		}
	}
	if c.Host == "" {
		c.Host, _ = os.Hostname()
	}
	if c.Threads <= 0 {
		c.Threads = 2
	}
	if len(c.AskCommand) == 0 {
		c.AskCommand = []string{"claude", "-p", "--model", "claude-haiku-5-5", "--tools", "", "--no-session-persistence"}
	}
	return c, os.MkdirAll(filepath.Join(DataDir(), "run"), 0o700)
}

func Lang() i18n.Lang {
	if l, ok := i18n.Parse(os.Getenv("KYUC_LANG")); ok {
		return l
	}
	var c Config
	if b, err := os.ReadFile(File()); err == nil && json.Unmarshal(b, &c) == nil {
		if l, ok := i18n.Parse(c.Lang); ok {
			return l
		}
	}
	return i18n.FromLocale(cmp.Or(os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG")))
}

func SetCentral(host string) error { return set("central", host) }

func SetLang(l i18n.Lang) error { return set("lang", string(l)) }

func set(key, value string) error {
	raw := map[string]json.RawMessage{}
	b, err := os.ReadFile(File())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &raw); err != nil {
			return i18n.Errorf("đọc %s: %w", "read %s: %w", File(), err)
		}
	}
	delete(raw, key)
	if value != "" {
		if raw[key], err = json.Marshal(value); err != nil {
			return err
		}
	}
	if b, err = json.MarshalIndent(raw, "", "  "); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(File()), 0o700); err != nil {
		return err
	}
	tmp := File() + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, File())
}

func (c Config) EmbeddingOn() bool { return c.Embedding == nil || *c.Embedding }

func (c Config) Ignored(path string) bool {
	if path == "" {
		return false
	}
	for _, p := range append([]string{"/tmp", AskDir()}, c.Ignore...) {
		if path == p || strings.HasPrefix(path, strings.TrimSuffix(p, "/")+"/") {
			return true
		}
	}
	return false
}
