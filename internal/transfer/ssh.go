package transfer

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/mihb123/kyuc/internal/store"
)

type Report struct{ Pulled, Pushed int }

func Write(ctx context.Context, st *store.Store, w io.Writer, uids []string) error {
	gz := gzip.NewWriter(w)
	return errors.Join(st.Export(ctx, gz, uids), gz.Close())
}

func Read(ctx context.Context, st *store.Store, r io.Reader) (int, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return 0, err
	}
	return st.Import(ctx, gz)
}

func remote(ctx context.Context, host string, args string) (*exec.Cmd, *bytes.Buffer) {
	bin := os.Getenv("KYUC_SSH")
	if bin == "" {
		bin = "ssh"
	}
	cmd := exec.CommandContext(ctx, bin, "--", host, `PATH="$HOME/.local/bin:$PATH" kyuc `+args)
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	return cmd, &errOut
}

func fail(host string, err error, out *bytes.Buffer) error {
	return fmt.Errorf("kyuc trên %s: %w: %s", host, err, strings.TrimSpace(out.String()))
}

func Sync(ctx context.Context, st *store.Store, host string) (Report, error) {
	var rep Report
	if strings.HasPrefix(host, "-") {
		return rep, fmt.Errorf("host không hợp lệ: %q", host)
	}
	cmd, stderr := remote(ctx, host, "manifest")
	raw, err := cmd.Output()
	if err != nil {
		return rep, fail(host, err, stderr)
	}
	theirs := store.Manifest{}
	if err := json.Unmarshal(raw, &theirs); err != nil {
		return rep, fmt.Errorf("manifest từ %s: %w", host, err)
	}
	ours, err := st.Manifest(ctx)
	if err != nil {
		return rep, err
	}
	pull, push := ours.Missing(theirs), theirs.Missing(ours)

	cmd, stderr = remote(ctx, host, "export --stdin")
	cmd.Stdin = strings.NewReader(strings.Join(pull, "\n"))
	data, err := cmd.StdoutPipe()
	if err != nil {
		return rep, err
	}
	if err := cmd.Start(); err != nil {
		return rep, err
	}
	rep.Pulled, err = Read(ctx, st, data)
	if err != nil {
		_, _ = io.Copy(io.Discard, data)
	}
	if werr := cmd.Wait(); werr != nil {
		return rep, fail(host, errors.Join(werr, err), stderr)
	}
	if err != nil {
		return rep, err
	}

	cmd, stderr = remote(ctx, host, "import -")
	in, err := cmd.StdinPipe()
	if err != nil {
		return rep, err
	}
	if err := cmd.Start(); err != nil {
		return rep, err
	}
	err = errors.Join(Write(ctx, st, in, push), in.Close())
	if werr := cmd.Wait(); werr != nil {
		return rep, fail(host, errors.Join(werr, err), stderr)
	}
	rep.Pushed = len(push)
	return rep, err
}
