package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"localops/internal/lab"
	"localops/internal/personal"
)

func testModel(t *testing.T) *model {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	s, err := personal.Open(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	labs, err := lab.Load("../../labs")
	if err != nil {
		t.Fatal(err)
	}
	m, err := load(t.Context(), "../..", s, labs, "")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestOfflineNavigation(t *testing.T) {
	m := testModel(t)
	m.Update(m.Init()())
	if len(m.rows) < 37 || !strings.Contains(m.notice, "offline") {
		t.Fatal(m.notice, len(m.rows))
	}
	m.key("/")
	for _, ch := range "Noisy Telemetry" {
		m.Update(tea.KeyPressMsg{Code: ch, Text: string(ch)})
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(m.rows) != 1 || m.rows[0].key != "3" {
		t.Fatal(m.query, len(m.rows))
	}
	m.key("b")
	m.key("2")
	if len(m.rows) != 1 || m.rows[0].key != "3" {
		t.Fatal("bookmark")
	}
	m.key("n")
	m.input.SetValue("Find writer")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.key("4")
	if len(m.rows) != 1 || m.rows[0].note.Body != "Find writer" {
		t.Fatal("note missing")
	}
	m.key("e")
	m.input.SetValue("Recheck after stopping")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(m.rows) != 1 || m.rows[0].note.Body != "Recheck after stopping" {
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
	if len(m.rows) != 1 || m.rows[0].slug != "noisy-telemetry" {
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
	m.Update(m.action("start", m.rows[0].question, false)())
	if m.busy != "" || m.notice == "" {
		t.Fatal("docker missing")
	}
}

func TestHistoryAndResizing(t *testing.T) {
	m := testModel(t)
	ctx := t.Context()
	start := time.UnixMilli(1700000000000)
	if err := m.store.BeginLab(ctx, "test", "backup", "detached", start); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.Submit(ctx, "test", start.Add(time.Minute), false); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.Submit(ctx, "test", start.Add(75*time.Second), true); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.SaveNote(ctx, "backup", 0, strings.Repeat("test ☕ abc ", 80)); err != nil {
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
	if m.pending.key != "backup" || m.confirm != "stop" {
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
	if m.active().key != "backup" {
		t.Fatal("late initial result cleared task")
	}
	m.Update(taskStatus{id: "old", running: map[string]string{}})
	if m.active().key != "backup" {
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
	if len(m.rows) == 0 || m.rows[0].key != "release" {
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
	if m.active().key != "" || m.watched != "" || strings.Contains(ansi.Strip(m.View().Content), "Task started") {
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
		if err := m.store.Bookmark(ctx, key, true); err != nil {
			t.Fatal(err)
		}
		if _, err := m.store.SaveNote(ctx, key, 0, "review"); err != nil {
			t.Fatal(err)
		}
		if err := m.store.BeginLab(ctx, key, key, "detached", time.Now()); err != nil {
			t.Fatal(err)
		}
		if _, err := m.store.Submit(ctx, key, time.Now(), true); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.refresh(); err != nil {
		t.Fatal(err)
	}
	if m.categories[0].total != len(m.order) || m.categories[0].passed != 2 {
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
		if g.name == "Linux Processes" {
			break
		}
		m.key("down")
	}
	if m.categories[m.picker].passed != 1 {
		t.Fatal(m.categories)
	}
	m.key("enter")
	if m.category != "Linux Processes" || len(m.rows) < 5 {
		t.Fatal(m.category, len(m.rows))
	}
	m.query = "easy"
	m.filter()
	if len(m.rows) != 1 || m.rows[0].key != "3" {
		t.Fatal("search ignored category")
	}
	for _, tab := range []string{"2", "3", "4"} {
		m.key(tab)
		if len(m.rows) != 1 || m.rows[0].key != "3" {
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
	m.key("1")
	for _, r := range m.rows {
		if r.exercise.Catalog && lab.Categories(r.exercise.Topic)[0] == "Other" {
			t.Fatal("missing category", r.slug)
		}
	}
}
