package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/tailnet"
)

const (
	Port      = 7443
	dialLimit = 4 * time.Second
	retryWait = 30 * time.Second
	replyWait = time.Minute
)

var (
	ErrDown   = i18n.Errorf("không kết nối được server trung tâm", "cannot reach the central server")
	ErrDenied = i18n.Errorf("server trung tâm không nhận token, chạy lại: kyuc login", "the central server refused the token, run again: kyuc login")
	ErrOld    = i18n.Errorf("server trung tâm chưa có chức năng này, chạy kyuc update trên server", "the central server does not have this feature yet, run kyuc update on it")
)

type Missing string

func (m Missing) Error() string { return string(m) }

type Client struct {
	URL, Token string
	http       *http.Client
	mu         sync.Mutex
	downUntil  time.Time
}

func New(base, token string) *Client {
	d := net.Dialer{Timeout: dialLimit}
	t := &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: dialLimit, ResponseHeaderTimeout: replyWait, IdleConnTimeout: 90 * time.Second, MaxIdleConnsPerHost: 8}
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err == nil && strings.HasSuffix(host, tailnet.Suffix) {
			if ip, err := tailnet.IP(ctx, host); err == nil {
				addr = net.JoinHostPort(ip, port)
			}
		}
		return d.DialContext(ctx, network, addr)
	}
	return &Client{URL: base, Token: token, http: &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func Address(s string) (string, error) {
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || u.User != nil {
		return "", i18n.Errorf("địa chỉ server %q không hợp lệ", "invalid server address %q", s)
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && (u.Scheme != "http" || ip == nil || !ip.IsLoopback()) {
		return "", i18n.Errorf("địa chỉ server phải là https", "the server address must be https")
	}
	if u.Port() == "" && strings.HasSuffix(u.Hostname(), tailnet.Suffix) {
		u.Host = fmt.Sprintf("%s:%d", u.Hostname(), Port)
	}
	return u.Scheme + "://" + u.Host, nil
}

type failure struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func (c *Client) Do(ctx context.Context, method, path string, body io.Reader, out any) error {
	c.mu.Lock()
	wait := time.Now().Before(c.downUntil)
	c.mu.Unlock()
	if wait {
		return ErrDown
	}
	req, err := http.NewRequestWithContext(ctx, method, c.URL+withLang(path), body)
	if err != nil {
		return err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return c.down(ctx, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return c.refused(ctx, res)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return c.down(ctx, err)
	}
	return nil
}

func withLang(path string) string {
	if strings.Contains(path, "lang=") {
		return path
	}
	mark := "?"
	if strings.Contains(path, "?") {
		mark = "&"
	}
	return path + mark + "lang=" + string(i18n.Current())
}

func (c *Client) down(ctx context.Context, err error) error {
	if ctx.Err() == nil {
		c.mu.Lock()
		c.downUntil = time.Now().Add(retryWait)
		c.mu.Unlock()
	}
	return fmt.Errorf("%w: %w", ErrDown, err)
}

func (c *Client) refused(ctx context.Context, res *http.Response) error {
	b, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return c.down(ctx, err)
	}
	var f failure
	known := json.Unmarshal(b, &f) == nil && f.Error != ""
	switch {
	case res.StatusCode >= 500 && !known:
		return c.down(ctx, errors.New(res.Status))
	case res.StatusCode == http.StatusUnauthorized:
		return ErrDenied
	case f.Code == "no_op" || !known:
		return ErrOld
	case res.StatusCode == http.StatusNotFound:
		return Missing(f.Error)
	}
	return errors.New(f.Error)
}

func (c *Client) Call(ctx context.Context, path string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return c.Do(ctx, http.MethodPost, path, bytes.NewReader(b), out)
}

type Hello struct {
	App     string `json:"app"`
	Version string `json:"version"`
}

func Probe(ctx context.Context, base string) (Hello, error) {
	var h Hello
	ctx, cancel := context.WithTimeout(ctx, dialLimit)
	defer cancel()
	if err := New(base, "").Do(ctx, http.MethodGet, "/auth/hello", nil, &h); err != nil {
		return h, err
	}
	if h.App != "kyuc" {
		return h, i18n.Errorf("%s không phải server kyuc", "%s is not a kyuc server", base)
	}
	return h, nil
}

func Discover(ctx context.Context) ([]string, error) {
	nodes, err := tailnet.Machines(ctx)
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var found []string
	for _, n := range nodes {
		wg.Go(func() {
			base := fmt.Sprintf("https://%s:%d", n.Name, Port)
			if _, err := Probe(ctx, base); err == nil {
				mu.Lock()
				defer mu.Unlock()
				found = append(found, base)
			}
		})
	}
	wg.Wait()
	return found, nil
}
