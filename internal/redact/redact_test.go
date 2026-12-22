package redact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_SECRET=q9Xw7Lm2Pz8Kd\nDB_PASS=short\nAPP_KEY=production\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := New([]string{`NV-\d{6}`})
	if err != nil {
		t.Fatal(err)
	}
	hide := map[string]string{
		"giá trị q9Xw7Lm2Pz8Kd trong log":              "q9Xw7Lm2Pz8Kd",
		"dùng ghp_" + strings.Repeat("a1", 18):         strings.Repeat("a1", 18),
		"mật khẩu là Abc12345xyz nhé":                  "Abc12345xyz",
		"postgres://app:s3cr3tPw@db:5432/x":            "s3cr3tPw",
		"Authorization: Bearer abcDEF1234567890abcDEF": "abcDEF1234567890",
		"curl -s -u admin:hunter22 http://x":           "hunter22", // gitleaks:allow
		"export API_TOKEN='Zx9kQ2mLp8Vt4'":             "Zx9kQ2mLp8Vt4",
		"-----BEGIN PRIVATE KEY-----\nMIIabc\ndef":     "MIIabc", // gitleaks:allow
		"mã nhân viên NV-123456":                       "NV-123456",
	}
	for in, secret := range hide {
		if out := r.Clean(in, dir); strings.Contains(out, secret) || !strings.Contains(out, Mark) {
			t.Errorf("chưa che: %q -> %q", in, out)
		}
	}
	for _, keep := range []string{"token: production", "key = config.APP_SECRET", "chạy ở production", "https://example.com/a?x=1", "password: $DB_PASSWORD"} {
		if out := r.Clean(keep, dir); out != keep {
			t.Errorf("che nhầm: %q -> %q", keep, out)
		}
	}
}

func TestCleanCutPrivateKeyAcrossCut(t *testing.T) {
	r, _ := New(nil)
	body := strings.Repeat("QUJDREVGRw==\n", 5000)
	out := r.CleanCut("đầu\n-----BEGIN RSA PRIVATE KEY-----\n"+body+"-----END RSA PRIVATE KEY-----\ncuối", "", 1500, 500)
	if strings.Contains(out, "QUJDREVGRw") || !strings.Contains(out, "cuối") {
		t.Errorf("khoá riêng còn sót sau khi cắt: %q", out[:200])
	}
}
