package embed

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
)

const (
	llamaTag  = "b13630"
	modelTag  = "e66a79ccc629ecce20a9c54c55bf3d5a8d7a4b13"
	modelGGUF = "bekko-embedding-v1-a25m-Q8_0.gguf"
	modelURL  = "https://huggingface.co/hotchpotch/bekko-embedding-v1-a25m-GGUF/resolve/" + modelTag + "/" + modelGGUF
	modelSum  = "f905325002c0ac60729f0abefaf5ea515a8e233f74fe07445ec2a613b5694795"
	llamaURL  = "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaTag + "/llama-" + llamaTag + "-bin-ubuntu-"
)

var llamaBuilds = map[string]struct{ arch, sum, size string }{
	"amd64": {"x64", "8884e61a2b1a3b380390a6aefbc641bd11bd7fc8f7bf9f50793ef6d61bb9fcf7", "24 MB"},
	"arm64": {"arm64", "887fc554a809d5bb16d7a358471c393aa5d4a7cba5e3926f084bc6ac4edeebb8", "20 MB"},
}

func modelPath(dir string) string {
	return filepath.Join(dir, "models", modelGGUF)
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

func HasDir(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "models"))
	return err == nil
}

func Install(ctx context.Context, dir string, progress func(string)) error {
	build, ok := llamaBuilds[runtime.GOARCH]
	if runtime.GOOS != "linux" || !ok {
		return i18n.Errorf("embedding chưa hỗ trợ %s/%s, kyuc vẫn tìm bằng từ khoá", "embedding does not support %s/%s yet, kyuc still searches by keyword", runtime.GOOS, runtime.GOARCH)
	}
	for _, d := range []string{"models", "log", "run"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return err
		}
	}
	if _, err := os.Stat(serverPath(dir)); err != nil {
		progress(i18n.T("tải llama.cpp ", "downloading llama.cpp ") + llamaTag + " (" + build.size + ")")
		tgz := filepath.Join(dir, "llama.tar.gz")
		if err := download(ctx, llamaURL+build.arch+".tar.gz", build.sum, tgz); err != nil {
			return err
		}
		defer os.Remove(tgz)
		if err := unpack(tgz, dir); err != nil {
			return err
		}
	}
	if _, err := os.Stat(modelPath(dir)); err != nil {
		progress(i18n.T("tải model Bekko a25m (137 MB)", "downloading the Bekko a25m model (137 MB)"))
		if err := download(ctx, modelURL, modelSum, modelPath(dir)); err != nil {
			return err
		}
	}
	return removeOld(dir)
}

func removeOld(dir string) error {
	old, err := filepath.Glob(filepath.Join(dir, "models", "*.gguf"))
	if err != nil {
		return err
	}
	for _, p := range old {
		if p != modelPath(dir) {
			err = errors.Join(err, os.Remove(p))
		}
	}
	return err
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
		return i18n.Errorf("tải %s: HTTP %d", "download %s: HTTP %d", url, res.StatusCode)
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
		return i18n.Errorf("%s sai sha256: %s", "%s has the wrong sha256: %s", filepath.Base(dst), got)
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
				return i18n.Errorf("symlink lạ trong gói llama.cpp: %s", "unexpected symlink in the llama.cpp archive: %s", h.Linkname)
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
