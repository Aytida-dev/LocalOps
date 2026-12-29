package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	Mode       string `json:"mode"`
	Reference  string `json:"reference_title"`
	Difficulty string `json:"reference_difficulty"`
	Setup      string `json:"setup"`
	Check      string `json:"check"`
	Solution   string `json:"solution"`
}

func (d Document) Exercise() lab.Exercise {
	return lab.Exercise{
		Title: d.Title, Task: d.Question, Topic: d.Topic, Hint: d.Hint,
		Setup: d.Setup, Check: d.Check, Solutions: []string{d.Solution}, Catalog: true,
	}
}

func Documents(root string, scripts bool) ([]Document, error) {
	entries, err := os.ReadDir(filepath.Join(root, "catalog"))
	if err != nil {
		return nil, err
	}
	docs := []Document{}
	ids := map[int]bool{}
	slugs := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, "catalog", entry.Name())
		b, err := os.ReadFile(filepath.Join(dir, "question.json"))
		if err != nil {
			return nil, err
		}
		var d Document
		if err = json.Unmarshal(b, &d); err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		if d.ID < 1 || ids[d.ID] || !lab.ValidID.MatchString(d.Slug) || slugs[d.Slug] || d.Question == "" {
			return nil, fmt.Errorf("invalid or duplicate question in %s", dir)
		}
		ids[d.ID] = true
		slugs[d.Slug] = true
		if scripts {
			for file, dest := range map[string]*string{"setup": &d.Setup, "check": &d.Check, "solution": &d.Solution} {
				b, err := os.ReadFile(filepath.Join(dir, file+".sh"))
				if err != nil {
					return nil, err
				}
				if len(strings.TrimSpace(string(b))) == 0 {
					return nil, fmt.Errorf("empty %s script in %s", file, dir)
				}
				*dest = strings.ReplaceAll(string(b), "\r\n", "\n")
			}
		}
		docs = append(docs, d)
	}
	if len(docs) == 0 {
		return nil, errors.New("no bundled questions")
	}
	return docs, nil
}
