package core

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"localops/internal/docker"
)

func secondWindow(t *testing.T, first *App) *App {
	t.Helper()
	other, err := New(first.Root)
	if err != nil {
		t.Fatal(err)
	}
	if err = other.OpenProfile(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { other.Profile.Close() })
	return other
}

func changed(t *testing.T, app *App, want bool) {
	t.Helper()
	if got, err := app.Sync(t.Context()); err != nil || got != want {
		t.Fatal("change noticed", got, "want", want, err)
	}
}

func TestSync(t *testing.T) {
	one := testApp(t)
	two := secondWindow(t, one)
	ctx := t.Context()
	changed(t, two, true)
	changed(t, two, false)
	if err := one.Profile.Bookmark(ctx, "backup", true); err != nil {
		t.Fatal(err)
	}
	changed(t, two, true)
	changed(t, two, false)
	if v, err := two.Activity(ctx); err != nil || len(Rows(Bookmarks, two.Questions(), v, "", "")) != 1 {
		t.Fatal("bookmark missing in the other window", err)
	}
	q, err := one.Generate("")
	if err != nil {
		t.Fatal(err)
	}
	changed(t, two, true)
	if found := Search(two.Questions(), q.Key, ""); len(found) == 0 || found[0].Key != q.Key {
		t.Fatal("random lab missing in the other window")
	}
}

func TestHold(t *testing.T) {
	one := testApp(t)
	two := secondWindow(t, one)
	lock, err := one.hold()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = two.Submit(t.Context(), Task{Question: two.Local()[0]}); !errors.Is(err, ErrBusy) {
		t.Fatal("submitted during another operation", err)
	}
	if err = two.Discard(t.Context(), Task{Question: two.Local()[0]}); !errors.Is(err, ErrBusy) {
		t.Fatal("closed during another operation", err)
	}
	if err = lock.Close(); err != nil {
		t.Fatal(err)
	}
	if lock, err = two.hold(); err != nil {
		t.Fatal("lock was not released", err)
	}
	lock.Close()
}

func together(apps []*App, run func(int, *App)) {
	var group sync.WaitGroup
	for i, app := range apps {
		group.Go(func() { run(i, app) })
	}
	group.Wait()
}

func TestTwoWindows(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_DOCKER") != "1" {
		t.Skip("set LOCALOPS_TEST_DOCKER=1 to test Docker")
	}
	ctx := t.Context()
	first := testApp(t)
	if err := first.Profile.SelectUser(ctx, "add", "windows"); err != nil {
		t.Fatal(err)
	}
	var apps []*App
	for range 2 {
		app := &App{Root: first.Root, Labs: first.Labs}
		if err := app.OpenProfile(ctx, "windows"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { app.Profile.Close() })
		apps = append(apps, app)
	}
	q := first.Local()[0]
	q.Key = fmt.Sprintf("verify-%d", time.Now().UnixNano())
	slow := q
	slow.Exercise.Setup += "\nsleep 2\n"
	started := make(chan Task, 1)
	go func() {
		task, err := apps[0].Start(ctx, slow)
		if err != nil {
			t.Error(err)
		}
		started <- task
	}()
	seen := false
	for range 100 {
		if all, err := apps[1].owner().Sessions(ctx); err == nil && len(all) == 1 {
			seen = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if running, err := apps[1].Running(ctx); !seen || err != nil || len(running) != 0 {
		t.Error("a lab still being set up looks ready", seen, running, err)
	}
	if _, err := apps[1].Start(ctx, q); !errors.Is(err, ErrBusy) {
		t.Error("started during another start", err)
	}
	task := <-started
	t.Cleanup(func() { docker.Remove(task.ID) })
	changed(t, apps[1], true)
	joined, err := apps[1].Start(ctx, q)
	if err != nil || !joined.Resumed || joined.ID != task.ID {
		t.Fatal("the other window opened a different lab", joined, err)
	}
	if _, err = docker.Exec(ctx, 15, "", "exec", task.ID, "sh", "-ec", q.Exercise.Solutions[0]); err != nil {
		t.Fatal(err)
	}
	errs := make([]error, 2)
	together(apps, func(i int, app *App) { _, errs[i] = app.Submit(ctx, task) })
	for _, err := range errs {
		if err != nil && !errors.Is(err, ErrBusy) && !errors.Is(err, ErrNotRunning) {
			t.Error("unclear answer to a double submit", err)
		}
	}
	if h, err := apps[0].Profile.History(ctx, q.Key); err != nil || len(h) != 1 || !h[0].Passed {
		t.Error("a double submit must be recorded once", h, err)
	}
	orphan, err := apps[0].owner().Launch(ctx, q.Key, q.Exercise)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { docker.Remove(orphan) })
	again, err := apps[1].Start(ctx, q)
	if err != nil || again.Resumed || again.ID == orphan {
		t.Fatal("a half-started lab blocks the next start", again, err)
	}
	t.Cleanup(func() { docker.Remove(again.ID) })
	together(apps, func(i int, app *App) { errs[i] = app.Discard(ctx, again) })
	if errs[0] != nil && errs[1] != nil {
		t.Error("no window could close the lab", errs)
	}
	if running, err := apps[0].Running(ctx); err != nil || len(running) != 0 {
		t.Error("lab left behind", running, err)
	}
}

func TestTerminal(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_DOCKER") != "1" {
		t.Skip("set LOCALOPS_TEST_DOCKER=1 to test Docker")
	}
	ctx := t.Context()
	app := testApp(t)
	for _, catalog := range []bool{false, true} {
		q := app.Local()[0]
		q.Exercise.Catalog = catalog
		id, err := docker.Launch(ctx, q.Exercise)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { docker.Remove(id) })
		shell, err := app.Terminal(ctx, Task{ID: id}, 91, 27)
		if err != nil {
			t.Fatal(err)
		}
		output := make(chan string, 1)
		read := func(until string) string {
			go func() {
				var text strings.Builder
				buffer := make([]byte, 4096)
				for !strings.Contains(text.String(), until) {
					n, err := shell.Read(buffer)
					text.Write(buffer[:n])
					if err != nil {
						break
					}
				}
				output <- text.String()
			}()
			select {
			case text := <-output:
				return text
			case <-time.After(10 * time.Second):
				t.Fatal("no answer from the shell for", until)
				return ""
			}
		}
		fmt.Fprint(shell, "stty size; echo é-$((40+2))\n")
		if text := read("é-42"); !strings.Contains(text, "27 91") {
			t.Fatal(text)
		}
		if err = shell.Resize(ctx, 120, 40); err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(shell, "stty size; echo done-$((40+3))\n")
		if text := read("done-43"); !strings.Contains(text, "40 120") {
			t.Fatal(text)
		}
		before, _ := docker.Exec(ctx, 5, "", "exec", id, "sh", "-c", "ls /tmp/.tools | grep -c shell-")
		shell.Close()
		after, _ := docker.Exec(ctx, 5, "", "exec", id, "sh", "-c", "ls /tmp/.tools | grep -c shell-; ps -o args | grep -cE '^(bash|sh) .*-i$'")
		if strings.TrimSpace(before) != "1" || strings.TrimSpace(after) != "0\n0" {
			t.Fatalf("shell left behind: before %q after %q", before, after)
		}
	}
}
