package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/i18n"
)

var version = "dev"

func main() { os.Exit(realMain()) }

func realMain() int {
	i18n.Set(config.Lang())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := run(ctx, os.Args[1:])
	switch {
	case err == nil || errors.Is(err, flag.ErrHelp):
		return 0
	case ctx.Err() != nil:
		return 130
	}
	return report(err)
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		rootHelp(os.Stdout)
		return nil
	}
	switch args[0] {
	case "help":
		if len(args) > 1 {
			c, err := find(args[1])
			if err != nil {
				return err
			}
			return c.run(ctx, []string{"--help"})
		}
		fallthrough
	case "-h", "--help":
		rootHelp(os.Stdout)
		return nil
	case "version", "-V", "--version":
		fmt.Println("kyuc", version)
		return nil
	}
	c, err := find(args[0])
	if err != nil {
		return err
	}
	return c.run(ctx, args[1:])
}

func find(name string) (command, error) {
	var names []string
	for _, c := range commands() {
		if c.name == name {
			return c, nil
		}
		if c.group != "" {
			names = append(names, c.name)
		}
	}
	e := usageError{msg: fmt.Sprintf(i18n.T("không có lệnh %q", "no command %q"), name)}
	if near := nearest(name, names); near != "" {
		e.tip = i18n.T("lệnh gần giống: kyuc ", "closest command: kyuc ") + near
	}
	return command{}, e
}

func one(fs *flagSet, pos []string, what string) (string, error) {
	if len(pos) == 0 {
		return "", badUsage(fs.name, "thiếu %s", "missing %s", what)
	}
	return strings.Join(pos, " "), nil
}

func none(fs *flagSet, args []string) error {
	pos, err := parse(fs, args)
	if err == nil && len(pos) > 0 {
		return badUsage(fs.name, "thừa tham số %q", "unexpected argument %q", pos[0])
	}
	return err
}
