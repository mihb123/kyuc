package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/transfer"
)

func centralFlag(fs *flagSet, more string) *bool {
	return fs.Bool("central", false, i18n.T("Đọc trên server trung tâm thay vì máy này", "Read from the central server instead of this machine")+more)
}

func onCentral(ctx context.Context, fs *flagSet, pos []string, extra ...string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Central == "" {
		return app.ErrNoCentral
	}
	args := append([]string{fs.name}, extra...)
	fs.Visit(func(f *flag.Flag) {
		if f.Name != "central" && f.Name != "current" {
			args = append(args, dash(f.Name)+"="+f.Value.String())
		}
	})
	note, err := transfer.Run(ctx, cfg.Central, append(append(args, "--"), pos...), os.Stdout)
	fmt.Fprint(os.Stderr, strings.ReplaceAll(note, ": kyuc show ", ": kyuc show --central "))
	return err
}
