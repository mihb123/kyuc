package web

import (
	"bytes"
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
)

//go:embed all:dist
var dist embed.FS

const (
	portKey  = "web_port"
	tokenKey = "web_token"
	policy   = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
)

func Run(ctx context.Context, a *app.App, host string, port int, ready func(link string, port int)) error {
	l, err := listen(ctx, a, host, port)
	if err != nil {
		return err
	}
	token, err := token(ctx, a)
	if err != nil {
		return errors.Join(err, l.Close())
	}
	h, err := handler(a, host, token)
	if err != nil {
		return errors.Join(err, l.Close())
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	stop := context.AfterFunc(ctx, func() {
		end, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		if srv.Shutdown(end) != nil {
			_ = srv.Close()
		}
	})
	defer stop()
	_, p, err := net.SplitHostPort(l.Addr().String())
	if err != nil {
		return errors.Join(err, l.Close())
	}
	n, err := strconv.Atoi(p)
	if err != nil {
		return errors.Join(err, l.Close())
	}
	ready("http://"+net.JoinHostPort(host, p)+"/?t="+token, n)
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func listen(ctx context.Context, a *app.App, host string, port int) (net.Listener, error) {
	var lc net.ListenConfig
	at := func(p string) (net.Listener, error) { return lc.Listen(ctx, "tcp", net.JoinHostPort(host, p)) }
	if port > 0 {
		return at(strconv.Itoa(port))
	}
	saved, err := a.Store.Meta(ctx, portKey)
	if err != nil {
		return nil, err
	}
	if saved != "" {
		if l, err := at(saved); err == nil {
			return l, nil
		}
	}
	l, err := at("0")
	if err != nil {
		return nil, err
	}
	_, p, err := net.SplitHostPort(l.Addr().String())
	if err == nil {
		err = a.Store.SetMeta(ctx, portKey, p)
	}
	if err != nil {
		return nil, errors.Join(err, l.Close())
	}
	return l, nil
}

func token(ctx context.Context, a *app.App) (string, error) {
	t, err := a.Store.Meta(ctx, tokenKey)
	if err != nil || t != "" {
		return t, err
	}
	t = store.NewUID() + store.NewUID()
	return t, a.Store.SetMeta(ctx, tokenKey, t)
}

type Me struct {
	Local    bool   `json:"local"`
	SignedIn bool   `json:"signed_in"`
	Central  string `json:"central"`
	Name     string `json:"name"`
	Owner    string `json:"owner"`
	Token    string `json:"token"`
	Guest    string `json:"guest"`
	Allowed  bool   `json:"allowed"`
}

func handler(a *app.App, host, token string) (http.Handler, error) {
	files, err := Pages()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", files)
	mux.Handle("GET /api/", API(a))
	mux.HandleFunc("GET /auth/me", func(w http.ResponseWriter, r *http.Request) {
		me := Me{Local: true, SignedIn: true}
		if a.Central != nil {
			me.Central = a.Central.URL
		}
		Reply(w, r, me, nil)
	})
	return guard(mux, host, token), nil
}

func Pages() (http.Handler, error) {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	return pages(files), nil
}

func API(a *app.App) http.Handler {
	mux := http.NewServeMux()
	for path, e := range routes(a) {
		mux.HandleFunc("GET /api/"+path, func(w http.ResponseWriter, r *http.Request) {
			if e.central {
				if raw, err := a.Fetch(r.Context(), r.URL.Path, r.URL.RawQuery); err != nil || raw != nil {
					Reply(w, r, raw, err)
					return
				}
			}
			v, err := e.run(r.Context(), r.URL.Query())
			Reply(w, r, v, err)
		})
	}
	return mux
}

func Secure(h http.Header) {
	h.Set("Content-Security-Policy", policy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
}

func pages(files fs.FS) http.Handler {
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if strings.HasPrefix(path, "assets/") {
			w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		} else if _, err := fs.Stat(files, path); err != nil || path == "" {
			index, err := fs.ReadFile(files, "index.html")
			if err != nil {
				http.Error(w, i18n.T("bản này chưa có giao diện, chạy make web rồi build lại", "this build has no web page, run make web and build again"), http.StatusNotImplemented)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(bytes.Replace(index, []byte(`<html lang="vi">`), []byte(`<html lang="`+string(i18n.Current())+`">`), 1))
			return
		}
		server.ServeHTTP(w, r)
	})
}

func guard(next http.Handler, host, token string) http.Handler {
	same := func(s string) bool { return subtle.ConstantTimeCompare([]byte(s), []byte(token)) == 1 }
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		Secure(w.Header())
		if !trusted(r.Host, host) {
			http.Error(w, i18n.T("tên miền không được phép", "host name not allowed"), http.StatusForbidden)
			return
		}
		if t := r.URL.Query().Get("t"); r.URL.Path == "/" && same(t) {
			http.SetCookie(w, &http.Cookie{Name: "kyuc", Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 180 * 24 * 3600})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if c, err := r.Cookie("kyuc"); err != nil || !same(c.Value) {
			http.Error(w, i18n.T("Hãy mở bằng link có khoá mà lệnh kyuc web in ra.", "Open the link with the key that kyuc web printed."), http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func trusted(header, host string) bool {
	u, err := url.Parse("http://" + header)
	if err != nil {
		return false
	}
	name := u.Hostname()
	return name == "localhost" || name == host || net.ParseIP(name) != nil
}

func Reply(w http.ResponseWriter, r *http.Request, v any, err error) {
	if r.Context().Err() != nil {
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, store.ErrNotFound) {
			code = http.StatusNotFound
		}
		w.WriteHeader(code)
		v = map[string]string{"error": i18n.ErrorIn(err, Language(r.URL.Query()))}
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn(i18n.T("trả lời web lỗi", "web reply failed"), "err", err)
	}
}
