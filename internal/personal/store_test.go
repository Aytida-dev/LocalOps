package personal

import (
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMigrationAndProfiles(t *testing.T) {
	ctx := t.Context()
	base := t.TempDir()
	t.Setenv("XDG_STATE_HOME", base)
	dir := filepath.Join(base, "localops")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"3", "resume-worker"} {
		if err := os.WriteFile(filepath.Join(dir, key), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	account, err := user.Current()
	if err != nil || s.Name != account.Username[strings.LastIndex(account.Username, `\`)+1:] || s.ID != 1 {
		t.Fatal("default", s.Name, err)
	}
	if info, err := os.Stat(s.Path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	if marks, err := s.Marks(ctx); err != nil || len(marks) != 2 || marks["3"].String() != "[x]" {
		t.Fatal(marks, err)
	}
	if h, err := s.History(ctx, ""); err != nil || len(h) != 0 {
		t.Fatal(h, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "later"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.SelectUser(ctx, "add", "student-2"); err != nil {
		t.Fatal(err)
	}
	if err := s.SelectUser(ctx, "add", "Student-2"); err == nil {
		t.Fatal("duplicate profile")
	}
	if err := s.SelectUser(ctx, "use", "student-2"); err != nil {
		t.Fatal(err)
	}
	if err := s.SelectUser(ctx, "use", "missing"); err == nil {
		t.Fatal("accepted missing user")
	}
	other, err := Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if other.Name != "student-2" || other.Owner == s.Owner {
		t.Fatal(other.Name)
	}
	if marks, err := other.Marks(ctx); err != nil || len(marks) > 0 {
		t.Fatal(marks, err)
	}
	if marks, err := s.Marks(ctx); err != nil || len(marks) != 2 {
		t.Fatal("re-import", marks, err)
	}
}

func TestTimedAttempts(t *testing.T) {
	ctx := t.Context()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, err := Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.SelectUser(ctx, "add", "learner2"); err != nil {
		t.Fatal(err)
	}
	other, err := Open(ctx, "learner2")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	start := time.UnixMilli(1700000000123)
	if err = s.BeginLab(ctx, "container", "3", "detached", start); err != nil {
		t.Fatal(err)
	}
	if _, err = other.Submit(ctx, "container", start, true, ""); err == nil {
		t.Fatal("foreign submission")
	}
	if err = s.Bookmark(ctx, "3", true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Submit(ctx, "container", start.Add(time.Second), false, ""); err != nil {
		t.Fatal(err)
	}
	if marks, err := s.Marks(ctx); err != nil || marks["3"].String() != "[ ] *" {
		t.Fatal(marks, err)
	}
	elapsed := 7023 * time.Millisecond
	if got, err := s.Submit(ctx, "container", start.Add(elapsed), true, ""); err != nil || got != elapsed {
		t.Fatal(got, err)
	}
	if err = s.EndLab(ctx, "container"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Submit(ctx, "container", start, true, ""); err == nil {
		t.Fatal("late submission")
	}
	h, err := s.History(ctx, "3")
	if err != nil || len(h) != 2 || !h[0].Passed || h[1].Passed || h[0].Elapsed != elapsed || !h[0].Submitted.Equal(start.Add(elapsed)) || h[1].Elapsed != time.Second || h[0].Session != h[1].Session {
		t.Fatal(h, err)
	}
	if marks, err := s.Marks(ctx); err != nil || marks["3"].String() != "[x] *" {
		t.Fatal(marks, err)
	}
	if h, err := other.History(ctx, ""); err != nil || len(h) != 0 {
		t.Fatal(h, err)
	}
	if h, err := s.History(ctx, "workers"); err != nil || len(h) != 0 {
		t.Fatal(h, err)
	}
}

func TestUpgradeHostnameProfile(t *testing.T) {
	ctx := t.Context()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, err := Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	owner, name := s.Owner, s.Name
	if _, err = s.ExecContext(ctx, "UPDATE users SET name='test-host.local' WHERE id=1; PRAGMA user_version=1;"); err != nil {
		t.Fatal(err)
	}
	if err = s.Bookmark(ctx, "3", true); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	marks, err := s.Marks(ctx)
	if err != nil || s.ID != 1 || s.Name != name || s.Owner != owner || marks["3"].String() != "[ ] *" {
		t.Fatal(err, s.Name, marks)
	}
	if _, err = s.ExecContext(ctx, "UPDATE users SET name='test-host.local' WHERE id=1; PRAGMA user_version=1;"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ExecContext(ctx, "INSERT INTO users(name,created_ms) VALUES(?,0)", name); err != nil {
		t.Fatal(err)
	}
	second, err := Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if second.ID != 2 || second.Name != name {
		t.Fatal(second.Name)
	}
	if marks, err := second.Marks(ctx); err != nil || len(marks) != 0 {
		t.Fatal("profile data merged", marks, err)
	}
}

func TestNotesBelongToProfile(t *testing.T) {
	ctx := t.Context()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	owner, err := Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if err = owner.SelectUser(ctx, "add", "junior"); err != nil {
		t.Fatal(err)
	}
	junior, err := Open(ctx, "junior")
	if err != nil {
		t.Fatal(err)
	}
	defer junior.Close()
	id, err := junior.SaveNote(ctx, "3", 0, " one ")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = junior.SaveNote(ctx, "3", id, "check worker's PID"); err != nil {
		t.Fatal(err)
	}
	if _, err = junior.SaveNote(ctx, "3", 0, " "); err == nil {
		t.Fatal("saved an empty note")
	}
	if _, err = owner.SaveNote(ctx, "3", id, "not mine"); err == nil {
		t.Fatal("edited another profile's note")
	}
	if err = owner.RemoveNote(ctx, id); err == nil {
		t.Fatal("removed another profile's note")
	}
	if list, err := owner.Entries(ctx, "notes", ""); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
	if list, err := junior.Entries(ctx, "notes", "3"); err != nil || len(list) != 1 || list[0].Body != "check worker's PID" {
		t.Fatal(list, err)
	}
	if err = junior.RemoveNote(ctx, id); err != nil {
		t.Fatal(err)
	}
}

func TestReview(t *testing.T) {
	ctx := t.Context()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, err := Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ExecContext(ctx, "DROP TABLE commands"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if s, err = Open(ctx, ""); err != nil {
		t.Fatal("a database from an older version did not open", err)
	}
	defer s.Close()
	if r, err := s.Review(ctx, "3", 0); err != nil || r != (Review{}) {
		t.Fatal("review without a pass", r, err)
	}
	start := time.UnixMilli(1700000000000)
	play := func(id, commands string, results ...bool) {
		if err := s.BeginLab(ctx, id, "3", "detached", start); err != nil {
			t.Fatal(err)
		}
		for i, passed := range results {
			if !passed {
				_, err = s.Submit(ctx, id, start.Add(time.Duration(i+1)*time.Second), false, "")
			} else {
				_, err = s.Submit(ctx, id, start.Add(time.Duration(i+1)*time.Second), true, commands)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if err := s.EndLab(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	play("one", "rm run/close.lock\n./close-books", false, false, true)
	play("two", "", true)
	play("three", "", false)
	first := Review{3 * time.Second, 2, "rm run/close.lock\n./close-books"}
	for session, want := range map[int64]Review{0: {Elapsed: time.Second}, 1: first, 3: {Elapsed: time.Second}} {
		if r, err := s.Review(ctx, "3", session); err != nil || r != want {
			t.Fatal(session, r, err)
		}
	}
	if err = s.SelectUser(ctx, "add", "learner2"); err != nil {
		t.Fatal(err)
	}
	other, err := Open(ctx, "learner2")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if r, err := other.Review(ctx, "3", 1); err != nil || r != (Review{}) {
		t.Fatal("another profile's review", r, err)
	}
}
