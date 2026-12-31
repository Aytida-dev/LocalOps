package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"localops/internal/core"
	"localops/internal/personal"
	"localops/internal/update"
)

var tabs = []string{"Labs", "Bookmarks", "History", "Notes"}

const (
	browse  = int(core.Browse)
	history = int(core.History)
	notes   = int(core.Notes)
)

type model struct {
	core.Activity
	categories                         []core.Category
	category                           string
	picker                             int
	ctx                                context.Context
	app                                *core.App
	questions                          map[string]core.Question
	order                              []string
	rows                               []core.Row
	running                            map[string]string
	pending                            core.Question
	setup                              []string
	watched                            string
	width, height, tab, index, scroll  int
	query, mode, confirm, notice, busy string
	input                              textinput.Model
	detail, hint, solution             bool
	past                               personal.Review
	linking, manual, stale             bool
	offer                              update.Offer
	looked                             time.Time
	percent                            atomic.Int32
	restart                            bool
}

func Run(ctx context.Context, app *core.App) (bool, error) {
	m, err := load(ctx, app)
	if err != nil {
		return false, err
	}
	_, err = tea.NewProgram(m, tea.WithContext(ctx)).Run()
	if m.offer.Version != "" && !m.restart {
		fmt.Printf("LocalOps %s is out. To update:\n%s\n", m.offer.Version, m.offer.Text())
	}
	if errors.Is(err, tea.ErrProgramKilled) && ctx.Err() != nil {
		return false, nil
	}
	return m.restart, err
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
	same := func(r core.Row) bool { return r.Key == key }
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

func (m *model) review() {
	m.detail, m.hint, m.solution, m.scroll = true, false, true, 0
	r := m.rows[m.index]
	var err error
	if m.past, err = m.app.Profile.Review(m.ctx, r.Key, r.Attempt.Session); err != nil {
		m.notice = err.Error()
	}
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
	if m.Activity, err = m.app.Activity(m.ctx); err != nil {
		return err
	}
	m.categories = core.Progress(m.library(), m.Marks)
	m.filter()
	return nil
}

func (m *model) filter() {
	m.rows = core.Rows(core.Tab(m.tab), m.library(), m.Activity, m.query, m.category)
	m.index = max(0, min(m.index, len(m.rows)-1))
	if len(m.rows) == 0 {
		m.detail = false
	}
	m.scroll = 0
	m.solution = false
	m.hint = false
}
