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
	cancel context.CancelFunc

	online, linking, wanted, met, lost bool
}

const tries = 3

var pause = 2 * time.Second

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

func (a *App) Reconnecting() bool {
	a.library.mu.Lock()
	defer a.library.mu.Unlock()
	return a.library.linking && a.library.met && !a.library.online
}

func (a *App) Due() bool {
	l := a.library
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.wanted || l.linking || l.online == catalog.Alive() && !l.lost {
		return false
	}
	l.online, l.lost = false, false
	return true
}

func (l *library) list(ctx context.Context, attempts int) ([]catalog.Document, error) {
	docs, err := catalog.List(ctx)
	for i := 1; i < attempts && errors.Is(err, catalog.ErrUnreachable); i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(i) * pause):
		}
		docs, err = catalog.List(ctx)
	}
	return docs, err
}

func (a *App) Connect(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	l := a.library
	l.mu.Lock()
	if l.cancel != nil {
		l.cancel()
	}
	l.cancel, l.linking, l.wanted, l.lost = cancel, true, true, false
	attempts := 1
	if l.met {
		attempts = tries
	}
	l.mu.Unlock()
	docs, err := l.list(ctx, attempts)
	l.mu.Lock()
	defer l.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	l.online, l.linking = err == nil, false
	l.wanted = err == nil || errors.Is(err, catalog.ErrUnreachable)
	if err != nil {
		return err
	}
	l.met = true
	l.docs, l.saved = docs, time.Now()
	if err = catalog.Save(a.copyFile(), docs, l.saved); err != nil {
		return fmt.Errorf("could not save questions for offline use: %w", err)
	}
	return nil
}

func (a *App) Disconnect() {
	l := a.library
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cancel != nil {
		l.cancel()
	}
	l.online, l.linking, l.wanted, l.lost = false, false, false, false
}

func (l *library) drop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.online, l.lost = false, l.wanted
}

func (a *App) latest(ctx context.Context, q Question) (Question, error) {
	if !q.Exercise.Catalog || !a.Online() {
		return q, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	d, err := catalog.Lookup(ctx, q.Key)
	if errors.Is(err, catalog.ErrUnreachable) {
		a.library.drop()
		return q, nil
	}
	if err != nil {
		return q, err
	}
	l := a.library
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
