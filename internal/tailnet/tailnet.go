package tailnet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/i18n"
)

const Suffix = ".ts.net"

type Node struct {
	Name  string
	IP    string
	Login string
	Tags  []string
}

func (n Node) Short() string {
	short, _, _ := strings.Cut(n.Name, ".")
	return short
}

func (n Node) Domain() string {
	_, domain, _ := strings.Cut(n.Name, ".")
	return domain
}

func (n Node) Owner() string {
	if len(n.Tags) > 0 {
		return strings.Join(n.Tags, ",")
	}
	return n.Login
}

func (n Node) Allowed(self Node, list []string) bool {
	if n.Name == "" || n.Domain() != self.Domain() {
		return false
	}
	if len(n.Tags) > 0 {
		return slices.ContainsFunc(n.Tags, func(t string) bool { return slices.Contains(list, t) })
	}
	return n.Login != "" && slices.ContainsFunc(list, func(s string) bool { return strings.EqualFold(s, n.Login) })
}

type peer struct {
	HostName     string
	DNSName      string
	OS           string
	Online       bool
	UserID       int64
	Tags         []string
	TailscaleIPs []string
}

type state struct {
	Self *peer
	Peer map[string]peer
	User map[string]struct{ LoginName string }
}

func run(ctx context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "tailscale", args...).Output()
	if errors.Is(err, exec.ErrNotFound) {
		return nil, i18n.Errorf("máy này chưa cài Tailscale", "Tailscale is not installed on this machine")
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, fmt.Errorf("tailscale %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
	}
	return out, err
}

func (s state) node(p peer) Node {
	n := Node{Name: strings.TrimSuffix(p.DNSName, "."), Tags: p.Tags, Login: s.User[fmt.Sprint(p.UserID)].LoginName}
	if len(p.TailscaleIPs) > 0 {
		n.IP = p.TailscaleIPs[0]
	}
	return n
}

func read(ctx context.Context) (state, error) {
	var s state
	out, err := run(ctx, "status", "--json")
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(out, &s); err != nil {
		return s, fmt.Errorf("tailscale status: %w", err)
	}
	if s.Self == nil || s.Self.DNSName == "" {
		return s, i18n.Errorf("Tailscale chưa đăng nhập, hoặc tailnet chưa bật MagicDNS", "Tailscale is not signed in, or the tailnet has no MagicDNS")
	}
	return s, nil
}

func Self(ctx context.Context) (Node, error) {
	s, err := read(ctx)
	if err != nil {
		return Node{}, err
	}
	return s.node(*s.Self), nil
}

func Machines(ctx context.Context) ([]Node, error) {
	s, err := read(ctx)
	if err != nil {
		return nil, err
	}
	out := []Node{s.node(*s.Self)}
	for _, p := range s.Peer {
		if p.Online && p.OS != "iOS" && p.OS != "android" && p.DNSName != "" {
			out = append(out, s.node(p))
		}
	}
	return out, nil
}

func WhoIs(ctx context.Context, ip string) (Node, error) {
	out, err := run(ctx, "whois", "--json", ip)
	if err != nil {
		return Node{}, err
	}
	var v struct {
		Node struct {
			Name string
			Tags []string
		}
		UserProfile struct{ LoginName string }
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return Node{}, fmt.Errorf("tailscale whois: %w", err)
	}
	return Node{Name: strings.TrimSuffix(v.Node.Name, "."), IP: ip, Login: v.UserProfile.LoginName, Tags: v.Node.Tags}, nil
}

func IP(ctx context.Context, name string) (string, error) {
	s, err := read(ctx)
	if err != nil {
		return "", err
	}
	if n := s.node(*s.Self); strings.EqualFold(n.Name, name) {
		return n.IP, nil
	}
	for _, p := range s.Peer {
		if n := s.node(p); n.IP != "" && strings.EqualFold(n.Name, name) {
			return n.IP, nil
		}
	}
	return "", i18n.Errorf("mạng Tailscale không có máy %s", "no machine %s on the Tailscale network", name)
}

func serveArgs(port int, target ...string) []string {
	return append([]string{"serve", "--bg", "--yes", fmt.Sprintf("--https=%d", port)}, target...)
}

func Serve(ctx context.Context, port int, socket string) error {
	return change(ctx, serveArgs(port, "unix:"+socket))
}

func Unserve(ctx context.Context, port int) error {
	return change(ctx, serveArgs(port, "off"))
}

func change(ctx context.Context, args []string) error {
	out, err := exec.CommandContext(ctx, "tailscale", args...).CombinedOutput()
	if err == nil {
		return nil
	}
	text := strings.TrimSpace(string(out))
	if !strings.Contains(strings.ToLower(text), "access denied") {
		return fmt.Errorf("tailscale serve: %w: %s", err, text)
	}
	args = append([]string{"tailscale"}, args...)
	fmt.Fprintln(os.Stderr, i18n.T("cần quyền root, chạy: sudo", "root is needed, running: sudo"), strings.Join(args, " "))
	cmd := exec.CommandContext(ctx, "sudo", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stderr, os.Stderr
	return cmd.Run()
}
