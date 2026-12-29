package docker

import (
	"fmt"
	"os"
	"testing"
	"time"

	"localops/internal/generator"
	"localops/internal/lab"
	"localops/internal/personal"
)

func TestSessionLifecycle(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_DOCKER") != "1" {
		t.Skip("set LOCALOPS_TEST_DOCKER=1 to test Docker")
	}
	ctx := t.Context()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	state, err := personal.Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer state.Close()
	if err = state.SelectUser(ctx, "add", "second"); err != nil {
		t.Fatal(err)
	}
	second, err := personal.Open(ctx, "second")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	labs, err := lab.Load("../../labs")
	if err != nil {
		t.Fatal(err)
	}
	if e := CheckEngine(ctx); e != nil {
		t.Fatal(e)
	}
	key := fmt.Sprintf("verify-%d", time.Now().UnixNano())
	exercise := labs["backup"]
	if e := Manage(ctx, state, "up", key, exercise); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := removeLab("localops-" + key); e != nil {
			t.Error(e)
		}
	})
	if id, e := StartDetached(ctx, state, key+"-other", exercise); e == nil {
		removeLab(id)
		t.Fatal("one profile started two simultaneous tasks")
	}
	if err = Manage(ctx, second, "up", key, exercise); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := Manage(ctx, second, "down", key, exercise); err != nil {
			t.Error(err)
		}
	}()
	m, e := Sessions(ctx, state)
	if e != nil || m[key] == "" {
		t.Fatal("session missing", e)
	}
	m2, err := Sessions(ctx, second)
	if err != nil || m2[key] == "" || m2[key] == m[key] {
		t.Fatal("profiles share session", m, m2, err)
	}
	if e = Manage(ctx, state, "up", key, exercise); e != nil {
		t.Fatal(e)
	}
	if e = Manage(ctx, state, "check", key, exercise); e != ErrUnsolved {
		t.Fatal(e)
	}
	if _, e = Exec(ctx, 15, "", "exec", m[key], "sh", "-ec", exercise.Solutions[0]); e != nil {
		t.Fatal(e)
	}
	if e = Manage(ctx, state, "check", key, exercise); e != nil {
		t.Fatal("grade", e)
	}
	if marks, err := state.Marks(ctx); err != nil || marks[key] != "[x]" {
		t.Fatal(marks, err)
	}
	if marks, err := second.Marks(ctx); err != nil || len(marks) > 0 {
		t.Fatal(marks, err)
	}
	h, err := state.History(ctx, key)
	if err != nil || len(h) != 2 || !h[0].Passed || h[1].Passed || h[0].Session != h[1].Session || h[0].Elapsed < h[1].Elapsed {
		t.Fatal(h, err)
	}
	if e = Manage(ctx, second, "check", key, exercise); e != ErrUnsolved {
		t.Fatal(e)
	}
	k, mixed, e := generator.Build("permissions symlinks ports logs csv processes", "", 42)
	if e != nil {
		t.Fatal(e)
	}
	if e = Validate(ctx, k, mixed); e != nil {
		t.Fatal(e)
	}
}
