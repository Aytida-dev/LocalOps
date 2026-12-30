//go:build !windows

package update

import (
	"os"
	"syscall"
)

func Restart() error { return syscall.Exec(Path, os.Args, os.Environ()) }
