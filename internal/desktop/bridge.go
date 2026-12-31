package desktop

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"localops/internal/core"
	"localops/internal/docker"
	"localops/internal/lab"
	"localops/internal/update"
)

type Bridge struct {
	app      *core.App
	fail     error
	ctx      context.Context
	cancel   context.CancelFunc
	progress func(string)
	report   func(int)
	quit     func()

	mu      sync.Mutex
	members map[string]*core.App
	install []string
	stop    map[string]context.CancelFunc
	shells  map[int]*docker.Shell
	opened  int
	offer   update.Offer
}

type Lab struct {
	Key    string   `json:"key"`
	Title  string   `json:"title"`
	Topic  string   `json:"topic"`
	Level  string   `json:"level"`
	Task   string   `json:"task"`
	Hint   string   `json:"hint"`
	Review string   `json:"review"`
	Fix    string   `json:"fix"`
	Groups []string `json:"groups"`
	Local  bool     `json:"local"`
	Passed bool     `json:"passed"`
	Saved  bool     `json:"saved"`
}

type Attempt struct {
	Key     string `json:"key"`
	At      int64  `json:"at"`
	Elapsed int64  `json:"elapsed"`
	Passed  bool   `json:"passed"`
}

type Review struct {
	Elapsed  int64  `json:"elapsed"`
	Failed   int    `json:"failed"`
	Commands string `json:"commands"`
}

type Note struct {
	ID   int64  `json:"id"`
	Key  string `json:"key"`
	Body string `json:"body"`
}

type View struct {
	Profile  string    `json:"profile"`
	Online   bool      `json:"online"`
	Copied   int64     `json:"copied"`
	Passed   int       `json:"passed"`
	Groups   []string  `json:"groups"`
	Labs     []Lab     `json:"labs"`
	Attempts []Attempt `json:"attempts"`
	Notes    []Note    `json:"notes"`
}

type Changes struct {
	Changed bool `json:"changed"`
	Due     bool `json:"due"`
}

type Found struct {
	Key  string `json:"key"`
	Note string `json:"note"`
}

type Person struct {
	Name    string `json:"name"`
	Passed  int    `json:"passed"`
	Running string `json:"running"`
}

type Active struct {
	Key     string `json:"key"`
	ID      string `json:"id"`
	Title   string `json:"title"`
	Started int64  `json:"started"`
	Problem string `json:"problem"`
	Link    string `json:"link"`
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
	b := &Bridge{
		members: map[string]*core.App{}, stop: map[string]context.CancelFunc{}, shells: map[int]*docker.Shell{},
		progress: func(string) {}, report: func(int) {}, quit: func() {},
	}
	b.ctx, b.cancel = context.WithCancel(ctx)
	app, err := core.New(root)
	if err == nil {
		err = app.OpenProfile(b.ctx, profile)
	}
	if b.fail = err; err == nil {
		b.app = app
		b.members[app.Profile.Name] = app
	}
	return b
}

func (b *Bridge) close() {
	b.mu.Lock()
	ids := slices.Collect(maps.Keys(b.shells))
	b.mu.Unlock()
	for _, id := range ids {
		b.CloseShell(id)
	}
	b.cancel()
	for _, app := range b.members {
		app.Profile.Close()
	}
}

func (b *Bridge) current() *core.App {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.app
}

func (b *Bridge) member(name string) (*core.App, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if app := b.members[name]; app != nil {
		return app, nil
	}
	app, err := b.app.Switch(b.ctx, name)
	if err == nil {
		b.members[name] = app
	}
	return app, err
}

func find(app *core.App, key string) (core.Question, bool) {
	list := app.Questions()
	i := slices.IndexFunc(list, func(q core.Question) bool { return q.Key == key })
	if i < 0 {
		return core.Question{Key: key, Slug: key, Exercise: lab.Exercise{Title: key}}, false
	}
	return list[i], true
}

func (b *Bridge) View() (View, error) {
	if b.fail != nil {
		return View{}, b.fail
	}
	app := b.current()
	activity, err := app.Activity(b.ctx)
	if err != nil {
		return View{}, err
	}
	v := View{
		Profile: app.Profile.Name, Online: app.Online(), Groups: slices.Clone(lab.Groups),
		Labs: []Lab{}, Attempts: []Attempt{}, Notes: []Note{},
	}
	if at := app.Saved(); !at.IsZero() {
		v.Copied = at.UnixMilli()
	}
	for _, mark := range activity.Marks {
		if mark.Passed {
			v.Passed++
		}
	}
	for _, q := range app.Questions() {
		mark := activity.Marks[q.Key]
		l := Lab{
			Key: q.Key, Title: q.Exercise.Title, Topic: q.Exercise.Topic, Level: q.Level, Task: q.Exercise.Task, Hint: q.Exercise.Hint,
			Review: q.Exercise.Review, Fix: q.Exercise.Fix(), Groups: lab.Categories(q.Exercise.Topic), Local: !q.Exercise.Catalog, Passed: mark.Passed, Saved: mark.Saved,
		}
		for _, name := range l.Groups {
			if !l.Local && !slices.Contains(v.Groups, name) {
				v.Groups = append(v.Groups, name)
			}
		}
		v.Labs = append(v.Labs, l)
	}
	for _, a := range activity.Attempts {
		v.Attempts = append(v.Attempts, Attempt{a.Lab, a.Submitted.UnixMilli(), a.Elapsed.Milliseconds(), a.Passed})
	}
	for _, n := range activity.Notes {
		v.Notes = append(v.Notes, Note{n.ID, n.Lab, n.Body})
	}
	return v, nil
}

func (b *Bridge) Search(query string) ([]Found, error) {
	app := b.current()
	activity, err := app.Activity(b.ctx)
	if err != nil {
		return nil, err
	}
	list, found := app.Questions(), []Found{}
	for _, r := range core.Rows(core.Browse, list, activity, query, "") {
		found = append(found, Found{Key: r.Key})
	}
	for _, r := range core.Rows(core.Notes, list, activity, query, "") {
		if !slices.ContainsFunc(found, func(f Found) bool { return f.Key == r.Key }) {
			found = append(found, Found{r.Key, r.Note.Body})
		}
	}
	return found, nil
}

func (b *Bridge) Sync() (Changes, error) {
	app := b.current()
	changed, err := app.Sync(b.ctx)
	return Changes{changed, app.Due()}, err
}

func (b *Bridge) Connect() error {
	err := b.current().Connect(b.ctx)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func (b *Bridge) Update() (update.Offer, error) {
	offer, err := update.Check(b.ctx, false)
	b.mu.Lock()
	defer b.mu.Unlock()
	if offer.Version != "" {
		b.offer = offer
	}
	return offer, err
}

func (b *Bridge) Upgrade() error {
	b.mu.Lock()
	offer := b.offer
	b.mu.Unlock()
	file, err := offer.Download(b.ctx, b.report)
	if err != nil {
		return err
	}
	defer os.RemoveAll(filepath.Dir(file))
	command, err := offer.Apply(file)
	if err == nil && command != nil {
		err = update.Elevate(command)
	}
	if err != nil {
		return err
	}
	if update.Open() != nil {
		return errors.New("the new version is in place. Close LocalOps and open it again")
	}
	b.quit()
	return nil
}

func (b *Bridge) Disconnect() { b.current().Disconnect() }

func (b *Bridge) People() ([]Person, error) {
	profiles, err := b.current().Profile.Profiles(b.ctx)
	if err != nil {
		return nil, err
	}
	people := make([]Person, len(profiles))
	var group sync.WaitGroup
	for i, p := range profiles {
		people[i].Name = p.Name
		app, err := b.member(p.Name)
		if err != nil {
			return nil, err
		}
		group.Go(func() {
			people[i].Passed = passed(b.ctx, app)
			running, _ := app.Running(b.ctx)
			for key := range running {
				q, _ := find(app, key)
				people[i].Running = q.Exercise.Title
			}
		})
	}
	group.Wait()
	return people, nil
}

func passed(ctx context.Context, app *core.App) int {
	marks, _ := app.Profile.Marks(ctx)
	count := 0
	for _, q := range app.Questions() {
		if q.Exercise.Catalog && marks[q.Key].Passed {
			count++
		}
	}
	return count
}

func (b *Bridge) Switch(name string) error {
	app, err := b.member(name)
	if err != nil {
		return err
	}
	b.mu.Lock()
	b.app = app
	b.mu.Unlock()
	return app.Profile.SelectUser(b.ctx, "use", name)
}

func (b *Bridge) Add(name string) error {
	if err := b.current().Profile.SelectUser(b.ctx, "add", name); err != nil {
		return err
	}
	return b.Switch(name)
}

func (b *Bridge) Active() (Active, error) {
	app := b.current()
	running, err := app.Running(b.ctx)
	var problem core.DockerProblem
	if errors.As(err, &problem) {
		return Active{Problem: problem.Text, Link: problem.Link}, nil
	}
	if err != nil {
		return Active{}, err
	}
	for key, id := range running {
		q, _ := find(app, key)
		began, err := app.Began(b.ctx, id)
		return Active{Key: key, ID: id, Title: q.Exercise.Title, Started: began.UnixMilli()}, err
	}
	return Active{}, nil
}

func (b *Bridge) stoppable(who string) (context.Context, func()) {
	ctx, cancel := context.WithCancel(b.ctx)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stop[who] = cancel
	return ctx, func() {
		cancel()
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.stop, who)
	}
}

func (b *Bridge) Cancel(who string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if cancel := b.stop[who]; cancel != nil {
		cancel()
	}
}

func (b *Bridge) Start(who, key string) (Started, error) {
	app, err := b.member(who)
	if err != nil {
		return Started{}, err
	}
	q, ok := find(app, key)
	if !ok {
		return Started{}, errors.New("this lab is no longer available")
	}
	ctx, done := b.stoppable(who)
	defer done()
	task, err := app.Start(ctx, q)
	var setup core.SetupError
	if errors.As(err, &setup) {
		b.mu.Lock()
		b.install = setup.Command
		b.mu.Unlock()
		return Started{Image: setup.Image}, nil
	}
	var other core.ActiveError
	if errors.As(err, &other) {
		q, _ = find(app, other.Key)
		return Started{}, errors.New("finish or close “" + q.Exercise.Title + "” first")
	}
	return Started{ID: task.ID}, err
}

func (b *Bridge) Install(who string) error {
	b.mu.Lock()
	command := b.install
	b.mu.Unlock()
	if command == nil {
		return errors.New("start a lab first")
	}
	ctx, done := b.stoppable(who)
	defer done()
	return docker.Run(ctx, command, b.progress)
}

func (b *Bridge) Submit(who, key, id string) (Result, error) {
	app, err := b.member(who)
	if err != nil {
		return Result{}, err
	}
	q, _ := find(app, key)
	r, err := app.Submit(b.ctx, core.Task{Question: q, ID: id})
	if err != nil {
		return Result{}, err
	}
	result := Result{Passed: r.Passed, Elapsed: r.Elapsed.Milliseconds()}
	if r.Leftover != nil {
		result.Leftover = r.Leftover.Error()
	}
	return result, nil
}

func (b *Bridge) Discard(who, key, id string) error {
	app, err := b.member(who)
	if err != nil {
		return err
	}
	q, _ := find(app, key)
	err = app.Discard(b.ctx, core.Task{Question: q, ID: id})
	if errors.Is(err, core.ErrNotRunning) {
		return nil
	}
	return err
}

func (b *Bridge) Review(key string) (Review, error) {
	r, err := b.current().Profile.Review(b.ctx, key, 0)
	return Review{r.Elapsed.Milliseconds(), r.Failed, r.Commands}, err
}

func (b *Bridge) Random() (string, error) {
	q, err := b.current().Generate("")
	return q.Key, err
}

func (b *Bridge) Bookmark(key string, on bool) error {
	return b.current().Profile.Bookmark(b.ctx, key, on)
}

func (b *Bridge) SaveNote(key string, id int64, body string) error {
	_, err := b.current().Profile.SaveNote(b.ctx, key, id, body)
	return err
}

func (b *Bridge) RemoveNote(id int64) error { return b.current().Profile.RemoveNote(b.ctx, id) }

func (b *Bridge) themeFile() string {
	return filepath.Join(filepath.Dir(b.current().Profile.Path), "theme")
}

func (b *Bridge) Theme() string {
	if b.fail != nil {
		return ""
	}
	raw, err := os.ReadFile(b.themeFile())
	if theme := strings.TrimSpace(string(raw)); err == nil && (theme == "dark" || theme == "light") {
		return theme
	}
	return ""
}

func (b *Bridge) SetTheme(theme string) error {
	return os.WriteFile(b.themeFile(), []byte(theme+"\n"), 0600)
}
