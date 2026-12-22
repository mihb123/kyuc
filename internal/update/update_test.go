package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func pack(t *testing.T, name, body string) []byte {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	w := tar.NewWriter(gz)
	if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestVerifyAndUnpack(t *testing.T) {
	tgz := pack(t, "kyuc", "binary")
	sum := sha256.Sum256(tgz)
	sums := []byte(hex.EncodeToString(sum[:]) + "  kyuc_linux_amd64.tar.gz\n")
	if err := verify(sums, tgz, "kyuc_linux_amd64.tar.gz"); err != nil {
		t.Error(err)
	}
	if err := verify(sums, append(tgz, 0), "kyuc_linux_amd64.tar.gz"); err == nil {
		t.Error("nhận file sai sha256")
	}
	if err := verify(sums, tgz, "kyuc_linux_arm64.tar.gz"); err == nil {
		t.Error("nhận file không có trong checksums.txt")
	}
	if b, err := unpack(tgz); err != nil || string(b) != "binary" {
		t.Error(string(b), err)
	}
	if _, err := unpack(pack(t, "khác", "x")); err == nil {
		t.Error("gói không có kyuc mà vẫn nhận")
	}
}
