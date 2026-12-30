package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"localops/internal/catalog"
	"localops/internal/lab"
)

func (a *App) labsDir() string { return filepath.Join(a.Root, "labs") }

func modified(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.ModTime().UnixNano()
}

func (a *App) Sync(ctx context.Context) (bool, error) {
	version, err := a.Profile.Version(ctx)
	if err != nil {
		return false, err
	}
	stamp := fmt.Sprint(version, modified(a.labsDir()), modified(a.copyFile()))
	l := &a.library
	l.mu.Lock()
	defer l.mu.Unlock()
	if stamp == l.stamp {
		return false, nil
	}
	l.stamp = stamp
	labs, err := lab.Load(a.labsDir())
	if err != nil {
		return true, err
	}
	a.Labs = labs
	if !l.online {
		if docs, saved, err := catalog.Read(a.copyFile()); err == nil {
			l.docs, l.saved = docs, saved
		}
	}
	return true, nil
}
