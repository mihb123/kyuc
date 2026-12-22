package accent

import (
	"strings"
	"testing"

	"github.com/mihb123/kyuc/internal/textx"
)

func TestRestore(t *testing.T) {
	s := NewStats()
	s.Add(strings.Repeat("Tại sao chưa ai xài được chức năng trả phí. Địa chỉ giao hàng, khách đổi địa chỉ. Server đang chạy.\n", 3))
	s.Add("chỉ một lần thì bỏ: hiếmhoi")
	s.Trim()
	if s.Words["hiếmhoi"] != 0 {
		t.Error("chưa bỏ từ hiếm")
	}
	l := Lookup{Words: map[string][]Word{}, Pairs: s.Pairs}
	for w, n := range s.Words {
		l.Total += n
		l.Words[textx.Fold(w)] = append(l.Words[textx.Fold(w)], Word{w, n})
	}
	for in, want := range map[string]string{
		"tai sao khach doi dia chi?": "tại sao khách đổi địa chỉ?",
		"server XYZ-9 dang chay":     "server xyz-9 đang chạy",
		"":                           "",
	} {
		if got := Restore(in, l); got != want {
			t.Errorf("%q → %q, cần %q", in, got, want)
		}
	}
}
