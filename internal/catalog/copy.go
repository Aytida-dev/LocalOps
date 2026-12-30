package catalog

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type savedCopy struct {
	Saved     time.Time  `json:"saved"`
	Questions []Document `json:"questions"`
}

func Save(path string, docs []Document, at time.Time) error {
	data, err := json.MarshalIndent(savedCopy{at, docs}, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".questions-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	for range 5 {
		if err = os.Rename(f.Name(), path); err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return err
}

func Read(path string) ([]Document, time.Time, error) {
	var c savedCopy
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, c.Saved, err
	}
	if err = json.Unmarshal(data, &c); err != nil {
		return nil, time.Time{}, err
	}
	docs := slices.DeleteFunc(c.Questions, func(d Document) bool { return !d.usable() })
	return docs, c.Saved, nil
}
