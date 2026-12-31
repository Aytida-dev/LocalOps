package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"localops/internal/catalog"
	"localops/internal/core"
	"localops/internal/lab"
	"localops/internal/update"
)

func testModel(t *testing.T) *model {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	catalog.Server = ""
	labs, err := lab.Load("../../labs")
	if err != nil {
		t.Fatal(err)
	}
	app := &core.App{Labs: labs}
	if err = app.OpenProfile(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Profile.Close() })
	saveCatalog(t, app, "Noisy telemetry")
	m, err := load(t.Context(), app)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func saveCatalog(t *testing.T, app *core.App, title string) {
	t.Helper()
	question := func(id int, slug, title, topic, level, solution string) catalog.Document {
		return catalog.Document{ID: id, Slug: slug, Title: title, Topic: topic, Difficulty: level, Question: "Repair it", Setup: "true", Check: "true", Solution: solution}
	}
	docs := []catalog.Document{
		question(1, "importer-denied", "Importer denied", "PostgreSQL", "Medium", "true"),
		question(3, "noisy-telemetry", title, "Processes", "Easy", `kill "$(cat .tools/trace.pid)"`),
		question(13, "container-inventory", "Container inventory", "Linux namespaces", "Medium", "true"),
		question(14, "retired-spool", "Retired spool", "File descriptors", "Medium", "true"),
		question(24, "queued-batches", "Queued batches", "JSON processing", "Medium", "true"),
		question(26, "invisible-release", "Invisible release", "Filesystem", "Hard", "true"),
	}
	saved := time.Date(2026, 12, 30, 14, 5, 0, 0, time.Local)
	if err := catalog.Save(filepath.Join(filepath.Dir(app.Profile.Path), "questions.json"), docs, saved); err != nil {
		t.Fatal(err)
	}
	app.Profile.Close()
	if err := app.OpenProfile(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
}

func TestOfflineNavigation(t *testing.T) {
	m := testModel(t)
	m.Update(m.action("initial", core.Question{})())
	if len(m.rows) != len(m.order) || len(m.rows) < 12 || !strings.Contains(m.notice, "Docker isn’t installed") {
		t.Fatal(m.notice, len(m.rows))
	}
	m.key("/")
	for _, ch := range "Noisy Telemetry" {
		m.Update(tea.KeyPressMsg{Code: ch, Text: string(ch)})
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(m.rows) != 1 || m.rows[0].Key != "3" {
		t.Fatal(m.query, len(m.rows))
	}
	m.key("b")
	m.key("2")
	if len(m.rows) != 1 || m.rows[0].Key != "3" {
		t.Fatal("bookmark")
	}
	m.key("n")
	m.input.SetValue("Find writer")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.key("4")
	if len(m.rows) != 1 || m.rows[0].Note.Body != "Find writer" {
		t.Fatal("note missing")
	}
	m.key("e")
	m.input.SetValue("Recheck after stopping")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(m.rows) != 1 || m.rows[0].Note.Body != "Recheck after stopping" {
		t.Fatal("edit")
	}
	m.key("x")
	m.key("esc")
	if len(m.rows) != 1 {
		t.Fatal("cancel deleted note")
	}
	m.key("x")
	m.key("y")
	if len(m.rows) != 0 {
		t.Fatal("delete failed")
	}
	m.key("2")
	m.key("b")
	if len(m.rows) != 0 {
		t.Fatal("bookmark removal")
	}
	m.key("1")
	m.query = "3"
	m.filter()
	if len(m.rows) != 1 || m.rows[0].Slug != "noisy-telemetry" {
		t.Fatal("numeric filter")
	}
	m.key("v")
	if !strings.Contains(m.View().Content, "trace.pid") {
		t.Fatal("reference hidden")
	}
	m.key("esc")
	if strings.Contains(m.View().Content, "trace.pid") {
		t.Fatal("spoiler")
	}
	m.key("s")
	if m.busy != "start" {
		t.Fatal("start")
	}
	m.Update(m.action("start", m.rows[0].Question)())
	if m.busy != "" || m.notice == "" {
		t.Fatal("docker missing")
	}
}

func TestHistoryAndResizing(t *testing.T) {
	m := testModel(t)
	ctx := t.Context()
	start := time.UnixMilli(1700000000000)
	if err := m.app.Profile.BeginLab(ctx, "test", "backup", "detached", start); err != nil {
		t.Fatal(err)
	}
	if _, err := m.app.Profile.Submit(ctx, "test", start.Add(time.Minute), false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := m.app.Profile.Submit(ctx, "test", start.Add(75*time.Second), true, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := m.app.Profile.SaveNote(ctx, "backup", 0, strings.Repeat("test ☕ abc ", 80)); err != nil {
		t.Fatal(err)
	}
	if err := m.refresh(); err != nil {
		t.Fatal(err)
	}
	m.key("3")
	content := ansi.Strip(m.View().Content)
	for _, value := range []string{"PASS", "FAIL", "1m15s", "Session 1"} {
		if !strings.Contains(content, value) {
			t.Fatal(content)
		}
	}
	for _, size := range [][2]int{{48, 14}, {78, 18}, {80, 24}, {96, 25}, {132, 42}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, key := range []string{"1", "end", "2", "3", "4", "enter", "end", "v", "esc", "/"} {
			m.key(key)
			text := m.View().Content
			if lg.Width(text) > size[0] || lg.Height(text) != size[1] {
				t.Fatalf("%s %v got %dx%d\n%s", key, size, lg.Width(text), lg.Height(text), ansi.Strip(text))
			}
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	}
}

func TestSingleActiveTask(t *testing.T) {
	m := testModel(t)
	q := m.questions["backup"]
	_, shell := m.Update(result{action: "start", q: q, running: map[string]string{"backup": "one"}})
	if shell == nil {
		t.Fatal("missing inline shell")
	}
	m.Update(result{action: "pause"})
	m.query = "backup"
	m.filter()
	if m.key("s") == nil {
		t.Fatal("cannot resume active task")
	}
	m.Update(result{action: "pause"})
	m.key("4")
	if !strings.Contains(ansi.Strip(m.View().Content), "Task started  backup") {
		t.Fatal("missing persistent banner")
	}
	m.key("d")
	if m.pending.Key != "backup" || m.confirm != "stop" {
		t.Fatal("stop must target active lab on an empty tab")
	}
	m.key("esc")
	m.key("1")
	if cmd := m.key("s"); cmd != nil || m.busy != "" {
		t.Fatal("allowed a second launch")
	}
	m.key("enter")
	if cmd := m.key("enter"); cmd != nil {
		t.Fatal("Enter bypassed single-task rule")
	}
	m.Update(result{action: "initial", running: map[string]string{}})
	if m.active().Key != "backup" {
		t.Fatal("late initial result cleared task")
	}
	m.Update(taskStatus{id: "old", running: map[string]string{}})
	if m.active().Key != "backup" {
		t.Fatal("stale poll cleared task")
	}
	m.Update(taskStatus{id: "one", running: map[string]string{}})
	if len(m.running) != 0 || m.watched != "" || m.key("s") == nil {
		t.Fatal("slot not released")
	}
}

func TestExactLabBeforeTaskText(t *testing.T) {
	m := testModel(t)
	m.query = "release"
	m.filter()
	if len(m.rows) == 0 || m.rows[0].Key != "release" {
		t.Fatal("expected an exact lab first")
	}
}

func TestExitReleasesTask(t *testing.T) {
	m := testModel(t)
	q := m.questions["backup"]
	m.Update(result{action: "start", q: q, running: map[string]string{"backup": "one"}})
	if _, cmd := m.Update(shellExit{q: q, id: "old"}); cmd != nil || m.busy != "" {
		t.Fatal("stale exit tried to stop a different session")
	}
	if _, cmd := m.Update(shellExit{q: q, id: "one"}); cmd == nil || m.busy != "stop" {
		t.Fatal("exit did not request cleanup")
	}
	m.Update(result{action: "stop", q: q, running: map[string]string{}})
	if m.active().Key != "" || m.watched != "" || strings.Contains(ansi.Strip(m.View().Content), "Task started") {
		t.Fatal("task still live")
	}
	if m.key("s") == nil {
		t.Fatal("cannot launch next task")
	}
}

func TestCategoryFilterAndProgress(t *testing.T) {
	m := testModel(t)
	ctx := t.Context()
	for _, key := range []string{"3", "1"} {
		if err := m.app.Profile.Bookmark(ctx, key, true); err != nil {
			t.Fatal(err)
		}
		if _, err := m.app.Profile.SaveNote(ctx, key, 0, "review"); err != nil {
			t.Fatal(err)
		}
		if err := m.app.Profile.BeginLab(ctx, key, key, "detached", time.Now()); err != nil {
			t.Fatal(err)
		}
		if _, err := m.app.Profile.Submit(ctx, key, time.Now(), true, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.refresh(); err != nil {
		t.Fatal(err)
	}
	if m.categories[0].Total != len(m.order) || m.categories[0].Passed != 2 {
		t.Fatal(m.categories)
	}
	m.key("f")
	for _, size := range [][2]int{{48, 14}, {80, 24}, {125, 30}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m.key("end")
		screen := m.View().Content
		if lg.Width(screen) > size[0] || lg.Height(screen) != size[1] || !strings.Contains(screen, "Shell & Data") {
			t.Fatal(ansi.Strip(screen))
		}
	}
	m.key("home")
	for _, g := range m.categories {
		if g.Name == "Linux Processes" {
			break
		}
		m.key("down")
	}
	if m.categories[m.picker].Passed != 1 {
		t.Fatal(m.categories)
	}
	m.key("enter")
	if m.category != "Linux Processes" || len(m.rows) < 5 {
		t.Fatal(m.category, len(m.rows))
	}
	m.query = "easy"
	m.filter()
	if len(m.rows) != 1 || m.rows[0].Key != "3" {
		t.Fatal("search ignored category")
	}
	for _, tab := range []string{"2", "3", "4"} {
		m.key(tab)
		if len(m.rows) != 1 || m.rows[0].Key != "3" {
			t.Fatal("tab filter", tab)
		}
	}
	m.key("f")
	m.key("home")
	m.key("esc")
	if m.category != "Linux Processes" {
		t.Fatal("cancel changed filter")
	}
	m.key("esc")
	if m.category != "" || len(m.rows) != 2 {
		t.Fatal("clear category")
	}
}

func TestFirstRunSetup(t *testing.T) {
	m := testModel(t)
	q := m.questions["backup"]
	missing := core.SetupError{Image: "alpine:3.22", Command: []string{"docker", "pull", "alpine:3.22"}}
	m.Update(result{action: "start", q: q, err: missing, running: map[string]string{}})
	if m.confirm != "setup" || !strings.Contains(ansi.Strip(m.View().Content), "one-time image download") {
		t.Fatal("setup was not offered", m.confirm, m.notice)
	}
	if cmd := m.key("esc"); cmd != nil || m.confirm != "" || m.busy != "" {
		t.Fatal("cancel started the download")
	}
	m.Update(result{action: "start", q: q, err: missing, running: map[string]string{}})
	if cmd := m.key("y"); cmd == nil || m.busy != "setup" {
		t.Fatal("download did not start")
	}
	if _, cmd := m.Update(setupExit{errors.New("offline")}); cmd != nil || m.busy != "" || !strings.Contains(m.notice, "Setup failed") {
		t.Fatal("failed download", m.notice)
	}
	m.pending = q
	if _, cmd := m.Update(setupExit{}); cmd == nil || m.busy != "start" {
		t.Fatal("lab did not start after setup")
	}
}

func TestDockerProblems(t *testing.T) {
	m := testModel(t)
	q := m.questions["backup"]
	missing := core.DockerProblem{Text: "Docker isn’t installed, so labs can’t start", Link: "https://docs.docker.com/get-docker/"}
	for _, action := range []string{"initial", "start"} {
		m.notice = ""
		m.Update(result{action: action, q: q, err: missing})
		if text := ansi.Strip(m.View().Content); m.busy != "" || !strings.Contains(text, "isn’t installed, so labs can’t start • docs.docker.com/get-docker") {
			t.Error(action, m.notice)
		}
	}
	m.Update(result{action: "initial", err: core.DockerProblem{Text: "Docker isn’t running, so labs can’t start. Open Docker to fix this"}})
	if m.notice != "Docker isn’t running, so labs can’t start. Open Docker to fix this" {
		t.Error(m.notice)
	}
}

func TestRandomLab(t *testing.T) {
	m := testModel(t)
	m.app.Root = t.TempDir()
	m.key("g")
	if !strings.Contains(m.notice, "Could not create a lab") || m.busy != "" {
		t.Fatal(m.notice)
	}
	if err := os.Mkdir(filepath.Join(m.app.Root, "labs"), 0700); err != nil {
		t.Fatal(err)
	}
	total := len(m.order)
	m.key("3")
	m.query = "backup"
	m.key("g")
	r := m.rows[m.index]
	if len(m.order) != total+1 || m.tab != browse || !m.detail || r.Key != m.order[total] || m.categories[0].Total != total+1 {
		t.Fatal(m.notice, r.Key)
	}
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "New lab "+r.Key) || !strings.Contains(view, "OBJECTIVE") {
		t.Fatal(view)
	}
	if cmd := m.key("s"); cmd == nil || m.busy != "start" {
		t.Fatal("random lab did not start")
	}
	m.busy = ""
	m.category = "Databases"
	m.filter()
	m.key("g")
	if len(m.order) != total+1 || !strings.Contains(m.notice, "No random labs for Databases") {
		t.Fatal(m.notice)
	}
	m.category = "Shell & Data"
	m.key("g")
	if len(m.order) != total+2 || !strings.HasPrefix(m.rows[m.index].Key, "csv-") {
		t.Fatal(m.notice)
	}
	m.running = map[string]string{"backup": "id"}
	m.key("g")
	if len(m.order) != total+2 || !strings.Contains(m.notice, "active task") {
		t.Fatal("created a lab during a task", m.notice)
	}
}

func TestLostConnection(t *testing.T) {
	m := testModel(t)
	if _, cmd := m.Update(synced{}); m.linking || cmd == nil {
		t.Fatal("connected without a reason")
	}
	m.Update(synced{due: true})
	if !m.linking || m.manual {
		t.Fatal("a lost connection was not retried")
	}
}

func TestOnlineSwitch(t *testing.T) {
	m := testModel(t)
	header := func(want string) {
		t.Helper()
		if top, _, _ := strings.Cut(ansi.Strip(m.View().Content), "\n"); !strings.Contains(top, want) {
			t.Fatalf("want %q in %q", want, top)
		}
	}
	header("o ○ Offline • saved 30 Dec")
	cmd := m.key("o")
	if cmd == nil || !m.linking {
		t.Fatal("switch did not connect")
	}
	header("◌ Connecting…")
	m.Update(cmd())
	header("○ Offline")
	if m.linking || m.manual || !strings.Contains(m.notice, "https://") {
		t.Fatal(m.notice)
	}
	m.key("o")
	if cmd = m.key("o"); cmd != nil || m.linking || !m.manual || !strings.Contains(m.notice, "using questions saved 30 Dec 14:05") {
		t.Fatal("switch did not go offline", m.notice)
	}
	m.Update(connected{err: context.Canceled})
	if !strings.Contains(m.notice, "using questions saved") {
		t.Fatal("cancelled attempt changed the notice", m.notice)
	}
	m.key("r")
	if m.linking {
		t.Fatal("refresh ignored the offline choice")
	}
	m.busy, m.manual = "", false
	m.key("r")
	if !m.linking {
		t.Fatal("refresh did not retry")
	}
	for _, size := range [][2]int{{48, 14}, {72, 16}, {90, 24}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, linking := range []bool{true, false} {
			m.linking = linking
			text := m.View().Content
			if lg.Width(text) > size[0] || lg.Height(text) != size[1] {
				t.Fatal(ansi.Strip(text))
			}
			header("o ")
		}
		header("○ Offline")
	}
}

func TestNewQuestionsKeepPlace(t *testing.T) {
	m := testModel(t)
	m.key("down")
	m.key("v")
	m.key("down")
	saveCatalog(t, m.app, "Quiet telemetry")
	scroll := m.scroll
	m.Update(connected{})
	if r := m.rows[m.index]; r.Key != "3" || r.Exercise.Title != "Quiet telemetry" || !m.detail || !m.solution || m.scroll != scroll {
		t.Fatal("lost the open question", r.Key, r.Exercise.Title, m.detail, m.solution)
	}
	m.key("n")
	m.input.SetValue("keep me")
	saveCatalog(t, m.app, "Loud telemetry")
	m.Update(connected{})
	if !m.stale || m.rows[m.index].Exercise.Title != "Quiet telemetry" {
		t.Fatal("list changed while writing a note")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.stale || m.rows[m.index].Exercise.Title != "Loud telemetry" || !strings.Contains(m.notice, "Note saved for noisy-telemetry") {
		t.Fatal(m.notice, m.rows[m.index].Exercise.Title)
	}
}

func TestOtherWindow(t *testing.T) {
	m := testModel(t)
	m.running = map[string]string{}
	key := m.rows[2].Key
	if err := m.app.Profile.Bookmark(t.Context(), key, true); err != nil {
		t.Fatal(err)
	}
	m.Update(synced{})
	if m.Marks[key].Saved {
		t.Fatal("reloaded without a change")
	}
	m.Update(synced{changed: true, running: map[string]string{key: "one"}})
	if !m.Marks[key].Saved || m.active().Key != key || m.watched != "one" || m.notice != "" {
		t.Fatal("missed a lab opened in another window", m.running, m.notice)
	}
	slug := m.active().Slug
	m.confirm = "stop"
	m.Update(synced{changed: true, running: map[string]string{}})
	if m.active().Key != "" || m.confirm != "" || m.notice != "Task closed • "+slug {
		t.Fatal("missed a lab closed in another window", m.notice)
	}
	m.notice = ""
	m.Update(taskStatus{id: "one", running: map[string]string{}})
	if m.notice != "" {
		t.Fatal("reported the same close twice", m.notice)
	}
	q := m.rows[2].Question
	m.busy = "stop"
	m.finish(result{action: "stop", q: q, err: core.ErrNotRunning, running: map[string]string{}})
	if m.notice != "Task closed • "+q.Slug || m.busy != "" {
		t.Fatal(m.notice)
	}
	m.busy = "check"
	m.Update(synced{changed: true, running: map[string]string{key: "two"}})
	if m.running[key] != "" {
		t.Fatal("replaced the running lab during a submit")
	}
}

func TestUpdateOffer(t *testing.T) {
	m := testModel(t)
	if m.look() != nil {
		t.Fatal("looked for updates while offline")
	}
	if m.key("u"); m.notice != "" || strings.Contains(ansi.Strip(m.View().Content), "Update") {
		t.Fatal("offered an update without one", m.notice)
	}
	m.Update(update.Offer{Version: "1.2.0", Link: "https://example.com/a.zip"})
	m.Update(update.Offer{})
	for _, width := range []int{48, 72, 120} {
		m.width = width
		top, _, _ := strings.Cut(ansi.Strip(m.View().Content), "\n")
		if !strings.Contains(top, "u ↑ Update 1.2.0  o ") || ansi.StringWidth(top) > width {
			t.Fatalf("%d: %q", width, top)
		}
	}
	if cmd := m.key("u"); cmd == nil || !strings.Contains(m.notice, "link copied") {
		t.Fatal(m.notice)
	}
	m.offer.Command = "sudo apt install ./a.deb"
	if cmd := m.key("u"); cmd == nil || !strings.Contains(m.notice, "command copied") || m.offer.Text() != m.offer.Command {
		t.Fatal(m.notice)
	}
}

func TestOneKeyUpdate(t *testing.T) {
	m := testModel(t)
	m.Update(update.Offer{Version: "1.2.0", Link: "https://127.0.0.1:1/localops_1.2.0_amd64.deb", Auto: true})
	cmd := m.key("u")
	if cmd == nil || m.busy != "update" || !strings.Contains(ansi.Strip(m.View().Content), "Downloading 1.2.0 • 0%") {
		t.Fatal("the update did not start", m.busy)
	}
	m.percent.Store(100)
	if !strings.Contains(ansi.Strip(m.View().Content), "Installing 1.2.0") {
		t.Fatal("no install notice")
	}
	m.Update(cmd())
	if m.busy != "" || m.restart || m.offer.Auto || !strings.Contains(m.notice, "Not updated • the download could not start") {
		t.Fatal("a failed update was not reported", m.notice)
	}
	if m.key("u"); !strings.Contains(m.notice, "link copied") {
		t.Fatal("no manual way after a failure", m.notice)
	}
	if _, cmd = m.Update(fetched{"/nowhere/x.deb", []string{"apt-get"}}); cmd == nil {
		t.Fatal("the install command did not run")
	}
	if _, cmd = m.Update(installed{}); cmd == nil || !m.restart {
		t.Fatal("no restart after the update")
	}
}

func TestReviewAfterPass(t *testing.T) {
	m := testModel(t)
	ctx := t.Context()
	q := m.questions["backup"]
	q.Exercise.Review = "The script lost its execute permission."
	m.questions["backup"] = q
	start := time.Now()
	if err := m.app.Profile.BeginLab(ctx, "one", "backup", "detached", start); err != nil {
		t.Fatal(err)
	}
	if _, err := m.app.Profile.Submit(ctx, "one", start.Add(time.Second), false, ""); err != nil {
		t.Fatal(err)
	}
	m.key("end")
	m.Update(result{action: "check", q: q, running: map[string]string{"backup": "one"}})
	if m.solution || !strings.HasPrefix(m.notice, "FAIL") {
		t.Fatal("a failed check opened the review", m.notice)
	}
	if _, err := m.app.Profile.Submit(ctx, "one", start.Add(65*time.Second), true, "ls -l bin\nchmod 700 bin/backup"); err != nil {
		t.Fatal(err)
	}
	m.Update(result{action: "check", q: q, passed: true, running: map[string]string{}})
	text := ansi.Strip(m.View().Content)
	for _, want := range []string{"EXPLANATION", "lost its execute permission", "Solved in 1m5s after 1 failed check", "WHAT YOU RAN", "ls -l bin", "REFERENCE FIX", "PASS backup", "v review"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in\n%s", want, text)
		}
	}
	if cmd := m.key("enter"); cmd != nil || m.busy != "" || m.solution {
		t.Fatal("enter in the review started the lab again")
	}
	if m.key("esc"); m.detail {
		t.Fatal("review did not close")
	}
}
