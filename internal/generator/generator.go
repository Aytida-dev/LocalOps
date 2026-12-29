package generator

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"localops/internal/lab"
)

var validID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func Build(prompt, name string, seed int) (string, lab.Exercise, error) {
	l := lab.Exercise{Seed: seed}
	if seed < 0 || seed >= 1_000_000_000 {
		return "", l, errors.New("seed must be between 0 and 999999999")
	}
	if len(prompt) > 4096 {
		return "", l, errors.New("prompt is too long")
	}
	terms := strings.NewReplacer("-", " ", "_", " ").Replace(strings.ToLower(prompt))
	switch lab.NormalizeName(prompt) {
	case "3", "noisy-telemetry":
		terms = "processes"
	case "49", "report-totals", "report-totals":
		terms = "csv"
	}
	r := newVariant(seed)
	var selected, tasks, hints, setup, checks []string
	label := "Mixed incident"
	for _, t := range topics {
		if !regexp.MustCompile(`\b(?:` + t.pattern + `)\b`).MatchString(terms) {
			continue
		}
		s := t.make(r)
		selected = append(selected, t.name)
		n := len(selected)
		if n == 1 {
			label = t.title
		} else {
			label = "Mixed incident"
		}
		tasks = append(tasks, fmt.Sprintf("%d. %s", n, s.task))
		hints = append(hints, fmt.Sprintf("%d. %s", n, s.hint))
		setup = append(setup, s.setup)
		checks = append(checks, fmt.Sprintf("(\n%s\n) || { echo 'Task %d needs attention (%s).'; exit 1; }", s.check, n, t.name))
		l.Solutions = append(l.Solutions, s.fix)
	}
	if len(selected) == 0 {
		return "", l, errors.New("no supported topic. Run ./localops topics")
	}
	if name == "" {
		prefix := "mixed"
		if len(selected) == 1 {
			prefix = selected[0]
		}
		name = fmt.Sprintf("%s-%d", prefix, seed)
	}
	if !validID.MatchString(name) {
		return "", l, errors.New("use a lowercase ID starting with a letter, up to 40 letters, digits or hyphens")
	}
	l.Title = fmt.Sprintf("%s #%d", label, seed)
	l.Topic = strings.Join(selected, ", ")
	l.Task = strings.Join(tasks, "\n")
	l.Hint = strings.Join(hints, "\n")
	l.Setup = strings.Join(setup, "\n")
	l.Check = strings.Join(checks, "\n")
	return name, l, nil
}

func Save(dir, key string, l lab.Exercise) error {
	if !validID.MatchString(key) {
		return errors.New("invalid lab ID")
	}
	f, err := os.CreateTemp(dir, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err = enc.Encode(l); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Link(f.Name(), filepath.Join(dir, key+".json"))
}
