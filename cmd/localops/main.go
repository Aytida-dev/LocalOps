package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"

	"localops/internal/core"
	"localops/internal/tui"
	"localops/internal/update"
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
	app, err := core.New(core.Root())
	if err != nil {
		return err
	}
	if err = app.OpenProfile(ctx, os.Getenv("LOCALOPS_USER")); err != nil {
		return err
	}
	again, err := tui.Run(ctx, app)
	app.Profile.Close()
	if err != nil || !again {
		return err
	}
	return update.Restart()
}
