package update

import (
	"os"
	"os/exec"
	"os/signal"
)

func Restart() error {
	signal.Ignore(os.Interrupt)
	next := exec.Command(Path, os.Args[1:]...)
	next.Stdin, next.Stdout, next.Stderr = os.Stdin, os.Stdout, os.Stderr
	return next.Run()
}
