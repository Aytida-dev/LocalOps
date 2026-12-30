package docker

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const Alpine = "alpine:3.22"
const RuntimeImage = "localops-lab:1"

func Exec(ctx context.Context, seconds int, input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", args...)
	hide(cmd)
	cmd.Stdin = strings.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return string(out), fmt.Errorf("docker %s: %w %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func Locate() {
	if _, err := exec.LookPath("docker"); err == nil {
		return
	}
	home, _ := os.UserHomeDir()
	for _, dir := range []string{"/usr/local/bin", "/opt/homebrew/bin", filepath.Join(home, ".docker", "bin"), "/Applications/Docker.app/Contents/Resources/bin"} {
		if _, err := os.Stat(filepath.Join(dir, "docker")); err == nil {
			os.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+dir)
			return
		}
	}
}

func Run(ctx context.Context, command []string, line func(string)) error {
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	hide(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err = cmd.Start(); err != nil {
		return err
	}
	var last string
	for scan := bufio.NewScanner(out); scan.Scan(); {
		if text := strings.TrimSpace(scan.Text()); text != "" {
			last = text
			line(text)
		}
	}
	io.Copy(io.Discard, out)
	if err = cmd.Wait(); err != nil {
		return fmt.Errorf("%w %s", err, last)
	}
	return nil
}

func Endpoint(ctx context.Context) (string, error) {
	endpoint := os.Getenv("DOCKER_HOST")
	if endpoint == "" || os.Getenv("DOCKER_CONTEXT") != "" {
		s, err := Exec(ctx, 10, "", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
		if err != nil {
			return "", err
		}
		endpoint = strings.TrimSpace(s)
	}
	if !strings.HasPrefix(endpoint, "unix://") && !strings.HasPrefix(endpoint, "npipe://") {
		return "", errors.New("Docker is set to a remote machine. Labs need Docker on this computer")
	}
	return endpoint, nil
}

func CheckEngine(ctx context.Context) error {
	if _, err := Endpoint(ctx); err != nil {
		return err
	}
	system, err := Exec(ctx, 15, "", "version", "--format", "{{.Server.Os}}")
	if err == nil && strings.TrimSpace(system) != "linux" {
		return errors.New("Docker is set to Windows containers. Switch Docker Desktop to Linux containers")
	}
	return err
}
