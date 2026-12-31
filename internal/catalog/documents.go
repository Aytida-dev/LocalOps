package catalog

import (
	"strings"

	"localops/internal/lab"
)

type Document struct {
	ID         int    `json:"_id"`
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	Topic      string `json:"topic"`
	Question   string `json:"question"`
	Hint       string `json:"hint"`
	Review     string `json:"review,omitempty"`
	Mode       string `json:"mode"`
	Difficulty string `json:"difficulty"`
	Setup      string `json:"setup"`
	Check      string `json:"check"`
	Solution   string `json:"solution"`
}

func (d Document) Exercise() lab.Exercise {
	script := func(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
	return lab.Exercise{
		Title: d.Title, Task: d.Question, Topic: d.Topic, Hint: d.Hint, Review: d.Review,
		Setup: script(d.Setup), Check: script(d.Check), Solutions: []string{script(d.Solution)}, Catalog: true,
	}
}

func (d Document) usable() bool {
	if d.ID < 1 || !lab.ValidID.MatchString(d.Slug) || lab.NumericID.MatchString(d.Slug) {
		return false
	}
	for _, text := range []string{d.Question, d.Setup, d.Check, d.Solution} {
		if strings.TrimSpace(text) == "" {
			return false
		}
	}
	return true
}
