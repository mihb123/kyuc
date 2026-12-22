package store

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), t.TempDir()+"/k.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func put(t *testing.T, s *Store, uid, host, root string, msgs ...Message) {
	t.Helper()
	v := Session{UID: uid, Agent: "claude", Host: host, Root: root, StartedAt: 1, UpdatedAt: 1}
	if err := s.Apply(context.Background(), "", FileState{}, v, "", msgs, nil); err != nil {
		t.Fatal(err)
	}
}

func TestApplyIsIdempotent(t *testing.T) {
	s := open(t)
	m := []Message{{Key: "a", Role: "user", Text: "xin chào"}, {Key: "b", Role: "assistant", Text: "chào bạn"}}
	put(t, s, "claude:1", "h", "/w", m...)
	put(t, s, "claude:1", "h", "/w", append(m, Message{Key: "c", Role: "user", Text: "tiếp"})...)
	c, err := s.Counts(context.Background())
	if err != nil || c.Messages != 3 || c.Chunks != 3 {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestMergeSyncForget(t *testing.T) {
	ctx := context.Background()
	a, b := open(t), open(t)
	put(t, a, "claude:1", "a", "/x", Message{Key: "k", Role: "user", Text: "ở máy a"})
	put(t, b, "claude:2", "b", "/y", Message{Key: "k", Role: "user", Text: "ở máy b"})
	send := func(from, to *Store) {
		t.Helper()
		m1, err := from.Manifest(ctx)
		if err != nil {
			t.Fatal(err)
		}
		m2, err := to.Manifest(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := from.Export(ctx, &buf, m2.Missing(m1)); err != nil {
			t.Fatal(err)
		}
		if _, err := to.Import(ctx, &buf); err != nil {
			t.Fatal(err)
		}
	}
	send(b, a)
	px, err := a.Project(ctx, "a", "/x")
	if err != nil {
		t.Fatal(err)
	}
	py, err := a.Project(ctx, "a", "b:/y")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.ExecContext(ctx, `UPDATE project_paths SET updated_at = 0`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.db.ExecContext(ctx, `UPDATE project_paths SET updated_at = 0`); err != nil {
		t.Fatal(err)
	}
	if err := a.MergeProjects(ctx, px, []Project{py}); err != nil {
		t.Fatal(err)
	}
	send(a, b)
	p, err := b.Project(ctx, "b", "/y")
	if err != nil || p.UID != px.UID || len(p.Paths) != 2 {
		t.Fatalf("máy b chưa nhận dự án gộp: %+v %v", p, err)
	}
	if err := a.DeleteSession(ctx, "claude:2"); err != nil {
		t.Fatal(err)
	}
	send(b, a)
	if _, err := a.Session(ctx, "claude:2"); err == nil {
		t.Error("phiên đã xoá bị nạp lại")
	}
	ids, err := a.MatchText(ctx, `folded:"may"`, Filter{}, 10)
	if err != nil || len(ids) != 1 {
		t.Errorf("chỉ mục còn dữ liệu đã xoá: %v %v", ids, err)
	}
}

func TestRewrite(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	put(t, s, "claude:1", "h", "/w", Message{Key: "a", Role: "user", Text: "mã bimat123 đây"}, Message{Key: "b", Role: "user", Text: "sạch"})
	n, err := s.Rewrite(ctx, func(x, _ string) string { return strings.ReplaceAll(x, "bimat123", "***") })
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if ids, err := s.MatchText(ctx, `folded:"bimat123"`, Filter{}, 10); err != nil || len(ids) != 0 {
		t.Error("chỉ mục còn secret", ids, err)
	}
}
