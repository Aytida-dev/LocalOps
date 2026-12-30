package core

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"localops/internal/catalog"
)

type library struct {
	mu     sync.Mutex
	docs   []catalog.Document
	saved  time.Time
	stamp  string
	online bool
	cancel context.CancelFunc
}

func (a *App) copyFile() string {
	return filepath.Join(filepath.Dir(a.Profile.Path), "questions.json")
}

func (a *App) Online() bool {
	a.library.mu.Lock()
	defer a.library.mu.Unlock()
	return a.library.online
}

func (a *App) Saved() time.Time {
	a.library.mu.Lock()
	defer a.library.mu.Unlock()
	return a.library.saved
}

func (a *App) Connect(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	l := &a.library
	l.mu.Lock()
	if l.cancel != nil {
		l.cancel()
	}
	l.cancel = cancel
	l.mu.Unlock()
	docs, err := catalog.List(ctx)
	l.mu.Lock()
	defer l.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	l.online = err == nil
	if err != nil {
		return err
	}
	l.docs, l.saved = docs, time.Now()
	if err = catalog.Save(a.copyFile(), docs, l.saved); err != nil {
		return fmt.Errorf("could not save questions for offline use: %w", err)
	}
	return nil
}

func (a *App) Disconnect() {
	l := &a.library
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cancel != nil {
		l.cancel()
	}
	l.online = false
}

func (a *App) latest(ctx context.Context, q Question) (Question, error) {
	if !q.Exercise.Catalog || !a.Online() {
		return q, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	d, err := catalog.Lookup(ctx, q.Key)
	if errors.Is(err, catalog.ErrUnreachable) {
		a.Disconnect()
		return q, nil
	}
	if err != nil {
		return q, err
	}
	l := &a.library
	l.mu.Lock()
	defer l.mu.Unlock()
	l.docs = slices.Clone(l.docs)
	for i := range l.docs {
		if l.docs[i].ID == d.ID {
			l.docs[i] = d
		}
	}
	return stored(d), nil
}
