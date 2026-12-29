package tui

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"localops/internal/catalog"
	"localops/internal/docker"
)

type shellExit struct {
	q  question
	id string
}

type taskStatus struct {
	id      string
	running map[string]string
	err     error
}

func (m *model) active() question {
	if len(m.running) == 0 {
		return question{}
	}
	if len(m.rows) > 0 {
		q := m.rows[m.index].question
		if m.running[q.key] != "" {
			return q
		}
	}
	for _, key := range m.order {
		if m.running[key] != "" {
			return m.questions[key]
		}
	}
	for key := range m.running {
		return question{key: key, slug: key}
	}
	return question{}
}

func (m *model) watch() tea.Cmd {
	id := m.running[m.active().key]
	if id == m.watched {
		return nil
	}
	m.watched = id
	if id == "" {
		return nil
	}
	ctx, profile := m.ctx, m.store
	return tea.Tick(1500*time.Millisecond, func(time.Time) tea.Msg {
		running, err := docker.Sessions(ctx, profile)
		return taskStatus{id, running, err}
	})
}

type result struct {
	hint    string
	action  string
	q       question
	running map[string]string
	err     error
}

func (m *model) Init() tea.Cmd {
	return m.action("initial", question{}, false)
}

func (m *model) action(action string, q question, wake bool) tea.Cmd {
	ctx, profile := m.ctx, m.store
	expected := m.running[q.key]
	return func() tea.Msg {
		r := result{action: action, q: q}
		if r.err = docker.CheckEngine(ctx); r.err != nil {
			return r
		}
		r.running, r.err = docker.Sessions(ctx, profile)
		if r.err != nil || action == "refresh" || action == "initial" {
			return r
		}
		id := r.running[q.key]
		if action == "start" && id == "" && len(r.running) > 0 {
			r.err = errors.New("Finish or close the active task first.")
			return r
		}
		if action == "check" && expected != id {
			r.err = errors.New("Session changed. Check the active task again.")
			return r
		}
		if id == "" && action != "start" {
			r.err = errors.New("Lab is offline. Press s to start.")
			return r
		}
		if action == "stop" {
			if expected != id {
				r.err = errors.New("Session changed. Confirm removal again.")
				return r
			}
			if r.err = docker.StopDetached(profile, id); r.err == nil {
				delete(r.running, q.key)
			}
			return r
		}
		if q.exercise.Catalog && (action == "check" || id == "") {
			if wake {
				if r.err = catalog.Start(ctx, false); r.err != nil {
					return r
				}
			}
			doc, err := catalog.Lookup(ctx, q.key)
			if err != nil {
				r.err = err
				return r
			}
			r.q.exercise = doc.Exercise()
		}
		switch action {
		case "start":
			if id == "" {
				id, r.err = docker.StartDetached(ctx, profile, q.key, r.q.exercise)
				if r.err == nil {
					r.running[q.key] = id
				}
			}
		case "check":
			r.err = docker.Grade(ctx, profile, id, r.q.exercise, false)
			if r.err == nil {
				if cleanup := docker.StopDetached(profile, id); cleanup == nil {
					delete(r.running, q.key)
				} else {
					r.hint = "PASS saved. Close failed: " + cleanup.Error()
				}
			}
		}
		return r
	}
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
	if errors.Is(r.err, catalog.ErrStopped) {
		m.pending = r.q
		m.confirm = "mongo-" + r.action
		return
	}
	if r.err != nil && !errors.Is(r.err, docker.ErrUnsolved) {
		if r.action == "refresh" {
			m.notice = "Docker unavailable • Browsing offline"
		} else {
			m.notice = r.err.Error()
		}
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
		m.notice = "Removed lab " + r.q.slug
		return
	}
	m.questions[r.q.key] = r.q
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
	if m.tab == history {
		for i, row := range m.rows {
			if row.key == r.q.key {
				m.index = i
				break
			}
		}
	}
	status := "PASS"
	if errors.Is(r.err, docker.ErrUnsolved) {
		status = "FAIL"
	}
	m.notice = fmt.Sprintf("%s  %s  •  saved to History", status, r.q.slug)
	for _, a := range m.attempts {
		if a.Lab == r.q.key {
			m.notice += "  •  " + a.Elapsed.String()
			break
		}
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
		m.input.SetWidth(max(8, m.width-16))
		m.scroll = 0
		return m, nil
	case result:
		m.finish(v)
		if v.action == "start" && v.err == nil {
			id := v.running[v.q.key]
			// The shell function returns a reserved status only for an explicit pause.
			const pauseStatus = 42
			script := fmt.Sprintf(`task
printf '\nexit discards this lab. Type pause to return and submit with c.\n'
echo 'pause() { exit %d; }' > /tmp/.tools/tui-env
ENV=/tmp/.tools/tui-env exec sh -i`, pauseStatus)
			cmd := exec.CommandContext(m.ctx, "docker", "exec", "-it", id, "sh", "-c", script)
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
		if v.id == "" || m.running[v.q.key] != v.id {
			return m, nil
		}
		m.busy = "stop"
		return m, m.action("stop", v.q, false)
	case taskStatus:
		if v.id != m.watched {
			return m, nil
		}
		m.watched = ""
		if v.err == nil && m.busy == "" {
			prev := m.active()
			m.running = v.running
			if m.running[prev.key] != v.id {
				if m.confirm == "stop" || m.confirm == "mongo-check" {
					m.confirm = ""
				}
				m.notice = "Task closed • " + prev.slug
			}
		}
		return m, m.watch()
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
					id = r.note.ID
				}
				saved, err := m.store.SaveNote(m.ctx, r.key, id, m.input.Value())
				if err != nil {
					m.notice = err.Error()
					return m, nil
				}
				m.notice = "Note saved for " + r.slug
				if err := m.refresh(); err != nil {
					m.notice = err.Error()
				} else if m.tab == notes {
					for i, row := range m.rows {
						if row.note.ID == saved {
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
			if err := m.store.RemoveNote(m.ctx, r.note.ID); err != nil {
				m.notice = err.Error()
			} else if err = m.refresh(); err != nil {
				m.notice = err.Error()
			} else {
				m.notice = "Note removed"
			}
			return nil
		}
		m.busy = strings.TrimPrefix(action, "mongo-")
		return m.action(m.busy, m.pending, action != m.busy)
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
			m.category = m.categories[m.picker].name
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
			if g.name == m.category {
				m.picker = i
				break
			}
		}
		return nil

	case "c", "d":
		active := m.active()
		if active.key == "" {
			m.notice = "No active task. Press s to start."
			return nil
		}
		if k == "d" {
			m.pending = active
			m.confirm = "stop"
			return nil
		}
		if _, ok := m.questions[active.key]; !ok {
			m.notice = "Lab unavailable"
			return nil
		}
		m.busy = "check"
		return m.action("check", active, false)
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
	case "r":
		if err := m.refresh(); err != nil {
			m.notice = err.Error()
			return nil
		}
		m.busy = "refresh"
		return m.action("refresh", question{}, false)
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
		if m.detail && k == "enter" {
			return m.key("s")
		}
		m.detail = true
	case "v", "h":
		m.detail = true
		m.scroll = 0
		m.solution, m.hint = k == "v" && !m.solution, k == "h" && !m.hint
	case "b":
		add := !strings.Contains(m.marks[r.key], "*")
		if err := m.store.Bookmark(m.ctx, r.key, add); err != nil {
			m.notice = err.Error()
			return nil
		}
		if add {
			m.notice = "Bookmarked " + r.slug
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
		m.input.Placeholder = "Write a note for " + r.slug
		m.input.Reset()
		if k == "e" {
			m.mode = "edit"
			m.input.SetValue(r.note.Body)
			m.input.CursorEnd()
		}
		return m.input.Focus()
	case "x":
		if m.tab == notes {
			m.confirm = "delete"
		}
	case "s":
		if len(m.running) != 0 && m.running[r.key] == "" {
			m.notice = "Finish or close the active task first."
			return nil
		}
		if _, ok := m.questions[r.key]; !ok {
			m.notice = "Lab unavailable"
			return nil
		}
		m.busy = "start"
		return m.action(m.busy, r.question, false)
	}
	return nil
}
