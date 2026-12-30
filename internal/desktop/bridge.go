package desktop

import (
	"context"
	"errors"
	"slices"
	"sync"

	"localops/internal/core"
	"localops/internal/docker"
	"localops/internal/lab"
)

type Bridge struct {
	app      *core.App
	fail     error
	ctx      context.Context
	cancel   context.CancelFunc
	progress func(string)

	mu      sync.Mutex
	install []string
	shells  map[int]*docker.Shell
	opened  int
}

type Row struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Level   string `json:"level"`
	Passed  bool   `json:"passed"`
	Saved   bool   `json:"saved"`
	At      int64  `json:"at"`
	Elapsed int64  `json:"elapsed"`
	Solved  bool   `json:"solved"`
	Text    string `json:"text"`
}

type Note struct {
	ID   int64  `json:"id"`
	Body string `json:"body"`
	At   int64  `json:"at"`
}

type Attempt struct {
	At      int64 `json:"at"`
	Elapsed int64 `json:"elapsed"`
	Solved  bool  `json:"solved"`
}

type Lab struct {
	Key       string    `json:"key"`
	Title     string    `json:"title"`
	Topic     string    `json:"topic"`
	Level     string    `json:"level"`
	Task      string    `json:"task"`
	Hint      string    `json:"hint"`
	Solutions []string  `json:"solutions"`
	Missing   bool      `json:"missing"`
	Saved     bool      `json:"saved"`
	Passed    bool      `json:"passed"`
	Notes     []Note    `json:"notes"`
	Attempts  []Attempt `json:"attempts"`
}

type Category struct {
	Name   string `json:"name"`
	Total  int    `json:"total"`
	Passed int    `json:"passed"`
}

type View struct {
	Profile    string     `json:"profile"`
	Online     bool       `json:"online"`
	Copied     int64      `json:"copied"`
	Categories []Category `json:"categories"`
	Rows       []Row      `json:"rows"`
	Lab        *Lab       `json:"lab"`
}

type Active struct {
	Key   string `json:"key"`
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Started struct {
	ID    string `json:"id"`
	Image string `json:"image"`
}

type Result struct {
	Passed   bool   `json:"passed"`
	Elapsed  int64  `json:"elapsed"`
	Leftover string `json:"leftover"`
}

func open(ctx context.Context, root, profile string) *Bridge {
	b := &Bridge{shells: map[int]*docker.Shell{}, progress: func(string) {}}
	b.ctx, b.cancel = context.WithCancel(ctx)
	app, err := core.New(root)
	if err == nil {
		err = app.OpenProfile(b.ctx, profile)
	}
	b.app, b.fail = app, err
	return b
}

func (b *Bridge) close() {
	b.mu.Lock()
	ids := make([]int, 0, len(b.shells))
	for id := range b.shells {
		ids = append(ids, id)
	}
	b.mu.Unlock()
	for _, id := range ids {
		b.CloseShell(id)
	}
	b.cancel()
	if b.fail == nil {
		b.app.Profile.Close()
	}
}

func (b *Bridge) find(key string) (core.Question, bool) {
	list := b.app.Questions()
	i := slices.IndexFunc(list, func(q core.Question) bool { return q.Key == key })
	if i < 0 {
		return core.Question{Key: key, Slug: key, Exercise: lab.Exercise{Title: key}}, false
	}
	return list[i], true
}

func (b *Bridge) View(tab int, query, category, key string) (View, error) {
	if b.fail != nil {
		return View{}, b.fail
	}
	activity, err := b.app.Activity(b.ctx)
	if err != nil {
		return View{}, err
	}
	list := b.app.Questions()
	v := View{Profile: b.app.Profile.Name, Online: b.app.Online(), Rows: []Row{}}
	if at := b.app.Saved(); !at.IsZero() {
		v.Copied = at.UnixMilli()
	}
	for _, c := range core.Progress(list, activity.Marks) {
		v.Categories = append(v.Categories, Category(c))
	}
	for _, r := range core.Rows(core.Tab(tab), list, activity, query, category) {
		mark := activity.Marks[r.Key]
		row := Row{Key: r.Key, Title: r.Exercise.Title, Level: r.Level, Passed: mark.Passed, Saved: mark.Saved}
		switch core.Tab(tab) {
		case core.History:
			row.At, row.Elapsed, row.Solved = r.Attempt.Submitted.UnixMilli(), r.Attempt.Elapsed.Milliseconds(), r.Attempt.Passed
		case core.Notes:
			row.At, row.Text = r.Note.Updated.UnixMilli(), r.Note.Body
		}
		v.Rows = append(v.Rows, row)
	}
	if key != "" {
		v.Lab = b.describe(key, activity)
	}
	return v, nil
}

func (b *Bridge) describe(key string, activity core.Activity) *Lab {
	q, ok := b.find(key)
	mark := activity.Marks[key]
	l := &Lab{
		Key: key, Title: q.Exercise.Title, Topic: q.Exercise.Topic, Level: q.Level, Task: q.Exercise.Task, Hint: q.Exercise.Hint,
		Solutions: q.Exercise.Solutions, Missing: !ok, Saved: mark.Saved, Passed: mark.Passed, Notes: []Note{}, Attempts: []Attempt{},
	}
	for _, n := range activity.Notes {
		if n.Lab == key {
			l.Notes = append(l.Notes, Note{n.ID, n.Body, n.Updated.UnixMilli()})
		}
	}
	for _, a := range activity.Attempts {
		if a.Lab == key {
			l.Attempts = append(l.Attempts, Attempt{a.Submitted.UnixMilli(), a.Elapsed.Milliseconds(), a.Passed})
		}
	}
	return l
}

func (b *Bridge) Sync() (bool, error) { return b.app.Sync(b.ctx) }

func (b *Bridge) Connect() error {
	err := b.app.Connect(b.ctx)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func (b *Bridge) Disconnect() { b.app.Disconnect() }

func (b *Bridge) Active() (Active, error) {
	running, err := b.app.Running(b.ctx)
	for key, id := range running {
		q, _ := b.find(key)
		return Active{key, id, q.Exercise.Title}, nil
	}
	return Active{}, err
}

func (b *Bridge) Start(key string) (Started, error) {
	q, ok := b.find(key)
	if !ok {
		return Started{}, errors.New("this lab is no longer available")
	}
	task, err := b.app.Start(b.ctx, q)
	var setup core.SetupError
	if errors.As(err, &setup) {
		b.mu.Lock()
		b.install = setup.Command
		b.mu.Unlock()
		return Started{Image: setup.Image}, nil
	}
	var other core.ActiveError
	if errors.As(err, &other) {
		q, _ = b.find(other.Key)
		return Started{}, errors.New("finish or close “" + q.Exercise.Title + "” first")
	}
	return Started{ID: task.ID}, err
}

func (b *Bridge) Install() error {
	b.mu.Lock()
	command := b.install
	b.mu.Unlock()
	if command == nil {
		return errors.New("start a lab first")
	}
	return docker.Run(b.ctx, command, b.progress)
}

func (b *Bridge) Submit(key, id string) (Result, error) {
	q, _ := b.find(key)
	r, err := b.app.Submit(b.ctx, core.Task{Question: q, ID: id})
	if err != nil {
		return Result{}, err
	}
	result := Result{Passed: r.Passed, Elapsed: r.Elapsed.Milliseconds()}
	if r.Leftover != nil {
		result.Leftover = r.Leftover.Error()
	}
	return result, nil
}

func (b *Bridge) Discard(key, id string) error {
	q, _ := b.find(key)
	err := b.app.Discard(b.ctx, core.Task{Question: q, ID: id})
	if errors.Is(err, core.ErrNotRunning) {
		return nil
	}
	return err
}

func (b *Bridge) Random(category string) (string, error) {
	q, err := b.app.Generate(category)
	if errors.Is(err, core.ErrNoTemplate) {
		return "", errors.New("there are no random labs for " + category + ". Choose another category")
	}
	return q.Key, err
}

func (b *Bridge) Bookmark(key string, on bool) error {
	return b.app.Profile.Bookmark(b.ctx, key, on)
}

func (b *Bridge) SaveNote(key string, id int64, body string) error {
	_, err := b.app.Profile.SaveNote(b.ctx, key, id, body)
	return err
}

func (b *Bridge) RemoveNote(id int64) error { return b.app.Profile.RemoveNote(b.ctx, id) }
