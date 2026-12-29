package docker

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"localops/internal/lab"
	"localops/internal/personal"
)

var ErrUnsolved = errors.New("not solved")

func containerName(profile *personal.Store, key string) string {
	if profile.ID == 1 {
		return "localops-" + key
	}
	return fmt.Sprintf("localops-u%d.%s", profile.ID, key)
}

func launch(ctx context.Context, profile *personal.Store, key string, l lab.Exercise) (string, error) {
	image, size, mem := Alpine, "32m", "128m"
	if l.Catalog {
		image, size, mem = RuntimeImage, "160m", "384m"
	}
	args := []string{"run", "--init", "--read-only", "--tmpfs=/tmp:rw,exec,nosuid,nodev,size=" + size + ",mode=1777",
		"--detach", "--rm", "--pull=never", "--network=none", "--label=localops.session=1", "--memory=" + mem,
		"--cpus=0.5", "--pids-limit=64", "--cap-drop=ALL", "--user=1000:1000", "--security-opt=no-new-privileges",
		"--workdir=/tmp", "--env=PATH=/tmp/.tools:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"}
	if key != "" {
		args = append(args, "--name", containerName(profile, key), "--label", "localops.lab="+key, "--label", "localops.owner="+profile.Owner)
	}
	raw, err := Exec(ctx, 40, "", append(args, image, "sleep", "7200")...)
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(raw)
	if _, err = Exec(ctx, 45, l.SetupScript(), "exec", "-i", id, "sh", "-s"); err != nil {
		return "", errors.Join(err, removeLab(id))
	}
	return id, nil
}

// Cleanup must still run after cancellation of the interactive command.
func removeLab(id string) error {
	_, err := Exec(context.Background(), 20, "", "rm", "-f", id)
	return err
}

func Sessions(ctx context.Context, profile *personal.Store) (map[string]string, error) {
	out, err := Exec(ctx, 15, "", "ps", "--no-trunc", "--filter", "label=localops.session=1", "--filter", "label=localops.lab", "--filter", "label=localops.owner="+profile.Owner,
		"--format", `{{.ID}} {{.Names}} {{.Label "localops.lab"}}`)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) == 3 && f[1] == containerName(profile, f[2]) && lab.ValidID.MatchString(f[2]) {
			m[f[2]] = f[0]
		}
	}
	return m, nil
}

func evaluate(ctx context.Context, id string, l lab.Exercise, inside, verbose bool) (bool, error) {
	var output string
	var err error
	if inside {
		output, err = Exec(ctx, 15, "", "exec", id, "check")
	} else {
		output, err = Exec(ctx, 15, l.CheckScript(), "exec", "-i", id, "/bin/sh", "-s")
	}
	if verbose {
		fmt.Print(output)
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 && strings.Contains(output, "Not solved yet.") {
			return false, nil
		}
		return false, err
	}
	if !strings.HasSuffix(strings.TrimSpace(output), "PASS") {
		return false, fmt.Errorf("missing checker result")
	}
	return true, nil
}

func Grade(ctx context.Context, profile *personal.Store, id string, l lab.Exercise, verbose bool) error {
	submitted := time.Now()
	pass, err := evaluate(ctx, id, l, false, verbose)
	if err != nil {
		return err
	}
	elapsed, err := profile.Submit(ctx, id, submitted, pass)
	if err != nil {
		return fmt.Errorf("could not save submission: %w", err)
	}
	if verbose {
		fmt.Printf("Saved for %s at %s  /  elapsed %s\n", profile.Name, submitted.Format(time.RFC3339), elapsed)
	}
	if !pass {
		return ErrUnsolved
	}
	return nil
}

// Serialize the Docker check and launch across LocalOps processes for this profile.
func reserveTask(ctx context.Context, profile *personal.Store) (*os.File, error) {
	file, err := os.OpenFile(filepath.Join(filepath.Dir(profile.Path), ".task-"+profile.Owner+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.New("a task is starting or running for this profile")
		}
		return nil, err
	}
	active, err := Sessions(ctx, profile)
	if err != nil {
		file.Close()
		return nil, err
	}
	for key := range active {
		file.Close()
		return nil, fmt.Errorf("task %s is active. Complete or close it first", key)
	}
	return file, nil
}

func StartDetached(ctx context.Context, profile *personal.Store, key string, l lab.Exercise) (string, error) {
	lock, err := reserveTask(ctx, profile)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	id, err := launch(ctx, profile, key, l)
	if err != nil {
		return "", err
	}
	if err = profile.BeginLab(ctx, id, key, "detached", time.Now()); err != nil {
		return "", errors.Join(err, removeLab(id))
	}
	return id, nil
}

func StopDetached(profile *personal.Store, id string) error {
	if err := removeLab(id); err != nil {
		return err
	}
	return profile.EndLab(context.Background(), id)
}

func Manage(ctx context.Context, profile *personal.Store, action, key string, l lab.Exercise) (err error) {
	if (action == "start" || action == "shell") && !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("open an interactive terminal for " + action)
	}
	var id string
	if action == "start" {
		lock, e := reserveTask(ctx, profile)
		if e != nil {
			return e
		}
		defer lock.Close()
		id, err = launch(ctx, profile, "", l)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, removeLab(id)) }()
		if err = profile.BeginLab(ctx, id, key, "interactive", time.Now()); err != nil {
			return err
		}
		defer func() { err = errors.Join(err, profile.EndLab(context.Background(), id)) }()
	} else {
		sessions, e := Sessions(ctx, profile)
		if e != nil {
			return e
		}
		id = sessions[key]
		switch action {
		case "status":
			fmt.Println("Profile", profile.Name)
			if len(sessions) == 0 {
				fmt.Println("No detached labs running.")
			}
			for _, k := range slices.Sorted(maps.Keys(sessions)) {
				fmt.Printf("%-12s docker exec -it %s sh\n", k, containerName(profile, k))
			}
			return nil
		case "up":
			if id == "" {
				if _, err = StartDetached(ctx, profile, key, l); err != nil {
					return err
				}
				fmt.Println("Started a fresh lab with a two-hour lifetime.")
			} else {
				fmt.Println("Already running. Your changes are intact.")
			}
			fmt.Printf("%s\nEnter:  docker exec -it %s sh\nGrade:  ./localops --user %s check %s\nRemove: ./localops --user %s down %s\n", l.Task, containerName(profile, key), profile.Name, key, profile.Name, key)
			return nil
		}
		if id == "" {
			return fmt.Errorf("no active %s lab. Run ./localops up %s", key, key)
		}
		if action == "down" {
			if err = StopDetached(profile, id); err != nil {
				return err
			}
			fmt.Println("Removed", containerName(profile, key))
			return nil
		}
		if action == "check" {
			return Grade(ctx, profile, id, l, true)
		}
	}
	fmt.Println(l.Title + "\n" + l.Task + "\nCommands: task, hint, check, exit.")
	if action == "start" {
		fmt.Println("Exit grades and discards this lab.")
	} else {
		fmt.Println("Exit grades and keeps the lab running.")
	}
	if err = Stream(ctx, "exec", "-it", id, "sh", "-i"); err != nil && ctx.Err() != nil {
		return err
	}
	err = Grade(ctx, profile, id, l, true)
	if errors.Is(err, ErrUnsolved) {
		return nil
	}
	return err
}

func Validate(ctx context.Context, key string, l lab.Exercise) (err error) {
	if len(l.Solutions) == 0 {
		return fmt.Errorf("missing reference solution")
	}
	id, err := launch(ctx, nil, "", l)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, removeLab(id)) }()
	verify := func(want bool) error {
		for _, inside := range []bool{false, true} {
			pass, e := evaluate(ctx, id, l, inside, false)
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
