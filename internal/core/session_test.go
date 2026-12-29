package core

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"localops/internal/docker"
	"localops/internal/generator"
)

func TestSessionLifecycle(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_DOCKER") != "1" {
		t.Skip("set LOCALOPS_TEST_DOCKER=1 to test Docker")
	}
	ctx := t.Context()
	first := testApp(t)
	if err := first.Profile.SelectUser(ctx, "add", "second"); err != nil {
		t.Fatal(err)
	}
	second := &App{Labs: first.Labs}
	if err := second.OpenProfile(ctx, "second"); err != nil {
		t.Fatal(err)
	}
	defer second.Profile.Close()
	q := first.Local()[0]
	q.Key = fmt.Sprintf("verify-%d", time.Now().UnixNano())
	if _, err := first.Submit(ctx, Task{Question: q}); !errors.Is(err, ErrNotRunning) {
		t.Fatal("submitted without a lab", err)
	}
	task, err := first.Start(ctx, q)
	if err != nil || task.Resumed {
		t.Fatal(task, err)
	}
	t.Cleanup(func() { docker.Remove(task.ID) })
	other := q
	other.Key += "-other"
	var active ActiveError
	if _, err = first.Start(ctx, other); !errors.As(err, &active) || active.Key != q.Key {
		t.Fatal("one profile started two simultaneous tasks", err)
	}
	copied, err := second.Start(ctx, q)
	if err != nil || copied.ID == task.ID || copied.Container == task.Container {
		t.Fatal("profiles share session", copied, err)
	}
	t.Cleanup(func() { docker.Remove(copied.ID) })
	if again, err := first.Start(ctx, q); err != nil || !again.Resumed || again.ID != task.ID {
		t.Fatal("lost the running lab", again, err)
	}
	if _, err = first.Submit(ctx, Task{Question: q, ID: "stale"}); !errors.Is(err, ErrSessionChanged) {
		t.Fatal("graded a different session", err)
	}
	if r, err := first.Submit(ctx, task); err != nil || r.Passed || r.Output == "" {
		t.Fatal(r, err)
	}
	if _, err = docker.Exec(ctx, 15, "", "exec", task.ID, "sh", "-ec", q.Exercise.Solutions[0]); err != nil {
		t.Fatal(err)
	}
	if r, err := first.Submit(ctx, task); err != nil || !r.Passed || r.Elapsed <= 0 {
		t.Fatal(r, err)
	}
	if marks, err := first.Profile.Marks(ctx); err != nil || !marks[q.Key].Passed {
		t.Fatal(marks, err)
	}
	if marks, err := second.Profile.Marks(ctx); err != nil || len(marks) > 0 {
		t.Fatal(marks, err)
	}
	h, err := first.Profile.History(ctx, q.Key)
	if err != nil || len(h) != 2 || !h[0].Passed || h[1].Passed || h[0].Session != h[1].Session || h[0].Elapsed < h[1].Elapsed {
		t.Fatal(h, err)
	}
	if r, err := second.Submit(ctx, copied); err != nil || r.Passed {
		t.Fatal(r, err)
	}
	for _, step := range []struct {
		app  *App
		task Task
	}{{first, task}, {second, copied}} {
		if err = step.app.Discard(ctx, step.task); err != nil {
			t.Fatal(err)
		}
		if running, err := step.app.Running(ctx); err != nil || len(running) != 0 {
			t.Fatal("lab still running", running, err)
		}
	}
	if err = first.Discard(ctx, task); !errors.Is(err, ErrNotRunning) {
		t.Fatal("discarded twice", err)
	}
}

func TestMixedLab(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_DOCKER") != "1" {
		t.Skip("set LOCALOPS_TEST_DOCKER=1 to test Docker")
	}
	key, mixed, err := generator.Build("permissions symlinks ports logs csv processes", "", 42)
	if err != nil {
		t.Fatal(err)
	}
	if err = docker.Validate(t.Context(), key, mixed); err != nil {
		t.Fatal(err)
	}
}
