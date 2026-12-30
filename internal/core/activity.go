package core

import (
	"context"

	"localops/internal/lab"
	"localops/internal/personal"
)

type Tab int

const (
	Browse Tab = iota
	Bookmarks
	History
	Notes
)

type Activity struct {
	Marks    map[string]personal.Mark
	Attempts []personal.Attempt
	Notes    []personal.Entry
}

type Row struct {
	Question
	Attempt personal.Attempt
	Note    personal.Entry
}

func (a *App) Activity(ctx context.Context) (Activity, error) {
	var v Activity
	var err error
	if v.Marks, err = a.Profile.Marks(ctx); err != nil {
		return v, err
	}
	if v.Attempts, err = a.Profile.History(ctx, ""); err != nil {
		return v, err
	}
	v.Notes, err = a.Profile.Entries(ctx, "notes", "")
	return v, err
}

func Rows(tab Tab, list []Question, v Activity, query, category string) []Row {
	var rows []Row
	if tab == Browse {
		for _, q := range Search(list, query, category) {
			rows = append(rows, Row{Question: q})
		}
		return rows
	}
	known := map[string]Question{}
	for _, q := range list {
		known[q.Key] = q
	}
	add := func(key string, attempt personal.Attempt, note personal.Entry) {
		q, ok := known[key]
		if !ok {
			q = Question{Key: key, Slug: key, Level: "Missing", Exercise: lab.Exercise{Title: "Lab unavailable"}}
		}
		if q.Matches(query, category, note.Body) {
			rows = append(rows, Row{q, attempt, note})
		}
	}
	switch tab {
	case Bookmarks:
		for _, q := range list {
			if v.Marks[q.Key].Saved {
				add(q.Key, personal.Attempt{}, personal.Entry{})
			}
		}
	case History:
		for _, attempt := range v.Attempts {
			add(attempt.Lab, attempt, personal.Entry{})
		}
	case Notes:
		for _, note := range v.Notes {
			add(note.Lab, personal.Attempt{}, note)
		}
	}
	return rows
}
