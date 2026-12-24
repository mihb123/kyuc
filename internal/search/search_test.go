package search

import (
	"context"
	"testing"

	"github.com/mihb123/kyuc/internal/store"
)

type fake struct{ asked chan string }

func (f fake) Query(_ context.Context, q string) ([]byte, error) {
	f.asked <- q
	return []byte{127, 0}, nil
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
	todo, err := s.PendingVectors(ctx, 10)
	if err != nil || len(todo) != 2 {
		t.Fatal(todo, err)
	}
	for _, x := range todo {
		v := []byte{0, 127}
		if x.Text == msgs[1].Text {
			v = []byte{127, 0}
		}
		if err := s.SaveVectors(ctx, []int64{x.ID}, [][]byte{v}); err != nil {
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
	if err := s.UseModel(ctx, "khác"); err != nil {
		t.Fatal(err)
	}
	if todo, err := s.PendingVectors(ctx, 10); err != nil || len(todo) != 2 {
		t.Error("đổi model phải tạo lại vector", len(todo), err)
	}
	if err := s.DeleteSession(ctx, "claude:1"); err != nil {
		t.Fatal(err)
	}
	if q, err := s.RestoreAccents(ctx, "khach doi"); err != nil || q != "khach doi" {
		t.Error("xoá phiên mà thống kê dấu còn", q, err)
	}
}
