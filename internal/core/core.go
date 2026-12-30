package core

import (
	"context"
	"errors"
	"maps"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"localops/internal/catalog"
	"localops/internal/docker"
	"localops/internal/generator"
	"localops/internal/lab"
	"localops/internal/personal"
)

var ErrNoTemplate = errors.New("no random labs in this category")

type App struct {
	Root    string
	Labs    map[string]lab.Exercise
	Profile *personal.Store
	library *library
	stamp   string
}

type Question struct {
	Key, Slug, Level string
	Exercise         lab.Exercise
}

type Category struct {
	Name          string
	Total, Passed int
}

func New(root string) (*App, error) {
	docker.Locate()
	if root == "" {
		var err error
		if root, err = unpack(); err != nil {
			return nil, err
		}
	}
	labs, err := lab.Load(filepath.Join(root, "labs"))
	if err != nil {
		return nil, err
	}
	return &App{Root: root, Labs: labs, library: &library{}}, nil
}

func (a *App) OpenProfile(ctx context.Context, name string) error {
	profile, err := personal.Open(ctx, name)
	if err != nil {
		return err
	}
	a.Profile = profile
	if a.library == nil {
		a.library = &library{}
	}
	docs, saved, err := catalog.Read(a.copyFile())
	if err == nil {
		a.library.docs, a.library.saved = docs, saved
	}
	return nil
}

func (a *App) Switch(ctx context.Context, name string) (*App, error) {
	profile, err := personal.Open(ctx, name)
	if err != nil {
		return nil, err
	}
	a.library.mu.Lock()
	defer a.library.mu.Unlock()
	return &App{Root: a.Root, Labs: a.Labs, Profile: profile, library: a.library}, nil
}

func stored(d catalog.Document) Question {
	return Question{strconv.Itoa(d.ID), d.Slug, d.Difficulty, d.Exercise()}
}

func local(key string, exercise lab.Exercise) Question {
	return Question{Key: key, Slug: key, Level: "Local", Exercise: exercise}
}

func (a *App) Local() []Question {
	a.library.mu.Lock()
	defer a.library.mu.Unlock()
	var list []Question
	for _, key := range slices.Sorted(maps.Keys(a.Labs)) {
		list = append(list, local(key, a.Labs[key]))
	}
	return list
}

func (a *App) Questions() []Question {
	a.library.mu.Lock()
	docs := a.library.docs
	a.library.mu.Unlock()
	var list []Question
	for _, d := range docs {
		list = append(list, stored(d))
	}
	return append(list, a.Local()...)
}

func (a *App) Generate(category string) (Question, error) {
	var topics []string
	for _, topic := range generator.Topics() {
		if category == "" || slices.Contains(lab.Categories(topic), category) {
			topics = append(topics, topic)
		}
	}
	if len(topics) == 0 {
		return Question{}, ErrNoTemplate
	}
	key, exercise, err := generator.Build(topics[rand.IntN(len(topics))], "", rand.IntN(1_000_000_000))
	if err != nil {
		return Question{}, err
	}
	if err = generator.Save(a.labsDir(), key, exercise); err != nil {
		return Question{}, err
	}
	a.library.mu.Lock()
	defer a.library.mu.Unlock()
	a.Labs[key] = exercise
	return local(key, exercise), nil
}

func (q Question) Matches(query, category, note string) bool {
	groups := lab.Categories(q.Exercise.Topic)
	if category != "" && !slices.Contains(groups, category) {
		return false
	}
	query = lab.NormalizeName(query)
	if query == "" {
		return true
	}
	if lab.NumericID.MatchString(query) {
		return q.Key == query
	}
	text := lab.NormalizeName(strings.Join([]string{q.Key, q.Slug, q.Level, q.Exercise.Title, q.Exercise.Topic, strings.Join(groups, " "), q.Exercise.Task, note}, " "))
	for term := range strings.SplitSeq(query, "-") {
		if !strings.Contains(text, term) {
			return false
		}
	}
	return true
}

func Search(list []Question, query, category string) []Question {
	var found []Question
	exact := lab.NormalizeName(query)
	for _, q := range list {
		if !q.Matches(query, category, "") {
			continue
		}
		if exact != "" && (q.Slug == exact || q.Key == exact) {
			found = slices.Insert(found, 0, q)
		} else {
			found = append(found, q)
		}
	}
	return found
}

func Progress(list []Question, marks map[string]personal.Mark) []Category {
	all := Category{Total: len(list)}
	counts := map[string]Category{}
	for _, q := range list {
		passed := 0
		if marks[q.Key].Passed {
			passed = 1
		}
		all.Passed += passed
		for _, name := range lab.Categories(q.Exercise.Topic) {
			g := counts[name]
			counts[name] = Category{name, g.Total + 1, g.Passed + passed}
		}
	}
	groups := []Category{all}
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		groups = append(groups, counts[name])
	}
	return groups
}
