package core

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"

	"localops"
	"localops/internal/personal"
)

func project(dir string) bool {
	labs, err := os.Stat(filepath.Join(dir, "labs"))
	if err != nil || !labs.IsDir() {
		return false
	}
	_, err = os.Stat(filepath.Join(dir, "runtime", "Dockerfile"))
	return err == nil
}

func Root() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for range 4 {
			if project(dir) {
				return dir
			}
			dir = filepath.Dir(dir)
		}
	}
	if project(".") {
		return "."
	}
	return ""
}

func unpack() (string, error) {
	root, err := personal.Dir()
	if err != nil {
		return "", err
	}
	return root, fs.WalkDir(localops.Files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		path := filepath.Join(root, filepath.FromSlash(name))
		if entry.IsDir() {
			return os.MkdirAll(path, 0700)
		}
		data, err := localops.Files.ReadFile(name)
		if err != nil {
			return err
		}
		if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
			return nil
		}
		return replace(path, data)
	})
}

func replace(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
