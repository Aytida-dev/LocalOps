package docker

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

func TestDiagnose(t *testing.T) {
	missing := fmt.Errorf("docker context: %w ", &exec.Error{Name: "docker", Err: exec.ErrNotFound})
	denied := errors.New("docker ps: exit status 1 permission denied while trying to connect to the docker API at unix:///var/run/docker.sock")
	stopped := errors.New("docker ps: exit status 1 Cannot connect to the Docker daemon")
	for _, c := range []struct {
		err          error
		system, want string
		link         bool
	}{
		{missing, "linux", "isn’t installed", true},
		{missing, "windows", "isn’t installed", true},
		{denied, "linux", "usermod -aG docker", false},
		{denied, "windows", "docker-users", false},
		{denied, "darwin", "Open Docker", false},
		{stopped, "linux", "systemctl start docker", false},
		{stopped, "darwin", "Open Docker", false},
		{context.DeadlineExceeded, "windows", "isn’t running", false},
	} {
		p := diagnose(c.err, c.system)
		if !strings.Contains(p.Text, c.want) || (p.Link != "") != c.link || !errors.Is(p, c.err) {
			t.Error(c.system, c.err, p.Text, p.Link)
		}
		if again := Diagnose(p); again != error(p) {
			t.Error("a known problem changed", again)
		}
	}
	if Diagnose(nil) != nil || Diagnose(context.Canceled) != context.Canceled {
		t.Error("changed an error that is not about Docker")
	}
}

func TestEngineProblems(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("DOCKER_HOST", "")
	var p Problem
	if _, err := exec.LookPath("docker"); err == nil {
		t.Skip("docker is found without PATH")
	}
	if err := CheckEngine(t.Context()); !errors.As(err, &p) || p.Link == "" {
		t.Error(err)
	}
	t.Setenv("DOCKER_HOST", "ssh://server")
	if err := CheckEngine(t.Context()); !errors.As(err, &p) || !strings.Contains(p.Text, "remote machine") {
		t.Error(err)
	}
}
