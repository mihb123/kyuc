package meili

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mihb123/kyuc/internal/fetch"
	"github.com/mihb123/kyuc/internal/i18n"
)

const (
	tag     = "v1.60.2"
	baseURL = "https://github.com/meilisearch/meilisearch/releases/download/" + tag + "/meilisearch-linux-"
)

var builds = map[string]struct{ arch, sum, size string }{
	"amd64": {"amd64", "81c44a22db2181fe85df5374ebf3869dc48fc2d04783fae3d170b25d1fab9f0d", "356 MB"},
	"arm64": {"aarch64", "4a0ee80921333870ec1fee190da86f365b6495a67f25c3842a04eca5569ec234", "349 MB"},
}

func binary(dir string) string { return filepath.Join(dir, "meili", "meilisearch-"+tag) }

func Installed(dir string) bool {
	_, err := os.Stat(binary(dir))
	return err == nil
}

func Install(ctx context.Context, dir string, progress func(string)) error {
	build, ok := builds[runtime.GOARCH]
	if runtime.GOOS != "linux" || !ok {
		return i18n.Errorf("Meilisearch chưa hỗ trợ %s/%s, kyuc find dùng SQLite", "Meilisearch does not support %s/%s here yet, kyuc find uses SQLite", runtime.GOOS, runtime.GOARCH)
	}
	if err := os.MkdirAll(filepath.Join(dir, "meili"), 0o700); err != nil {
		return err
	}
	bin := binary(dir)
	if !Installed(dir) {
		progress(i18n.T("tải Meilisearch ", "downloading Meilisearch ") + tag + " (" + build.size + ")")
		if err := fetch.File(ctx, baseURL+build.arch, build.sum, bin+".new"); err != nil {
			return err
		}
		if err := errors.Join(os.Chmod(bin+".new", 0o700), os.Rename(bin+".new", bin)); err != nil {
			return err
		}
	}
	old, err := filepath.Glob(filepath.Join(dir, "meili", "*-v*"))
	for _, p := range old {
		if !strings.HasSuffix(p, "-"+tag) {
			err = errors.Join(err, os.RemoveAll(p))
		}
	}
	return err
}
