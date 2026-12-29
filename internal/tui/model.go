package tui

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"golang.org/x/term"

	"localops/internal/catalog"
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

type question struct {
	key, slug, level, reference string
	exercise                    lab.Exercise
}

type row struct {
	question
	attempt personal.Attempt
	note    personal.Entry
}

type model struct {
	ctx                                context.Context
	store                              *personal.Store
	questions                          map[string]question
	order                              []string
	marks                              map[string]string
	attempts                           []personal.Attempt
	entries                            []personal.Entry
	rows                               []row
	running                            map[string]string
	pending                            question
	watched                            string
	width, height, tab, index, scroll  int
	query, mode, confirm, notice, busy string
	input                              textinput.Model
	detail, hint, solution             bool
}

func Run(ctx context.Context, root string, store *personal.Store, labs map[string]lab.Exercise, args []string) error {
	headless := !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd()))
	if len(args) > 0 && args[0] == "--headless" {
		headless = true
		args = args[1:]
	}
	m, err := load(ctx, root, store, labs, strings.Join(args, " "))
	if err != nil {
		return err
	}
	if headless {
		fmt.Printf("LocalOps  /  %s  /  %d matches\n", store.Name, len(m.rows))
		for _, r := range m.rows {
			id := r.key
			if r.key == r.slug {
				id = ""
			}
			mark := m.marks[r.key]
			if mark == "" {
				mark = "[ ]"
			}
			fmt.Printf("%-5s %-4s %-21s %-8s %s  (%s)\n", mark, id, r.slug, r.level, clean(r.exercise.Title), clean(r.exercise.Topic))
		}
		if len(m.rows) == 1 {
			fmt.Println(clean(m.rows[0].exercise.Task))
		}
		return nil
	}
	_, err = tea.NewProgram(m, tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrProgramKilled) && ctx.Err() != nil {
		return nil
	}
	return err
}

func load(ctx context.Context, root string, store *personal.Store, labs map[string]lab.Exercise, query string) (*model, error) {
	docs, err := catalog.Documents(root, true)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(docs, func(a, b catalog.Document) int { return a.ID - b.ID })
	m := &model{ctx: ctx, store: store, questions: map[string]question{}, query: query, input: textinput.New(), width: 100, height: 28}
	for _, d := range docs {
		key := strconv.Itoa(d.ID)
		m.order = append(m.order, key)
		m.questions[key] = question{key, d.Slug, d.Difficulty, d.Reference, d.Exercise()}
	}
	for _, key := range slices.Sorted(maps.Keys(labs)) {
		m.order = append(m.order, key)
		m.questions[key] = question{key: key, slug: key, level: "Local", exercise: labs[key]}
	}
	m.input.SetVirtualCursor(true)
	m.input.SetWidth(80)
	return m, m.refresh()
}

func (m *model) refresh() error {
	var err error
	if m.marks, err = m.store.Marks(m.ctx); err != nil {
		return err
	}
	if m.attempts, err = m.store.History(m.ctx, ""); err != nil {
		return err
	}
	if m.entries, err = m.store.Entries(m.ctx, "notes", ""); err != nil {
		return err
	}
	m.filter()
	return nil
}

func (m *model) filter() {
	m.rows = nil
	query := lab.NormalizeName(m.query)
	terms := strings.Split(query, "-")
	add := func(key string, a personal.Attempt, n personal.Entry) {
		q, ok := m.questions[key]
		if !ok {
			q = question{key: key, slug: key, level: "Missing", exercise: lab.Exercise{Title: "Lab unavailable"}}
		}
		if query != "" {
			if lab.NumericID.MatchString(query) {
				if key != query {
					return
				}
			} else {
				text := lab.NormalizeName(strings.Join([]string{key, q.slug, q.level, q.reference, q.exercise.Title, q.exercise.Topic, q.exercise.Task, n.Body}, " "))
				for _, t := range terms {
					if !strings.Contains(text, t) {
						return
					}
				}
			}
		}
		m.rows = append(m.rows, row{q, a, n})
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
	default:
		for _, key := range m.order {
			if m.tab == bookmarks && !strings.Contains(m.marks[key], "*") {
				continue
			}
			add(key, personal.Attempt{}, personal.Entry{})
		}
	}
	if m.tab == browse && query != "" {
		for i, r := range m.rows {
			if r.slug == query || r.key == query {
				copy(m.rows[1:i+1], m.rows[:i])
				m.rows[0] = r
				break
			}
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
