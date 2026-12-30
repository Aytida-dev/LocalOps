package catalog

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestSavedCopy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "questions.json")
	if _, _, err := Read(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	good := Document{ID: 3, Slug: "noisy-telemetry", Question: "Fix <it>", Setup: "true\r\n", Check: "false", Solution: "true", Difficulty: "Easy"}
	at := time.Now()
	for range 2 {
		if err := Save(path, []Document{good, {ID: 4, Slug: "broken"}}, at); err != nil {
			t.Fatal(err)
		}
	}
	docs, saved, err := Read(path)
	if err != nil || len(docs) != 1 || docs[0] != good || !saved.Equal(at) {
		t.Fatal(docs, saved, err)
	}
	info, err := os.Stat(path)
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	if left, err := os.ReadDir(filepath.Dir(path)); err != nil || len(left) != 1 {
		t.Fatal("temporary files left behind", left, err)
	}
	if err = os.WriteFile(path, []byte("{\"questions\": [{"), 0600); err != nil {
		t.Fatal(err)
	}
	if docs, _, err := Read(path); err == nil || len(docs) != 0 {
		t.Fatal("accepted a damaged copy")
	}
}
