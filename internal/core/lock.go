package core

import (
	"errors"
	"path/filepath"

	"github.com/gofrs/flock"
)

var ErrBusy = errors.New("another LocalOps window is starting, submitting or closing a lab. Try again in a moment")

func (a *App) hold() (*flock.Flock, error) {
	path := filepath.Join(filepath.Dir(a.Profile.Path), ".task-"+a.Profile.Owner+".lock")
	lock := flock.New(path, flock.SetPermissions(0600))
	held, err := lock.TryLock()
	if err != nil {
		return nil, err
	}
	if !held {
		return nil, ErrBusy
	}
	return lock, nil
}
