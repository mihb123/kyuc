package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/i18n"
)

const (
	latestURL = "https://api.github.com/repos/mihb123/kyuc/releases/latest"
	assetHost = "https://github.com/mihb123/kyuc/releases/download/"
	maxAsset  = 100 << 20
)

type Release struct {
	Tag   string `json:"tag_name"`
	Notes string `json:"body"`
}

func Latest(ctx context.Context) (Release, error) {
	var r Release
	b, err := get(ctx, latestURL)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return r, err
	}
	if r.Tag == "" || strings.ContainsAny(r.Tag, "/ ") {
		return r, i18n.Errorf("GitHub trả phiên bản lạ %q", "GitHub returned an unexpected version %q", r.Tag)
	}
	return r, nil
}

func Asset() string { return fmt.Sprintf("kyuc_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH) }

func Install(ctx context.Context, tag, bin string) error {
	sums, err := get(ctx, assetHost+tag+"/checksums.txt")
	if err != nil {
		return err
	}
	tgz, err := get(ctx, assetHost+tag+"/"+Asset())
	if err != nil {
		return err
	}
	if err := verify(sums, tgz, Asset()); err != nil {
		return err
	}
	raw, err := unpack(tgz)
	if err != nil {
		return err
	}
	if real, err := filepath.EvalSymlinks(bin); err == nil {
		bin = real
	}
	tmp := bin + ".new"
	defer os.Remove(tmp)
	if err := os.WriteFile(tmp, raw, 0o755); err != nil {
		return err
	}
	if old, err := os.ReadFile(bin); err == nil {
		if err := os.WriteFile(bin+".old", old, 0o755); err != nil {
			return err
		}
	}
	return os.Rename(tmp, bin)
}

func verify(sums, data []byte, name string) error {
	got := sha256.Sum256(data)
	for _, l := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(l); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			if f[0] == hex.EncodeToString(got[:]) {
				return nil
			}
			return i18n.Errorf("%s sai sha256", "%s has the wrong sha256", name)
		}
	}
	return i18n.Errorf("checksums.txt không có %s", "checksums.txt has no entry for %s", name)
}

func unpack(tgz []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, i18n.Errorf("gói tải về không có file kyuc", "the downloaded archive has no kyuc file")
		}
		if err != nil {
			return nil, err
		}
		if filepath.Base(h.Name) == "kyuc" && h.Typeflag == tar.TypeReg {
			return io.ReadAll(io.LimitReader(tr, maxAsset))
		}
	}
}

func get(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "kyuc")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", url, res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, maxAsset))
}
