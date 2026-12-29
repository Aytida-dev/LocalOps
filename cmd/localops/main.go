package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"localops/internal/docker"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	exe, err := os.Executable()
	if err == nil {
		root := filepath.Dir(exe)
		if _, e := os.Stat(filepath.Join(root, "labs")); os.IsNotExist(e) {
			root = "."
		}
		err = run(ctx, root, os.Args[1:])
	}
	stop()
	if err != nil {
		if !errors.Is(err, docker.ErrUnsolved) {
			fmt.Fprintln(os.Stderr, "LocalOps:", err)
		}
		os.Exit(1)
	}
}
