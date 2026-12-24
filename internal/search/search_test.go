package search

import (
	"context"
	"errors"
	"testing"

	"github.com/mihb123/kyuc/internal/meili"
	"github.com/mihb123/kyuc/internal/store"
)

type fake struct{ asked chan string }

func (f fake) Query(_ context.Context, q string) ([]byte, error) {
	f.asked <- q
	return []byte{127, 0}, nil
}

func (f fake) Fine(context.Context, string) ([]byte, error) { return nil, errors.New("không có GPU") }

func (f fake) Rank(context.Context, string, []string) ([]float64, error) {
	return nil, errors.New("không có GPU")
}

func TestMeaning(t *testing.T) {
	ctx := context.Background()
	s, err := store.Open(ctx, t.TempDir()+"/k.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	msgs := []store.Message{
		{Key: "a", Role: "user", Text: "tại sao khách đổi địa chỉ giao hàng thì phải báo lại cho kho"},
		{Key: "b", Role: "user", Text: "tại sao khách đổi địa chỉ thì vị trí trên bản đồ vẫn còn như cũ"},
	}
	if err := s.Apply(ctx, "", store.FileState{}, store.Session{UID: "claude:1", Agent: "claude"}, "", msgs, nil); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.LearnAccents(ctx); err != nil || !ok {
		t.Fatal(ok, err)
	}
	em := fake{make(chan string, 1)}
	ask := func(q string) ([]Result, string) {
		t.Helper()
		parsed, _ := Parse(q)
		rs, note, err := Run(ctx, s, Understand(ctx, s, em, parsed), parsed, store.Filter{}, 10)
		if err != nil {
			t.Fatal(err)
		}
		return rs, note.String()
	}
	if _, note := ask("khach doi dia chi"); note == "" {
		t.Error("chưa đủ vector mà không báo")
	}
	if q := <-em.asked; q != "khách đổi địa chỉ" {
		t.Errorf("câu hỏi đem đi hiểu nghĩa là %q", q)
	}
	todo, err := s.PendingVectors(ctx, store.Light, 10)
	if err != nil || len(todo) != 2 {
		t.Fatal(todo, err)
	}
	for _, x := range todo {
		v := []byte{0, 127}
		if x.Text == msgs[1].Text {
			v = []byte{127, 0}
		}
		if err := s.SaveVectors(ctx, store.Light, []int64{x.ID}, [][]byte{v}); err != nil {
			t.Fatal(err)
		}
	}
	rs, note := ask("khach doi dia chi")
	<-em.asked
	if note != "" || len(rs) != 2 || rs[0].Ref != "claude:1#2" {
		t.Errorf("đoạn gần nghĩa phải đứng đầu: %+v %q", rs, note)
	}
	if Understand(ctx, s, em, Query{Text: `"nguyên cụm"`}) != nil {
		t.Error("câu có ngoặc kép không được dùng vector")
	}
	if err := s.UseModel(ctx, store.Light, "khác"); err != nil {
		t.Fatal(err)
	}
	if todo, err := s.PendingVectors(ctx, store.Light, 10); err != nil || len(todo) != 2 {
		t.Error("đổi model phải tạo lại vector", len(todo), err)
	}
	if err := s.DeleteSession(ctx, "claude:1"); err != nil {
		t.Fatal(err)
	}
	if q, err := s.RestoreAccents(ctx, "khach doi"); err != nil || q != "khach doi" {
		t.Error("xoá phiên mà thống kê dấu còn", q, err)
	}
}

type finder struct {
	ids []int64
	err error
}

func (f finder) Find(context.Context, meili.Query) ([]int64, error) { return f.ids, f.err }

func TestUserFirst(t *testing.T) {
	ctx := context.Background()
	s, err := store.Open(ctx, t.TempDir()+"/k.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	say := func(uid, agent string, m ...store.Message) {
		t.Helper()
		if err := s.Apply(ctx, "", store.FileState{}, store.Session{UID: uid, Agent: agent, Host: "h", Root: "/" + uid}, "", m, nil); err != nil {
			t.Fatal(err)
		}
	}
	say("a", "claude", store.Message{Key: "1", Role: "assistant", Text: "hoá đơn đã xong"}, store.Message{Key: "2", Role: "user", Text: "sửa giúp tôi phần hoá đơn"}, store.Message{Key: "3", Role: "tool", Tool: "Bash", Input: "grep hoá đơn"})
	say("b", "git", store.Message{Key: "1", Role: "commit", Text: "fix: in hoá đơn"})
	q, _ := Parse("hoá đơn")
	rs, _, err := Run(ctx, s, nil, q, store.Filter{}, 10)
	if err != nil || len(rs) != 3 || rs[2].Role != "assistant" {
		t.Errorf("lời agent phải đứng sau: %+v %v", rs, err)
	}
	todo, last, err := s.FindTodo(ctx, 10)
	if err != nil || len(todo) != 3 {
		t.Fatalf("hàng đợi phải có 3 đoạn, không có lệnh tool: %+v %v", todo, err)
	}
	p, err := s.Project(ctx, "h", "/a")
	if err != nil {
		t.Fatal(err)
	}
	all := finder{ids: []int64{todo[0].ID, todo[1].ID, todo[2].ID}}
	if rs, _, err := Quick(ctx, s, all, q, store.Filter{ProjectUID: p.UID}, 10); err != nil || len(rs) != 2 {
		t.Errorf("phải bỏ kết quả ngoài dự án: %+v %v", rs, err)
	}
	if rs, note, err := Quick(ctx, s, finder{err: errors.New("tắt")}, q, store.Filter{}, 10); err != nil || len(rs) != 3 || note.String() == "" {
		t.Errorf("Meilisearch tắt thì phải tìm bằng SQLite và báo: %+v %q %v", rs, note, err)
	}
	if err := s.FindDone(ctx, last); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSession(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if todo, _, err := s.FindTodo(ctx, 10); err != nil || len(todo) != 3 || todo[0].Exists {
		t.Errorf("xoá phiên phải xoá khỏi Meilisearch: %+v %v", todo, err)
	}
}
