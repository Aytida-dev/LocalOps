package tui

import (
	"context"
	"errors"
	"slices"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"localops/internal/core"
	"localops/internal/lab"
	"localops/internal/personal"
)

var tabs = []string{"Labs", "Bookmarks", "History", "Notes"}

const (
	browse = iota
	bookmarks
	history
	notes
)

type row struct {
	core.Question
	attempt personal.Attempt
	note    personal.Entry
}

type model struct {
	categories                         []core.Category
	category                           string
	picker                             int
	ctx                                context.Context
	app                                *core.App
	questions                          map[string]core.Question
	order                              []string
	marks                              map[string]personal.Mark
	attempts                           []personal.Attempt
	entries                            []personal.Entry
	rows                               []row
	running                            map[string]string
	pending                            core.Question
	setup                              []string
	watched                            string
	width, height, tab, index, scroll  int
	query, mode, confirm, notice, busy string
	input                              textinput.Model
	detail, hint, solution             bool
	linking, manual, stale             bool
}

func Run(ctx context.Context, app *core.App) error {
	m, err := load(ctx, app)
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(m, tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrProgramKilled) && ctx.Err() != nil {
		return nil
	}
	return err
}

func load(ctx context.Context, app *core.App) (*model, error) {
	m := &model{picker: -1, ctx: ctx, app: app, input: textinput.New(), width: 100, height: 28}
	m.input.SetVirtualCursor(true)
	m.input.SetWidth(80)
	return m, m.reload()
}

func (m *model) reload() error {
	var key string
	if len(m.rows) > 0 && (m.index > 0 || m.detail) {
		key = m.rows[m.index].Key
	}
	hint, solution, scroll := m.hint, m.solution, m.scroll
	m.stale, m.order, m.questions = false, nil, map[string]core.Question{}
	for _, q := range m.app.Questions() {
		m.order = append(m.order, q.Key)
		m.questions[q.Key] = q
	}
	if err := m.refresh(); err != nil || key == "" {
		return err
	}
	same := func(r row) bool { return r.Key == key }
	if len(m.rows) == 0 || !same(m.rows[m.index]) {
		m.index = slices.IndexFunc(m.rows, same)
	}
	if m.index < 0 {
		m.index, m.detail = 0, false
		return nil
	}
	m.hint, m.solution, m.scroll = hint, solution, scroll
	return nil
}

func (m *model) library() []core.Question {
	list := make([]core.Question, len(m.order))
	for i, key := range m.order {
		list[i] = m.questions[key]
	}
	return list
}

func (m *model) refresh() error {
	var err error
	if m.marks, err = m.app.Profile.Marks(m.ctx); err != nil {
		return err
	}
	if m.attempts, err = m.app.Profile.History(m.ctx, ""); err != nil {
		return err
	}
	if m.entries, err = m.app.Profile.Entries(m.ctx, "notes", ""); err != nil {
		return err
	}
	m.categories = core.Progress(m.library(), m.marks)
	m.filter()
	return nil
}

func (m *model) filter() {
	m.rows = nil
	add := func(key string, a personal.Attempt, n personal.Entry) {
		q, ok := m.questions[key]
		if !ok {
			q = core.Question{Key: key, Slug: key, Level: "Missing", Exercise: lab.Exercise{Title: "Lab unavailable"}}
		}
		if q.Matches(m.query, m.category, n.Body) {
			m.rows = append(m.rows, row{q, a, n})
		}
	}
	switch m.tab {
	case history:
		for _, a := range m.attempts {
			add(a.Lab, a, personal.Entry{})
		}
	case notes:
		for _, n := range m.entries {
			add(n.Lab, personal.Attempt{}, n)
		}
	case bookmarks:
		for _, key := range m.order {
			if m.marks[key].Saved {
				add(key, personal.Attempt{}, personal.Entry{})
			}
		}
	default:
		for _, q := range core.Search(m.library(), m.query, m.category) {
			m.rows = append(m.rows, row{Question: q})
		}
	}
	m.index = max(0, min(m.index, len(m.rows)-1))
	if len(m.rows) == 0 {
		m.detail = false
	}
	m.scroll = 0
	m.solution = false
	m.hint = false
}
