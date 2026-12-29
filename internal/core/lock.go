package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func (a *App) reserve(ctx context.Context) (*os.File, error) {
	path := filepath.Join(filepath.Dir(a.Profile.Path), ".task-"+a.Profile.Owner+".lock")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.New("a task is starting or running for this profile")
		}
		return nil, err
	}
	active, err := a.Running(ctx)
	if err != nil {
		file.Close()
		return nil, err
	}
	for key := range active {
		file.Close()
		return nil, ActiveError{key}
	}
	return file, nil
}
