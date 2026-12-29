package main

import (
	"os"
	"path/filepath"
	"testing"

	"localops/internal/personal"
)

func TestPreviewAndFailedValidation(t *testing.T) {

	root := t.TempDir()
	if e := os.CopyFS(filepath.Join(root, "catalog"), os.DirFS("../../catalog")); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(filepath.Join(root, "labs"), 0700); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", t.TempDir())
	if e := run(t.Context(), root, []string{"generate", "logs", "--seed", "7", "--preview"}); e != nil {
		t.Fatal(e)
	}
	if e := run(t.Context(), root, []string{"generate", "logs", "--id", "unsaved"}); e == nil {
		t.Fatal("no engine")
	}
	entries, e := os.ReadDir(filepath.Join(root, "labs"))
	if e != nil || len(entries) != 0 {
		t.Fatal("saved unvalidated lab")
	}
}

func TestPersonalCommands(t *testing.T) {
	ctx := t.Context()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("LOCALOPS_USER", "")
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{
		{"user", "add", "junior"},
		{"user", "list"},
		{"user", "current"},
		{"--user", "junior", "bookmark", "add", "noisy-telemetry"},
		{"--user=junior", "bookmark", "add", "3"},
		{"--user", "junior", "note", "add", "noisy-telemetry", "one"},
		{"--user", "junior", "note", "edit", "1", "check", "worker's PID"},
		{"--user", "junior", "history", "noisy-telemetry"},
		{"--user", "junior", "notes", "3"},
		{"--user", "junior", "bookmarks"},
	} {
		if err := run(ctx, "../..", args); err != nil {
			t.Fatal(args, err)
		}
	}
	for _, args := range [][]string{
		{"note", "remove", "1"}, {"note", "edit", "1", "not mine"}, {"note", "edit", "0", "zero"}, {"note", "add", "3", " "},
		{"bookmark", "add", "not-a-real-lab"}, {"--user", "missing", "history"},
	} {
		if err := run(ctx, "../..", args); err == nil {
			t.Fatal("unexpected success", args)
		}
	}
	s, err := personal.Open(ctx, "junior")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	notes, err := s.Entries(ctx, "notes", "3")
	if err != nil || len(notes) != 1 || notes[0].Body != "check worker's PID" {
		t.Fatal(notes, err)
	}
	defaultUser, err := personal.Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer defaultUser.Close()
	for _, kind := range []string{"notes", "bookmarks"} {
		entries, err := defaultUser.Entries(ctx, kind, "")
		if err != nil || len(entries) != 0 {
			t.Fatal("shared data", kind, entries, err)
		}
	}
	if marks, err := s.Marks(ctx); err != nil || len(marks) != 1 || marks["3"] != "[ ] *" {
		t.Fatal(marks, err)
	}
	t.Setenv("LOCALOPS_USER", "junior")
	if err = run(ctx, "../..", []string{"bookmark", "remove", "3"}); err != nil {
		t.Fatal(err)
	}
	if err = run(ctx, "../..", []string{"note", "remove", "1"}); err != nil {
		t.Fatal(err)
	}
	if marks, err := s.Marks(ctx); err != nil || len(marks) != 0 {
		t.Fatal(marks, err)
	}
	if notes, err = s.Entries(ctx, "notes", ""); err != nil || len(notes) != 0 {
		t.Fatal(notes, err)
	}
}
