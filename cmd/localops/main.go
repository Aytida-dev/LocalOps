package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"golang.org/x/term"

	"localops/internal/core"
	"localops/internal/tui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "LocalOps:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	if len(os.Args) > 1 {
		return errors.New("there are no commands. Run ./localops to open the interface")
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("open LocalOps in an interactive terminal")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	root := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(root, "labs")); os.IsNotExist(err) {
		root = "."
	}
	app, err := core.New(root)
	if err != nil {
		return err
	}
	if err = app.OpenProfile(ctx, os.Getenv("LOCALOPS_USER")); err != nil {
		return err
	}
	defer app.Profile.Close()
	return tui.Run(ctx, app)
}
