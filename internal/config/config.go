package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Host        string   `json:"host,omitempty"`
	KeepDays    int      `json:"keep_days"`
	Ignore      []string `json:"ignore,omitempty"`
	RedactExtra []string `json:"redact_extra,omitempty"`
	Embedding   *bool    `json:"embedding,omitempty"`
	Threads     int      `json:"threads,omitempty"`
	AskCommand  []string `json:"ask_command,omitempty"`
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
			return c, fmt.Errorf("đọc %s: %w", File(), err)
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
