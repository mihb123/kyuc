package transfer

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
)

type Report struct {
	Pulled, Pushed int
	Merged         string
	Merges         []store.SameName
}

func Write(ctx context.Context, st *store.Store, w io.Writer, uids []string) error {
	gz := gzip.NewWriter(w)
	return errors.Join(st.Export(ctx, gz, uids), gz.Close())
}

func Read(ctx context.Context, st *store.Store, r io.Reader) ([]string, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	return st.Import(ctx, gz)
}

func checkHost(host string) error {
	if host == "" || strings.HasPrefix(host, "-") {
		return i18n.Errorf("host không hợp lệ: %q", "invalid host: %q", host)
	}
	return nil
}

func remoteRun(ctx context.Context, host string, args string) (*exec.Cmd, *bytes.Buffer) {
	bin := os.Getenv("KYUC_SSH")
	if bin == "" {
		bin = "ssh"
	}
	cmd := exec.CommandContext(ctx, bin, "--", host, `PATH="$HOME/.local/bin:$PATH" KYUC_LANG=`+string(i18n.Current())+` kyuc `+args)
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	return cmd, &errOut
}

func fail(host string, err error, out *bytes.Buffer) error {
	return i18n.Errorf("kyuc trên %s: %w: %s", "kyuc on %s: %w: %s", host, err, strings.TrimSpace(out.String()))
}

func manifests(ctx context.Context, st *store.Store, host string) (ours, theirs store.Manifest, err error) {
	if err := checkHost(host); err != nil {
		return nil, nil, err
	}
	cmd, stderr := remoteRun(ctx, host, "manifest")
	raw, err := cmd.Output()
	if err != nil {
		return nil, nil, fail(host, err, stderr)
	}
	if err := json.Unmarshal(raw, &theirs); err != nil {
		return nil, nil, i18n.Errorf("manifest từ %s: %w", "manifest from %s: %w", host, err)
	}
	ours, err = st.Manifest(ctx)
	return ours, theirs, err
}

func Push(ctx context.Context, st *store.Store, host string) (Report, error) {
	var rep Report
	ours, theirs, err := manifests(ctx, st, host)
	if err != nil {
		return rep, err
	}
	if rep.Pushed, err = send(ctx, st, host, theirs.Missing(ours)); err != nil {
		return rep, err
	}
	cmd, stderr := remoteRun(ctx, host, "project merge --same-name")
	out, err := cmd.Output()
	if err != nil {
		return rep, fail(host, err, stderr)
	}
	rep.Merged = string(out)
	return rep, nil
}

func Sync(ctx context.Context, st *store.Store, host string) (Report, error) {
	var rep Report
	ours, theirs, err := manifests(ctx, st, host)
	if err != nil {
		return rep, err
	}
	pull, push := ours.Missing(theirs), theirs.Missing(ours)

	cmd, stderr := remoteRun(ctx, host, "export --stdin")
	cmd.Stdin = strings.NewReader(strings.Join(pull, "\n"))
	data, err := cmd.StdoutPipe()
	if err != nil {
		return rep, err
	}
	if err := cmd.Start(); err != nil {
		return rep, err
	}
	got, err := Read(ctx, st, data)
	rep.Pulled = len(got)
	if err != nil {
		_, _ = io.Copy(io.Discard, data)
	}
	if werr := cmd.Wait(); werr != nil {
		return rep, fail(host, errors.Join(werr, err), stderr)
	}
	if err != nil {
		return rep, err
	}
	rep.Pushed, err = send(ctx, st, host, push)
	return rep, err
}

func send(ctx context.Context, st *store.Store, host string, uids []string) (int, error) {
	cmd, stderr := remoteRun(ctx, host, "import -")
	in, err := cmd.StdinPipe()
	if err != nil {
		return 0, err
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	err = errors.Join(Write(ctx, st, in, uids), in.Close())
	if werr := cmd.Wait(); werr != nil {
		return 0, fail(host, errors.Join(werr, err), stderr)
	}
	return len(uids), err
}
