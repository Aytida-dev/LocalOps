package docker

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

type Problem struct {
	Text, Link string
	cause      error
}

func (p Problem) Error() string { return p.Text }
func (p Problem) Unwrap() error { return p.cause }

func Diagnose(err error) error {
	var known Problem
	if err == nil || errors.Is(err, context.Canceled) || errors.As(err, &known) {
		return err
	}
	if errors.Is(err, exec.ErrNotFound) {
		Locate()
	}
	return diagnose(err, runtime.GOOS)
}

func diagnose(err error, system string) Problem {
	p := Problem{Text: "Docker isn’t running, so labs can’t start. Open Docker to fix this", cause: err}
	if system == "linux" {
		p.Text = "Docker isn’t running, so labs can’t start. Run sudo systemctl start docker"
	}
	switch {
	case errors.Is(err, exec.ErrNotFound):
		p.Text, p.Link = "Docker isn’t installed, so labs can’t start", "https://docs.docker.com/get-docker/"
	case !strings.Contains(strings.ToLower(err.Error()), "permission denied"):
	case system == "linux":
		p.Text = "You need access to Docker. Run sudo usermod -aG docker $USER and log in again"
	case system == "windows":
		p.Text = "You need access to Docker. Add your user to the docker-users group and log in again"
	}
	return p
}
