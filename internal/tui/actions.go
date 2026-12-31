package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"localops/internal/core"
	"localops/internal/update"
)

type shellExit struct {
	q  core.Question
	id string
}

type setupExit struct{ err error }

type taskStatus struct {
	id      string
	running map[string]string
	err     error
}

func (m *model) active() core.Question {
	if len(m.running) == 0 {
		return core.Question{}
	}
	if len(m.rows) > 0 {
		q := m.rows[m.index].Question
		if m.running[q.Key] != "" {
			return q
		}
	}
	for _, key := range m.order {
		if m.running[key] != "" {
			return m.questions[key]
		}
	}
	for key := range m.running {
		return core.Question{Key: key, Slug: key}
	}
	return core.Question{}
}

func (m *model) watch() tea.Cmd {
	id := m.running[m.active().Key]
	if id == m.watched {
		return nil
	}
	m.watched = id
	if id == "" {
		return nil
	}
	ctx, app := m.ctx, m.app
	return tea.Tick(1500*time.Millisecond, func(time.Time) tea.Msg {
		running, err := app.Running(ctx)
		return taskStatus{id, running, err}
	})
}

type result struct {
	hint    string
	action  string
	q       core.Question
	running map[string]string
	passed  bool
	err     error
}

type connected struct {
	err   error
	asked bool
}

type fetched struct {
	file    string
	command []string
}

type installed struct {
	file string
	err  error
}

type synced struct {
	changed bool
	due     bool
	running map[string]string
	err     error
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.action("initial", core.Question{}), m.connect(false), m.sync())
}

func (m *model) sync() tea.Cmd {
	ctx, app := m.ctx, m.app
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		var s synced
		if s.changed, s.err = app.Sync(ctx); s.changed {
			s.running, _ = app.Running(ctx)
		}
		s.due = app.Due()
		return s
	})
}

func (m *model) observe(running map[string]string) {
	prev := m.active()
	id := m.running[prev.Key]
	m.running = running
	if id == "" || running[prev.Key] == id {
		return
	}
	if m.confirm == "stop" {
		m.confirm = ""
	}
	m.notice = "Task closed • " + prev.Slug
}

func (m *model) connect(asked bool) tea.Cmd {
	m.linking, m.manual = true, false
	ctx, app := m.ctx, m.app
	return func() tea.Msg { return connected{app.Connect(ctx), asked} }
}

func (m *model) look() tea.Cmd {
	if !m.app.Online() || !m.looked.IsZero() && time.Since(m.looked) < update.Wait {
		return nil
	}
	m.looked = time.Now()
	ctx := m.ctx
	return func() tea.Msg {
		offer, _ := update.Check(ctx, true)
		return offer
	}
}

func (m *model) upgrade() tea.Cmd {
	ctx, offer := m.ctx, m.offer
	return func() tea.Msg {
		file, err := offer.Download(ctx, func(n int) { m.percent.Store(int32(n)) })
		if err != nil {
			return installed{err: err}
		}
		command, err := offer.Apply(file)
		if err != nil || command == nil {
			return installed{file, err}
		}
		return fetched{file, command}
	}
}

func (m *model) toggle() tea.Cmd {
	if !m.linking && !m.app.Online() {
		return m.connect(true)
	}
	m.app.Disconnect()
	m.linking, m.manual = false, true
	m.notice = "Offline • no saved questions yet, only local and random labs"
	if at := m.app.Saved(); !at.IsZero() {
		m.notice = "Offline • using questions saved " + at.Format("02 Jan 15:04")
	}
	return nil
}

func (m *model) settle(v connected) {
	if errors.Is(v.err, context.Canceled) {
		return
	}
	m.linking, m.stale = false, true
	switch {
	case v.err != nil && m.app.Online():
		m.notice = v.err.Error()
	case v.err != nil && m.notice == "":
		m.notice = "Offline • " + v.err.Error()
	case v.err == nil && v.asked && m.app.Online():
		m.notice = "Online • questions are up to date"
	}
}

func (m *model) action(action string, q core.Question) tea.Cmd {
	ctx, app := m.ctx, m.app
	task := core.Task{Question: q, ID: m.running[q.Key]}
	return func() tea.Msg {
		r := result{action: action, q: q}
		switch action {
		case "start":
			started, err := app.Start(ctx, q)
			if r.err = err; err == nil {
				r.q = started.Question
			}
		case "check":
			graded, err := app.Submit(ctx, task)
			if r.err = err; err != nil {
				break
			}
			r.q, r.passed = graded.Question, graded.Passed
			if graded.Leftover != nil {
				r.hint = "PASS saved. Close failed: " + graded.Leftover.Error()
			}
		case "stop":
			r.err = app.Discard(ctx, task)
		default:
			r.err = app.Ready(ctx)
		}
		running, err := app.Running(ctx)
		if err == nil {
			r.running = running
		} else if r.err == nil && action != "check" && action != "stop" {
			r.err = err
		}
		return r
	}
}

func explain(action string, err error) string {
	var other core.ActiveError
	var problem core.DockerProblem
	switch {
	case errors.As(err, &problem) && problem.Link != "":
		return problem.Text + " • " + strings.Trim(strings.TrimPrefix(problem.Link, "https://"), "/")
	case errors.As(err, &other):
		return "Finish or close the active task first."
	case errors.Is(err, core.ErrNotRunning):
		return "Lab is not running. Press s to start."
	case errors.Is(err, core.ErrSessionChanged) && action == "stop":
		return "Session changed. Confirm removal again."
	case errors.Is(err, core.ErrSessionChanged):
		return "Session changed. Check the active task again."
	}
	return err.Error()
}

func (m *model) finish(r result) {
	if r.action == "initial" {
		if m.busy != "" || m.running != nil {
			return
		}
		r.action = "refresh"
	}
	m.busy = ""
	if r.running != nil {
		m.running = r.running
	}
	var setup core.SetupError
	if errors.As(r.err, &setup) {
		m.pending, m.setup, m.confirm = r.q, setup.Command, "setup"
		return
	}
	if r.action == "stop" && errors.Is(r.err, core.ErrNotRunning) {
		m.notice = "Task closed • " + r.q.Slug
		return
	}
	if r.err != nil {
		m.notice = explain(r.action, r.err)
		return
	}
	if r.action == "refresh" {
		return
	}
	if r.action == "pause" {
		m.notice = "Paused • s resume • c submit • d close"
		return
	}
	if r.action == "stop" {
		m.notice = "Removed lab " + r.q.Slug
		return
	}
	m.questions[r.q.Key] = r.q
	if err := m.refresh(); err != nil {
		m.notice = err.Error()
		return
	}
	if r.action == "start" {
		return
	}
	if r.hint != "" {
		m.notice = r.hint
		return
	}
	if i := slices.IndexFunc(m.rows, func(row core.Row) bool { return row.Key == r.q.Key }); i >= 0 && (r.passed || m.tab == history) {
		m.index = i
		if r.passed {
			m.review()
		}
	}
	status := "PASS"
	if !r.passed {
		status = "FAIL"
	}
	m.notice = fmt.Sprintf("%s  %s  •  saved to History", status, r.q.Slug)
	for _, a := range m.Attempts {
		if a.Lab == r.q.Key {
			m.notice += "  •  " + a.Elapsed.String()
			break
		}
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	typing := m.mode != "" && m.mode != "search"
	if m.stale && m.busy == "" && m.confirm == "" && m.picker < 0 && !typing {
		if err := m.reload(); err != nil {
			m.notice = err.Error()
		}
	}
	return next, cmd
}

func (m *model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case connected:
		m.settle(v)
		return m, nil
	case fetched:
		return m, tea.ExecProcess(exec.Command("sudo", v.command...), func(err error) tea.Msg {
			if err != nil {
				err = errors.New("sudo " + v.command[0] + " failed")
			}
			return installed{v.file, err}
		})
	case installed:
		m.busy = ""
		if v.file != "" {
			os.RemoveAll(filepath.Dir(v.file))
		}
		if v.err != nil {
			m.offer.Auto = false
			m.notice = "Not updated • " + v.err.Error() + ". Press u for the manual way."
			return m, nil
		}
		m.restart = true
		return m, tea.Quit
	case update.Offer:
		if v.Version != "" {
			m.offer = v
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
		m.input.SetWidth(max(8, m.width-16))
		m.scroll = 0
		return m, nil
	case result:
		m.finish(v)
		if v.action == "start" && v.err == nil {
			id := v.running[v.q.Key]
			// The shell function returns a reserved status only for an explicit pause.
			const pauseStatus = 42
			shell := core.Task{ID: id}.Shell(`task
printf '\nexit discards this lab. Type pause to return and submit with c.\n'`, fmt.Sprintf("pause() { exit %d; }", pauseStatus))
			cmd := exec.CommandContext(m.ctx, shell[0], shell[1:]...)
			return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
				var status *exec.ExitError
				if err != nil && !errors.As(err, &status) {
					return result{action: "shell", err: err}
				}
				if status != nil && status.ExitCode() == pauseStatus {
					return result{action: "pause"}
				}
				return shellExit{q: v.q, id: id}
			})
		}
		return m, m.watch()
	case shellExit:
		if v.id == "" || m.running[v.q.Key] != v.id {
			return m, nil
		}
		m.busy = "stop"
		return m, m.action("stop", v.q)
	case setupExit:
		m.busy = ""
		if v.err != nil {
			m.notice = "Setup failed. Check your connection and press s to retry."
			return m, nil
		}
		m.busy = "start"
		return m, m.action("start", m.pending)
	case taskStatus:
		if v.id != m.watched {
			return m, nil
		}
		m.watched = ""
		if v.err == nil && m.busy == "" {
			m.observe(v.running)
		}
		return m, m.watch()
	case synced:
		if v.changed {
			m.stale = true
			if v.err != nil {
				m.notice = v.err.Error()
			}
			if v.running != nil && m.busy == "" {
				m.observe(v.running)
			}
		}
		if v.due && !m.linking {
			return m, tea.Batch(m.watch(), m.sync(), m.connect(false))
		}
		return m, tea.Batch(m.watch(), m.sync(), m.look())
	case tea.KeyPressMsg:
		if v.String() == "ctrl+c" || ((m.width < 48 || m.height < 14) && v.String() == "q") {
			return m, tea.Quit
		}
		if m.busy != "" || m.width < 48 || m.height < 14 {
			return m, nil
		}
		if m.mode == "" {
			return m, m.key(v.String())
		}
		switch v.String() {
		case "esc", "enter":
			if v.String() == "enter" && m.mode != "search" {
				r := m.rows[m.index]
				var id int64
				if m.mode == "edit" {
					id = r.Note.ID
				}
				saved, err := m.app.Profile.SaveNote(m.ctx, r.Key, id, m.input.Value())
				if err != nil {
					m.notice = err.Error()
					return m, nil
				}
				m.notice = "Note saved for " + r.Slug
				if err := m.refresh(); err != nil {
					m.notice = err.Error()
				} else if m.tab == notes {
					for i, row := range m.rows {
						if row.Note.ID == saved {
							m.index = i
							break
						}
					}
				}
			} else if m.mode == "search" && v.String() == "esc" {
				m.query = ""
				m.filter()
			}
			m.input.Blur()
			m.mode = ""
			return m, nil
		}
	}
	if m.mode != "" {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		if m.mode == "search" && m.input.Value() != m.query {
			m.query = m.input.Value()
			m.index = 0
			m.filter()
		}
		return m, cmd
	}
	return m, nil
}

func (m *model) random() {
	if len(m.running) != 0 {
		m.notice = "Finish or close the active task first."
		return
	}
	q, err := m.app.Generate(m.category)
	if errors.Is(err, core.ErrNoTemplate) {
		m.notice = "No random labs for " + m.category + ". Press f to change category."
		return
	}
	if err != nil {
		m.notice = "Could not create a lab: " + err.Error()
		return
	}
	m.questions[q.Key] = q
	m.order = append(m.order, q.Key)
	m.tab, m.query = browse, ""
	if err := m.refresh(); err != nil {
		m.notice = err.Error()
		return
	}
	for i, r := range m.rows {
		if r.Key == q.Key {
			m.index = i
			break
		}
	}
	m.detail = true
	m.notice = "New lab " + q.Slug + " • s start"
}

func (m *model) key(k string) tea.Cmd {
	m.notice = ""
	if m.confirm != "" {
		action := m.confirm
		m.confirm = ""
		if k != "y" {
			return nil
		}
		if action == "delete" {
			r := m.rows[m.index]
			if err := m.app.Profile.RemoveNote(m.ctx, r.Note.ID); err != nil {
				m.notice = err.Error()
			} else if err = m.refresh(); err != nil {
				m.notice = err.Error()
			} else {
				m.notice = "Note removed"
			}
			return nil
		}
		m.busy = action
		if action == "setup" {
			cmd := exec.CommandContext(m.ctx, m.setup[0], m.setup[1:]...)
			return tea.ExecProcess(cmd, func(err error) tea.Msg { return setupExit{err} })
		}
		return m.action(action, m.pending)
	}
	if m.picker >= 0 {
		switch k {
		case "esc", "f", "left":
			m.picker = -1
		case "up", "k":
			m.picker = max(0, m.picker-1)
		case "down", "j":
			m.picker = min(len(m.categories)-1, m.picker+1)
		case "home":
			m.picker = 0
		case "end":
			m.picker = len(m.categories) - 1
		case "enter", "right":
			m.category = m.categories[m.picker].Name
			m.picker, m.index, m.detail = -1, 0, false
			m.filter()
		case "q":
			return tea.Quit
		}
		return nil
	}
	switch k {
	case "f":
		for i, g := range m.categories {
			if g.Name == m.category {
				m.picker = i
				break
			}
		}
		return nil

	case "c", "d":
		active := m.active()
		if active.Key == "" {
			m.notice = "No active task. Press s to start."
			return nil
		}
		if k == "d" {
			m.pending = active
			m.confirm = "stop"
			return nil
		}
		if _, ok := m.questions[active.Key]; !ok {
			m.notice = "Lab unavailable"
			return nil
		}
		m.busy = "check"
		return m.action("check", active)
	case "q":
		return tea.Quit
	case "esc", "left":
		if m.detail {
			m.detail, m.solution, m.hint = false, false, false
			m.scroll = 0
		} else {
			if m.query == "" {
				m.category = ""
			}
			m.query = ""
			m.index = 0
			m.filter()
		}
		return nil
	case "tab", "shift+tab", "1", "2", "3", "4":
		switch k {
		case "tab":
			m.tab = (m.tab + 1) % len(tabs)
		case "shift+tab":
			m.tab = (m.tab + len(tabs) - 1) % len(tabs)
		default:
			m.tab = int(k[0] - '1')
		}
		m.index, m.query, m.detail = 0, "", false
		m.filter()
		return nil
	case "/":
		m.mode = "search"
		m.detail = false
		m.input.Prompt = "Search  "
		m.input.Placeholder = "ID, title, topic or difficulty"
		m.input.SetValue(m.query)
		m.input.CursorEnd()
		return m.input.Focus()
	case "o":
		return m.toggle()
	case "u":
		if m.offer.Version == "" {
			return nil
		}
		if m.offer.Auto {
			m.busy = "update"
			m.percent.Store(0)
			return m.upgrade()
		}
		m.notice = "Download link copied. It also shows when you quit."
		if m.offer.Command != "" {
			m.notice = "Update command copied. It also shows when you quit."
		}
		return tea.SetClipboard(m.offer.Text())
	case "g":
		m.random()
		return nil
	case "r":
		if err := m.refresh(); err != nil {
			m.notice = err.Error()
			return nil
		}
		m.busy = "refresh"
		cmd := m.action("refresh", core.Question{})
		if m.manual {
			return cmd
		}
		return tea.Batch(cmd, m.connect(false))
	}
	if len(m.rows) == 0 {
		return nil
	}
	r := m.rows[m.index]
	switch k {
	case "up", "k", "down", "j", "pgup", "pgdown", "home", "end":
		step := 1
		if k == "pgup" || k == "pgdown" {
			step = max(1, m.height-11)
		}
		if k == "home" || k == "end" {
			step = 1 << 28
		}
		if k == "up" || k == "k" || k == "pgup" || k == "home" {
			step = -step
		}
		if m.detail {
			lines := m.details(r, m.width-4)
			m.scroll = max(0, min(m.scroll+step, len(lines)-(m.height-9)))
		} else {
			m.index = max(0, min(m.index+step, len(m.rows)-1))
		}
	case "enter", "right":
		if m.solution && k == "enter" {
			return m.key("v")
		}
		if m.detail && k == "enter" {
			return m.key("s")
		}
		m.detail = true
	case "v", "h":
		if k == "v" && !m.solution {
			m.review()
			return nil
		}
		m.detail = true
		m.scroll = 0
		m.solution, m.hint = false, k == "h" && !m.hint
	case "b":
		add := !m.Marks[r.Key].Saved
		if err := m.app.Profile.Bookmark(m.ctx, r.Key, add); err != nil {
			m.notice = err.Error()
			return nil
		}
		if add {
			m.notice = "Bookmarked " + r.Slug
		} else {
			m.notice = "Bookmark removed"
		}
		if err := m.refresh(); err != nil {
			m.notice = err.Error()
		}
	case "n", "e":
		if k == "e" && m.tab != notes {
			return nil
		}
		m.mode = "add"
		m.input.Prompt = "Note  "
		m.input.Placeholder = "Write a note for " + r.Slug
		m.input.Reset()
		if k == "e" {
			m.mode = "edit"
			m.input.SetValue(r.Note.Body)
			m.input.CursorEnd()
		}
		return m.input.Focus()
	case "x":
		if m.tab == notes {
			m.confirm = "delete"
		}
	case "s":
		if len(m.running) != 0 && m.running[r.Key] == "" {
			m.notice = "Finish or close the active task first."
			return nil
		}
		if _, ok := m.questions[r.Key]; !ok {
			m.notice = "Lab unavailable"
			return nil
		}
		m.busy = "start"
		return m.action(m.busy, r.Question)
	}
	return nil
}
