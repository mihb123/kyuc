package textx

import (
	"strings"
	"testing"
)

func TestFold(t *testing.T) {
	if got := Fold("Đổi MẬT khẩu đăng nhập"); got != "doi mat khau dang nhap" {
		t.Errorf("Fold = %q", got)
	}
	if !HasAccent("đường") || HasAccent("Duong QR") {
		t.Error("HasAccent sai")
	}
}

func TestChunksCoverText(t *testing.T) {
	for _, s := range []string{"ngắn", strings.Repeat("chữ có dấu ", 900), strings.Repeat("ệ", 3000), "a\n\n" + strings.Repeat("b ", 1500) + "\n\nc"} {
		var b strings.Builder
		for _, c := range Chunks(s) {
			part := s[c.Start:c.End]
			if len(part) > ChunkSize || !strings.HasPrefix(s[c.Start:], part) || strings.ToValidUTF8(part, "") != part {
				t.Errorf("đoạn hỏng dài %d", len(part))
			}
			b.WriteString(part)
		}
		if b.String() != s {
			t.Errorf("mất chữ: %d / %d", b.Len(), len(s))
		}
	}
}
