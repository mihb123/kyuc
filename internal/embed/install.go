package embed

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	llamaTag = "b13630"
	modelURL = "https://huggingface.co/unsloth/embeddinggemma-2-GGUF/resolve/main/embeddinggemma-2-Q8_0.gguf"
	modelSum = "6f1bd4ac6c5df7444f9cca7ca36cafe6cfa34cd6f49fefb1e0b4be8143aed8bc"
	llamaURL = "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaTag + "/llama-" + llamaTag + "-bin-ubuntu-x64.tar.gz"
	llamaSum = "8884e61a2b1a3b380390a6aefbc641bd11bd7fc8f7bf9f50793ef6d61bb9fcf7"
)

func modelPath(dir string) string {
	return filepath.Join(dir, "models", "embeddinggemma-2-Q8_0.gguf")
}
func serverPath(dir string) string {
	return filepath.Join(dir, "llama-"+llamaTag, "llama-server")
}

func Installed(dir string) bool {
	for _, p := range []string{modelPath(dir), serverPath(dir)} {
		if _, err := os.Stat(p); err != nil {
			return false
		}
	}
	return true
}

func Install(ctx context.Context, dir string, progress func(string)) error {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("embedding chưa hỗ trợ %s/%s, kyuc vẫn tìm bằng từ khoá", runtime.GOOS, runtime.GOARCH)
	}
	for _, d := range []string{"models", "log", "run"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return err
		}
	}
	if _, err := os.Stat(serverPath(dir)); err != nil {
		progress("tải llama.cpp " + llamaTag + " (24 MB)")
		tgz := filepath.Join(dir, "llama.tar.gz")
		if err := download(ctx, llamaURL, llamaSum, tgz); err != nil {
			return err
		}
		defer os.Remove(tgz)
		if err := unpack(tgz, dir); err != nil {
			return err
		}
	}
	if _, err := os.Stat(modelPath(dir)); err != nil {
		progress("tải EmbeddingGemma 2 (310 MB)")
		return download(ctx, modelURL, modelSum, modelPath(dir))
	}
	return nil
}

func download(ctx context.Context, url, sum, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("tải %s: HTTP %d", url, res.StatusCode)
	}
	tmp := dst + ".part"
	defer os.Remove(tmp)
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), res.Body)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return fmt.Errorf("%s sai sha256: %s", filepath.Base(dst), got)
	}
	return os.Rename(tmp, dst)
}

func unpack(tgz, dir string) error {
	f, err := os.Open(tgz)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(h.Name)
		if !strings.HasPrefix(name, "llama-"+llamaTag) {
			continue
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = root.MkdirAll(name, 0o700)
		case tar.TypeSymlink:
			if filepath.Base(h.Linkname) != h.Linkname {
				return fmt.Errorf("symlink lạ trong gói llama.cpp: %s", h.Linkname)
			}
			_ = root.Remove(name)
			err = root.Symlink(h.Linkname, name)
		case tar.TypeReg:
			if err = root.MkdirAll(filepath.Dir(name), 0o700); err == nil {
				err = writeFile(root, name, h.FileInfo().Mode().Perm()&0o700, tr)
			}
		}
		if err != nil {
			return err
		}
	}
}

func writeFile(root *os.Root, name string, mode os.FileMode, r io.Reader) error {
	f, err := root.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode|0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	return errors.Join(err, f.Close())
}
