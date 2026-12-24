package server

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/transfer"
	"github.com/mihb123/kyuc/internal/web"
)

const (
	maxPush = 512 << 20
	maxCall = 64 << 20
)

type Server struct {
	app     *app.App
	version string
}

func Run(ctx context.Context, a *app.App, version string) error {
	h, err := (&Server{app: a, version: version}).handler()
	if err != nil {
		return err
	}
	path := config.ServerSocket()
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	l, err := (&net.ListenConfig{}).Listen(ctx, "unix", path)
	if err != nil {
		return err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return errors.Join(err, l.Close())
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	stop := context.AfterFunc(ctx, func() {
		end, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if srv.Shutdown(end) != nil {
			_ = srv.Close()
		}
	})
	defer stop()
	slog.Info(i18n.T("server trung tâm", "central server"), "socket", path, "allow", a.Cfg.Server.Allow)
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) handler() (http.Handler, error) {
	pages, err := web.Pages()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", pages)
	mux.HandleFunc("GET /install.sh", script)
	mux.HandleFunc("GET /auth/hello", func(w http.ResponseWriter, r *http.Request) {
		web.Reply(w, r, map[string]string{"app": "kyuc", "version": s.version}, nil)
	})
	mux.HandleFunc("GET /auth/me", s.me)
	mux.HandleFunc("POST /auth/login", s.login)
	mux.HandleFunc("POST /auth/logout", s.logout)
	mux.Handle("GET /auth/tokens", s.signedIn(s.tokens))
	mux.Handle("POST /auth/tokens", s.signedIn(s.addToken))
	mux.Handle("DELETE /auth/tokens/{id}", s.signedIn(s.deleteToken))
	mux.Handle("GET /api/", s.signedIn(web.API(s.app).ServeHTTP))
	mux.Handle("GET /rpc/manifest", s.signedIn(s.manifest))
	mux.Handle("POST /rpc/push", s.signedIn(s.push))
	mux.Handle("POST /rpc/gpu/{op}", s.signedIn(s.gpu))
	mux.Handle("POST /rpc/{op}", s.signedIn(s.call))
	same := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		web.Secure(w.Header())
		if host := r.Header.Get("X-Forwarded-Host"); host != "" {
			r.Host = host
		}
		gz := compress(w, r)
		defer gz.Close()
		same.Handler(mux).ServeHTTP(gz, r)
	}), nil
}

func (s *Server) manifest(w http.ResponseWriter, r *http.Request) {
	m, err := s.app.Store.Manifest(r.Context())
	web.Reply(w, r, m, err)
}

func (s *Server) push(w http.ResponseWriter, r *http.Request) {
	got, err := transfer.Receive(r.Context(), s.app.Store, http.MaxBytesReader(w, r.Body, maxPush))
	if err != nil && r.Context().Err() == nil {
		slog.Warn(i18n.T("nhận dữ liệu", "receiving data failed"), "err", err)
	}
	web.Reply(w, r, got, err)
}

func (s *Server) call(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Serve(r.Context(), r.PathValue("op"), http.MaxBytesReader(w, r.Body, maxCall))
	if errors.Is(err, app.ErrNoOp) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": i18n.ErrorIn(err, web.Language(r.URL.Query())), "code": "no_op"})
		return
	}
	web.Reply(w, r, v, err)
}

func (s *Server) gpu(w http.ResponseWriter, r *http.Request) {
	op := r.PathValue("op")
	if op != "next" && op != "done" {
		http.NotFound(w, r)
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCall))
	if err != nil {
		web.Reply(w, r, nil, err)
		return
	}
	v, err := s.app.Client.GPU(r.Context(), op, b)
	web.Reply(w, r, v, err)
}

func script(w http.ResponseWriter, r *http.Request) {
	if strings.ContainsFunc(r.Host, func(c rune) bool {
		return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-:", c)
	}) {
		http.Error(w, i18n.T("tên miền không hợp lệ", "invalid host name"), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, `#!/bin/sh
set -eu
curl -fsSL https://raw.githubusercontent.com/mihb123/kyuc/main/install.sh | sh
bin=${KYUC_BIN:-$HOME/.local/bin}/kyuc
"$bin" install
"$bin" login https://%s
`, r.Host)
}

type zipper struct {
	http.ResponseWriter
	gz *gzip.Writer
	on bool
}

func compress(w http.ResponseWriter, r *http.Request) *zipper {
	return &zipper{ResponseWriter: w, on: strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") && r.Header.Get("Range") == "" && r.Method != http.MethodHead}
}

func (z *zipper) WriteHeader(code int) {
	h := z.Header()
	kind := h.Get("Content-Type")
	text := strings.HasPrefix(kind, "text/") || strings.Contains(kind, "json") || strings.Contains(kind, "javascript") || strings.Contains(kind, "svg")
	if z.on = z.on && z.gz == nil && code == http.StatusOK && text && h.Get("Content-Encoding") == ""; z.on {
		h.Del("Content-Length")
		h.Set("Content-Encoding", "gzip")
		h.Add("Vary", "Accept-Encoding")
		z.gz = gzip.NewWriter(z.ResponseWriter)
	}
	z.ResponseWriter.WriteHeader(code)
}

func (z *zipper) Write(b []byte) (int, error) {
	if z.on && z.gz == nil {
		z.WriteHeader(http.StatusOK)
	}
	if z.gz != nil {
		return z.gz.Write(b)
	}
	return z.ResponseWriter.Write(b)
}

func (z *zipper) Close() {
	if z.gz != nil {
		if err := z.gz.Close(); err != nil && !errors.Is(err, io.ErrClosedPipe) {
			slog.Debug(i18n.T("nén trả lời", "compressing the reply failed"), "err", err)
		}
	}
}
