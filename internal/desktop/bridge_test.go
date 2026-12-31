package desktop

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"localops/internal/catalog"
)

func testBridge(t *testing.T) *Bridge {
	t.Helper()
	state, root := t.TempDir(), t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	catalog.Server = ""
	if err := os.CopyFS(filepath.Join(root, "labs"), os.DirFS("../../labs")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(state, "localops"), 0700); err != nil {
		t.Fatal(err)
	}
	doc := catalog.Document{ID: 3, Slug: "noisy-telemetry", Title: "Noisy telemetry", Topic: "Processes", Difficulty: "Easy", Question: "Fix it", Setup: "true", Check: "true", Solution: "true"}
	if err := catalog.Save(filepath.Join(state, "localops", "questions.json"), []catalog.Document{doc}, time.Now()); err != nil {
		t.Fatal(err)
	}
	b := open(t.Context(), root, "")
	if b.fail != nil {
		t.Fatal(b.fail)
	}
	t.Cleanup(b.close)
	return b
}

func view(t *testing.T, b *Bridge) View {
	t.Helper()
	v, err := b.View()
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestView(t *testing.T) {
	b := testBridge(t)
	v := view(t, b)
	if v.Online || v.Copied == 0 || len(v.Groups) != 9 || len(v.Labs) < 2 {
		t.Fatal(v.Online, v.Copied, v.Groups, len(v.Labs))
	}
	first := v.Labs[0]
	if first.Key != "3" || first.Local || !slices.Equal(first.Groups, []string{"Linux Processes"}) || !v.Labs[1].Local {
		t.Fatal(first, v.Labs[1])
	}
	if err := b.Bookmark("backup", true); err != nil {
		t.Fatal(err)
	}
	if err := b.SaveNote("3", 0, "check the parent process"); err != nil {
		t.Fatal(err)
	}
	v = view(t, b)
	saved := slices.IndexFunc(v.Labs, func(l Lab) bool { return l.Saved })
	if v.Labs[saved].Key != "backup" || len(v.Notes) != 1 || v.Notes[0].Key != "3" {
		t.Fatal(saved, v.Notes)
	}
	found, err := b.Search("parent process")
	if err != nil || len(found) != 1 || found[0] != (Found{"3", "check the parent process"}) {
		t.Fatal(found, err)
	}
	if found, err = b.Search("telemetry"); err != nil || len(found) != 1 || found[0].Note != "" {
		t.Fatal(found, err)
	}
	if err = b.RemoveNote(v.Notes[0].ID); err != nil || len(view(t, b).Notes) != 0 {
		t.Fatal(err)
	}
	key, err := b.Random()
	if err != nil || !slices.ContainsFunc(view(t, b).Labs, func(l Lab) bool { return l.Key == key && l.Local }) {
		t.Fatal(key, err)
	}
}

func TestProfiles(t *testing.T) {
	b := testBridge(t)
	first := view(t, b).Profile
	if err := b.Bookmark("backup", true); err != nil {
		t.Fatal(err)
	}
	if err := b.Add("sam"); err != nil {
		t.Fatal(err)
	}
	if v := view(t, b); v.Profile != "sam" || slices.ContainsFunc(v.Labs, func(l Lab) bool { return l.Saved }) {
		t.Fatal("new profile is not empty", v.Profile)
	}
	if err := b.Add("SAM"); err == nil {
		t.Fatal("added the same name twice")
	}
	if err := b.Add("a b"); err == nil {
		t.Fatal("added a name with a space")
	}
	if err := b.Switch("nobody"); err == nil || view(t, b).Profile != "sam" {
		t.Fatal("switched to an unknown profile", err)
	}
	people, err := b.People()
	if err != nil || len(people) != 2 || people[0].Name != first || people[1].Name != "sam" {
		t.Fatal(people, err)
	}
	if err = b.SetTheme("dark"); err != nil || b.Theme() != "dark" {
		t.Fatal(b.Theme(), err)
	}
	next := open(t.Context(), b.current().Root, "")
	defer next.close()
	if next.fail != nil || view(t, next).Profile != "sam" || next.Theme() != "dark" {
		t.Fatal("did not remember the last profile and theme", next.fail)
	}
}

func TestPlay(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_DOCKER") != "1" {
		t.Skip("set LOCALOPS_TEST_DOCKER=1 to test Docker")
	}
	b := testBridge(t)
	who := view(t, b).Profile
	cancelled := make(chan error, 1)
	go func() {
		_, err := b.Start(who, "backup")
		cancelled <- err
	}()
	for range 200 {
		b.mu.Lock()
		waiting := b.stop[who] != nil
		b.mu.Unlock()
		if waiting {
			break
		}
		time.Sleep(time.Millisecond)
	}
	b.Cancel(who)
	if err := <-cancelled; err == nil {
		t.Fatal("cancelling did not stop the start")
	}
	if now, err := b.Active(); err != nil || now.ID != "" {
		t.Fatal("a cancelled lab is running", now, err)
	}
	started, err := b.Start(who, "backup")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Discard(who, "backup", started.ID) })
	if err = b.Add("sam"); err != nil {
		t.Fatal(err)
	}
	if now, err := b.Active(); err != nil || now.ID != "" {
		t.Fatal("sam sees the other profile's lab", now, err)
	}
	if people, err := b.People(); err != nil || people[0].Running != "The stalled backup" {
		t.Fatal(people, err)
	}
	if r, err := b.Submit(who, "backup", started.ID); err != nil || r.Passed {
		t.Fatal("submitting for the first profile", r, err)
	}
	if err = b.Switch(who); err != nil {
		t.Fatal(err)
	}
	now, err := b.Active()
	if err != nil || now.ID != started.ID || time.Since(time.UnixMilli(now.Started)) > time.Minute {
		t.Fatal(now, err)
	}
	shell, err := b.OpenShell(started.ID, 90, 25)
	if err != nil {
		t.Fatal(err)
	}
	if err = b.WriteShell(shell, "chmod 700 bin/backup && ./bin/backup; echo done-$((40+2))\n"); err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for !strings.Contains(text.String(), "done-42") {
		out := b.ReadShell(shell)
		text.Write(out.Data)
		if out.Ended {
			t.Fatal("the shell ended", text.String())
		}
	}
	if r, err := b.Submit(who, "backup", started.ID); err != nil || !r.Passed || r.Leftover != "" {
		t.Fatal(r, err)
	}
	if v := view(t, b); v.Passed != 1 || len(v.Attempts) != 2 || !v.Attempts[0].Passed {
		t.Fatal(v.Passed, v.Attempts)
	}
	r, err := b.Review("backup")
	if err != nil || r.Failed != 1 || r.Elapsed <= 0 || r.Commands != "chmod 700 bin/backup && ./bin/backup; echo done-$((40+2))" {
		t.Fatal(r, err)
	}
}
