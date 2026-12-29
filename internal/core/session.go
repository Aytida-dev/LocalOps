package core

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"localops/internal/catalog"
	"localops/internal/docker"
)

var (
	ErrNotRunning     = errors.New("lab is not running")
	ErrSessionChanged = errors.New("lab session changed")
)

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
}

func (t Task) Shell(command ...string) []string {
	return append([]string{"docker", "exec", "-it", t.ID}, command...)
}

func (a *App) owner() docker.Owner {
	return docker.Owner{ID: a.Profile.ID, Label: a.Profile.Owner}
}

func (a *App) Ready(ctx context.Context) error { return docker.CheckEngine(ctx) }

func (a *App) Running(ctx context.Context) (map[string]string, error) {
	return a.owner().Sessions(ctx)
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

func latest(ctx context.Context, q Question) (Question, error) {
	if !q.Exercise.Catalog {
		return q, nil
	}
	d, err := catalog.Lookup(ctx, q.Key)
	if err != nil {
		return q, err
	}
	return stored(d), nil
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

func (a *App) Start(ctx context.Context, q Question) (Task, error) {
	t, err := a.Active(ctx, q)
	var other ActiveError
	if errors.As(err, &other) {
		return t, other
	}
	if !errors.Is(err, ErrNotRunning) {
		return t, err
	}
	t.Resumed = false
	if t.Question, err = latest(ctx, q); err != nil {
		return t, err
	}
	if err = a.installed(ctx, t.Question); err != nil {
		return t, err
	}
	lock, err := a.reserve(ctx)
	if err != nil {
		return t, err
	}
	defer lock.Close()
	if t.ID, err = a.owner().Launch(ctx, q.Key, t.Question.Exercise); err != nil {
		return t, err
	}
	if err = a.Profile.BeginLab(ctx, t.ID, q.Key, "detached", time.Now()); err != nil {
		return t, errors.Join(err, docker.Remove(t.ID))
	}
	return t, nil
}

func (a *App) Submit(ctx context.Context, t Task) (Result, error) {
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
	if now.Question, err = latest(ctx, t.Question); err != nil {
		return Result{}, err
	}
	return a.Grade(ctx, now)
}

func (a *App) Grade(ctx context.Context, t Task) (Result, error) {
	r := Result{Question: t.Question, Submitted: time.Now()}
	var err error
	if r.Passed, r.Output, err = docker.Check(ctx, t.ID, t.Question.Exercise, false); err != nil {
		return r, err
	}
	if r.Elapsed, err = a.Profile.Submit(ctx, t.ID, r.Submitted, r.Passed); err != nil {
		return r, fmt.Errorf("could not save submission: %w", err)
	}
	return r, nil
}

func (a *App) Discard(ctx context.Context, t Task) error {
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
	if err = docker.Remove(now.ID); err != nil {
		return err
	}
	return a.Profile.EndLab(context.Background(), now.ID)
}
