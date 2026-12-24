package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/tailnet"
	"github.com/mihb123/kyuc/internal/textx"
	"github.com/mihb123/kyuc/internal/web"
)

const (
	cookie      = "__Host-kyuc"
	webLife     = 30 * 24 * time.Hour
	maxForm     = 16 << 10
	kindDevice  = "device"
	kindBrowser = "browser"
)

type ctxKey struct{}

var errSignedOut = i18n.Errorf("chưa đăng nhập", "not signed in")

func secret(r *http.Request) string {
	if t, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		return strings.TrimSpace(t)
	}
	if c, err := r.Cookie(cookie); err == nil {
		return c.Value
	}
	return ""
}

func (s *Server) token(r *http.Request) (store.Token, error) {
	t := secret(r)
	if !strings.HasPrefix(t, store.TokenPrefix) {
		return store.Token{}, store.ErrNotFound
	}
	return s.app.Store.UseToken(r.Context(), t)
}

func refuse(w http.ResponseWriter, r *http.Request, code int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": i18n.ErrorIn(err, web.Language(r.URL.Query()))})
}

func (s *Server) signedIn(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t, err := s.token(r)
		if errors.Is(err, store.ErrNotFound) {
			refuse(w, r, http.StatusUnauthorized, errSignedOut)
			return
		}
		if err != nil {
			refuse(w, r, http.StatusInternalServerError, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, t)))
	})
}

func (s *Server) visitor(r *http.Request) (tailnet.Node, bool) {
	ip := net.ParseIP(r.Header.Get("X-Forwarded-For"))
	if ip == nil {
		return tailnet.Node{}, false
	}
	n, err := tailnet.WhoIs(r.Context(), ip.String())
	if err != nil {
		slog.Warn(i18n.T("không rõ thiết bị", "unknown device"), "ip", ip, "err", err)
		return n, false
	}
	self, err := tailnet.Self(r.Context())
	if err != nil {
		slog.Warn(i18n.T("không đọc được Tailscale", "cannot read Tailscale"), "err", err)
		return n, false
	}
	return n, n.Allowed(self, s.app.Cfg.Server.Allow)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	t, err := s.token(r)
	if err == nil {
		web.Reply(w, r, web.Me{SignedIn: true, Name: t.Name, Owner: t.Owner, Token: t.ID}, nil)
		return
	}
	if !errors.Is(err, store.ErrNotFound) {
		refuse(w, r, http.StatusInternalServerError, err)
		return
	}
	n, ok := s.visitor(r)
	me := web.Me{Allowed: ok}
	if n.Name != "" {
		me.Guest = n.Short() + " (" + n.Owner() + ")"
	}
	web.Reply(w, r, me, nil)
}

type loginIn struct {
	Name    string `json:"name"`
	Host    string `json:"host"`
	Token   string `json:"token"`
	Browser bool   `json:"browser"`
}

func form(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxForm)).Decode(v); err != nil {
		refuse(w, r, http.StatusBadRequest, i18n.Errorf("yêu cầu không hợp lệ", "invalid request"))
		return false
	}
	return true
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in loginIn
	if !form(w, r, &in) {
		return
	}
	name, owner, parent := in.Name+"@"+in.Host, "", ""
	if in.Browser {
		name = in.Name
	}
	if in.Token != "" {
		t, err := s.app.Store.UseToken(r.Context(), strings.TrimSpace(in.Token))
		if err != nil {
			refuse(w, r, http.StatusForbidden, i18n.Errorf("token không đúng, đã bị thu hồi hoặc hết hạn", "the token is wrong, revoked or expired"))
			return
		}
		owner, parent = "token "+t.Name, t.ID
	} else {
		n, ok := s.visitor(r)
		if !ok {
			slog.Warn(i18n.T("từ chối đăng nhập", "sign-in refused"), "device", n.Name, "owner", n.Owner())
			refuse(w, r, http.StatusForbidden, i18n.Errorf("thiết bị %q (%s) chưa được phép tự đăng ký; hãy dùng token, hoặc trên server chạy: kyuc server on --allow <tài khoản Tailscale>",
				"device %q (%s) may not sign in by itself; use a token, or on the server run: kyuc server on --allow <Tailscale account>", n.Short(), n.Owner()))
			return
		}
		owner = n.Owner()
		name = in.Name + "@" + n.Short()
		if in.Browser {
			name = n.Short() + ", " + in.Name
		}
	}
	kind, life := kindDevice, time.Duration(0)
	if in.Browser {
		kind, life = kindBrowser, webLife
	}
	name = textx.Short(strings.Trim(name, "@, "), 60)
	if name == "" {
		name = kind
	}
	if err := s.app.Store.ReplaceTokens(r.Context(), name, kind, owner); err != nil {
		refuse(w, r, http.StatusInternalServerError, err)
		return
	}
	plain, t, err := s.app.Store.AddToken(r.Context(), name, kind, owner, parent, life)
	if err != nil {
		refuse(w, r, http.StatusInternalServerError, err)
		return
	}
	slog.Info(i18n.T("đăng nhập", "signed in"), "name", t.Name, "kind", t.Kind, "owner", t.Owner)
	if !in.Browser {
		web.Reply(w, r, map[string]string{"token": plain, "name": t.Name}, nil)
		return
	}
	setCookie(w, plain, int((180 * 24 * time.Hour).Seconds()))
	web.Reply(w, r, web.Me{SignedIn: true, Name: t.Name, Owner: t.Owner, Token: t.ID}, nil)
}

func setCookie(w http.ResponseWriter, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookie, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if t, err := s.token(r); err == nil {
		if err := s.app.Store.DeleteToken(r.Context(), t.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			refuse(w, r, http.StatusInternalServerError, err)
			return
		}
	}
	setCookie(w, "", -1)
	web.Reply(w, r, map[string]bool{"ok": true}, nil)
}

func (s *Server) tokens(w http.ResponseWriter, r *http.Request) {
	l, err := s.app.Store.Tokens(r.Context())
	web.Reply(w, r, l, err)
}

func (s *Server) addToken(w http.ResponseWriter, r *http.Request) {
	var in loginIn
	if !form(w, r, &in) {
		return
	}
	name := textx.Short(strings.TrimSpace(in.Name), 60)
	if name == "" {
		refuse(w, r, http.StatusBadRequest, i18n.Errorf("thiếu tên token", "the token name is missing"))
		return
	}
	by, _ := r.Context().Value(ctxKey{}).(store.Token)
	plain, t, err := s.app.Store.AddToken(r.Context(), name, kindDevice, by.Owner, "", 0)
	web.Reply(w, r, map[string]string{"token": plain, "name": t.Name}, err)
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request) {
	err := s.app.Store.DeleteToken(r.Context(), r.PathValue("id"))
	web.Reply(w, r, map[string]bool{"ok": err == nil}, err)
}
