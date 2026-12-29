package docker

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"localops/internal/lab"
)

type Owner struct {
	ID    int64
	Label string
}

func (o Owner) Container(key string) string {
	if o.ID == 1 {
		return "localops-" + key
	}
	return fmt.Sprintf("localops-u%d.%s", o.ID, key)
}

func (o Owner) Launch(ctx context.Context, key string, l lab.Exercise) (string, error) {
	return Launch(ctx, l, "--name", o.Container(key), "--label", "localops.lab="+key, "--label", "localops.owner="+o.Label)
}

func Image(l lab.Exercise) string {
	if l.Catalog {
		return RuntimeImage
	}
	return Alpine
}

func HasImage(ctx context.Context, name string) bool {
	_, err := Exec(ctx, 15, "", "image", "inspect", name)
	return err == nil
}

func Launch(ctx context.Context, l lab.Exercise, flags ...string) (string, error) {
	size, mem := "32m", "128m"
	if l.Catalog {
		size, mem = "160m", "384m"
	}
	args := []string{"run", "--init", "--read-only", "--tmpfs=/tmp:rw,exec,nosuid,nodev,size=" + size + ",mode=1777",
		"--detach", "--rm", "--pull=never", "--network=none", "--label=localops.session=1", "--memory=" + mem,
		"--cpus=0.5", "--pids-limit=64", "--cap-drop=ALL", "--user=1000:1000", "--security-opt=no-new-privileges",
		"--workdir=/tmp", "--env=PATH=/tmp/.tools:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"}
	args = append(args, flags...)
	raw, err := Exec(ctx, 40, "", append(args, Image(l), "sleep", "7200")...)
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(raw)
	if _, err = Exec(ctx, 45, l.SetupScript(), "exec", "-i", id, "sh", "-s"); err != nil {
		return "", errors.Join(err, Remove(id))
	}
	return id, nil
}

// Cleanup must still run after cancellation of the interactive command.
func Remove(id string) error {
	_, err := Exec(context.Background(), 20, "", "rm", "-f", id)
	return err
}

func (o Owner) Sessions(ctx context.Context) (map[string]string, error) {
	out, err := Exec(ctx, 15, "", "ps", "--no-trunc", "--filter", "label=localops.session=1", "--filter", "label=localops.lab", "--filter", "label=localops.owner="+o.Label,
		"--format", `{{.ID}} {{.Names}} {{.Label "localops.lab"}}`)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) == 3 && f[1] == o.Container(f[2]) && lab.ValidID.MatchString(f[2]) {
			m[f[2]] = f[0]
		}
	}
	return m, nil
}

func Check(ctx context.Context, id string, l lab.Exercise, inside bool) (bool, string, error) {
	var output string
	var err error
	if inside {
		output, err = Exec(ctx, 15, "", "exec", id, "check")
	} else {
		output, err = Exec(ctx, 15, l.CheckScript(), "exec", "-i", id, "/bin/sh", "-s")
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 && strings.Contains(output, "Not solved yet.") {
			return false, output, nil
		}
		return false, output, err
	}
	if !strings.HasSuffix(strings.TrimSpace(output), "PASS") {
		return false, output, errors.New("missing checker result")
	}
	return true, output, nil
}

func Validate(ctx context.Context, key string, l lab.Exercise) (err error) {
	if len(l.Solutions) == 0 {
		return fmt.Errorf("missing reference solution")
	}
	id, err := Launch(ctx, l)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, Remove(id)) }()
	verify := func(want bool) error {
		for _, inside := range []bool{false, true} {
			pass, _, e := Check(ctx, id, l, inside)
			if e != nil {
				return e
			}
			if pass != want {
				return fmt.Errorf("expected pass=%t, got %t (inside=%t)", want, pass, inside)
			}
		}
		return nil
	}
	if err = verify(false); err != nil {
		return fmt.Errorf("initial state: %w", err)
	}
	for i, fix := range l.Solutions {
		if _, err = Exec(ctx, 25, "", "exec", id, "sh", "-ec", fix); err != nil {
			return err
		}
		if err = verify(i == len(l.Solutions)-1); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
	}
	if key == "workers" {
		if _, err = Exec(ctx, 10, "", "exec", id, "sh", "-ec", `kill "$(cat run/primary.pid)" && sleep 1`); err != nil {
			return err
		}
		return verify(false)
	}
	return nil
}
