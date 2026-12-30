package main

import (
	"fmt"
	"os"

	"localops/internal/desktop"
)

func main() {
	if err := desktop.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "LocalOps:", err)
		os.Exit(1)
	}
}
