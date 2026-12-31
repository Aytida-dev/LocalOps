package core

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"localops/internal/docker"
)

var (
	ErrNotRunning     = errors.New("lab is not running")
	ErrSessionChanged = errors.New("lab session changed")
)

type DockerProblem = docker.Problem

type ActiveError struct{ Key string }

func (e ActiveError) Error() string {
	return fmt.Sprintf("task %s is active. Complete or close it first", e.Key)
}

type SetupError struct {
	Image   string
	Command []string
}

func (e SetupError) Error() string { return "lab image " + e.Image + " is missing" }

type Task struct {
	Question      Question
	ID, Container string
	Resumed       bool
}

type Result struct {
	Question  Question
	Passed    bool
	Output    string
	Submitted time.Time
	Elapsed   time.Duration
	Leftover  error
}

func (t Task) Shell(before, extra string) []string {
	return []string{"docker", "exec", "-it", t.ID, "sh", "-c", docker.Interactive(before, extra)}
}

func (a *App) owner() docker.Owner {
	return docker.Owner{ID: a.Profile.ID, Label: a.Profile.Owner}
}

func (a *App) Ready(ctx context.Context) error { return docker.CheckEngine(ctx) }

func (a *App) Running(ctx context.Context) (map[string]string, error) {
	ready, _, err := a.sessions(ctx)
	return ready, err
}

func (a *App) sessions(ctx context.Context) (ready, unfinished map[string]string, err error) {
	unfinished, err = a.owner().Sessions(ctx)
	if err != nil {
		return nil, nil, docker.Diagnose(err)
	}
	open, err := a.Profile.OpenLabs(ctx)
	if err != nil {
		return nil, nil, err
	}
	ready = map[string]string{}
	for key, id := range unfinished {
		if _, ok := open[id]; ok {
			ready[key] = id
			delete(unfinished, key)
		}
	}
	return ready, unfinished, nil
}

func (a *App) Terminal(ctx context.Context, t Task, cols, rows uint) (*docker.Shell, error) {
	return docker.OpenShell(ctx, t.ID, cols, rows)
}

func (a *App) Active(ctx context.Context, q Question) (Task, error) {
	t := Task{Question: q, Container: a.owner().Container(q.Key), Resumed: true}
	if err := a.Ready(ctx); err != nil {
		return t, err
	}
	running, err := a.Running(ctx)
	if err != nil {
		return t, err
	}
	if t.ID = running[q.Key]; t.ID != "" {
		return t, nil
	}
	for key := range running {
		return t, errors.Join(ErrNotRunning, ActiveError{key})
	}
	return t, ErrNotRunning
}

func (a *App) installed(ctx context.Context, q Question) error {
	image := docker.Image(q.Exercise)
	if docker.HasImage(ctx, image) {
		return nil
	}
	command := []string{"docker", "pull", image}
	if image == docker.RuntimeImage {
		command = []string{"docker", "build", "-t", image, filepath.Join(a.Root, "runtime")}
	}
	return SetupError{image, command}
}

func (a *App) resume(ctx context.Context, q Question) (Task, error) {
	t, err := a.Active(ctx, q)
	var other ActiveError
	if errors.As(err, &other) {
		return t, other
	}
	return t, err
}

func (a *App) sweep(ctx context.Context) error {
	_, unfinished, err := a.sessions(ctx)
	if err != nil {
		return err
	}
	for _, id := range unfinished {
		if err = docker.Remove(id); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) Began(ctx context.Context, id string) (time.Time, error) {
	open, err := a.Profile.OpenLabs(ctx)
	return open[id], err
}

func (a *App) Start(ctx context.Context, q Question) (Task, error) {
	t, err := a.resume(ctx, q)
	if !errors.Is(err, ErrNotRunning) {
		return t, err
	}
	lock, err := a.hold()
	if err != nil {
		return t, err
	}
	defer lock.Close()
	if t, err = a.resume(ctx, q); !errors.Is(err, ErrNotRunning) {
		return t, err
	}
	t.Resumed = false
	if err = a.sweep(ctx); err != nil {
		return t, err
	}
	if t.Question, err = a.latest(ctx, q); err != nil {
		return t, err
	}
	if err = a.installed(ctx, t.Question); err != nil {
		return t, err
	}
	if t.ID, err = a.owner().Launch(ctx, q.Key, t.Question.Exercise); err != nil {
		if ctx.Err() != nil {
			return t, errors.Join(ctx.Err(), a.sweep(context.WithoutCancel(ctx)))
		}
		return t, err
	}
	if err = a.Profile.BeginLab(ctx, t.ID, q.Key, "detached", time.Now()); err != nil {
		return t, errors.Join(err, docker.Remove(t.ID))
	}
	return t, nil
}

func (a *App) Submit(ctx context.Context, t Task) (Result, error) {
	lock, err := a.hold()
	if err != nil {
		return Result{}, err
	}
	defer lock.Close()
	now, err := a.Active(ctx, t.Question)
	if err != nil && !errors.Is(err, ErrNotRunning) {
		return Result{}, err
	}
	if t.ID != "" && t.ID != now.ID {
		return Result{}, ErrSessionChanged
	}
	if now.ID == "" {
		return Result{}, ErrNotRunning
	}
	if now.Question, err = a.latest(ctx, t.Question); err != nil {
		return Result{}, err
	}
	r, err := a.grade(ctx, now)
	if err == nil && r.Passed {
		r.Leftover = a.end(now.ID)
	}
	return r, err
}

func (a *App) end(id string) error {
	if err := docker.Remove(id); err != nil {
		return err
	}
	return a.Profile.EndLab(context.Background(), id)
}

func (a *App) grade(ctx context.Context, t Task) (Result, error) {
	r := Result{Question: t.Question, Submitted: time.Now()}
	var err error
	if r.Passed, r.Output, err = docker.Check(ctx, t.ID, t.Question.Exercise, false); err != nil {
		return r, err
	}
	commands := ""
	if r.Passed {
		commands = docker.Commands(ctx, t.ID)
	}
	if r.Elapsed, err = a.Profile.Submit(ctx, t.ID, r.Submitted, r.Passed, commands); err != nil {
		return r, fmt.Errorf("could not save submission: %w", err)
	}
	return r, nil
}

func (a *App) Discard(ctx context.Context, t Task) error {
	lock, err := a.hold()
	if err != nil {
		return err
	}
	defer lock.Close()
	now, err := a.Active(ctx, t.Question)
	if errors.Is(err, ErrNotRunning) {
		return ErrNotRunning
	}
	if err != nil {
		return err
	}
	if t.ID != "" && t.ID != now.ID {
		return ErrSessionChanged
	}
	return a.end(now.ID)
}
