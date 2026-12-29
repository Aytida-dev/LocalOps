package catalog

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConnectionURI(t *testing.T) {
	original := EnvFile
	defer func() { EnvFile = original }()
	EnvFile = filepath.Join(t.TempDir(), ".env")
	t.Setenv(uriName, "")
	if _, err := connectionURI(); err == nil || !strings.Contains(err.Error(), uriName) {
		t.Fatal("missing configuration", err)
	}
	if err := os.WriteFile(EnvFile, []byte("# comment\nMONGODB_URI=\"mongodb://file/?a=1#x\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if uri, err := connectionURI(); err != nil || uri != "mongodb://file/?a=1#x" {
		t.Fatal(uri, err)
	}
	if os.Getenv(uriName) != "" {
		t.Fatal("file values leaked into the process environment")
	}
	t.Setenv(uriName, "mongodb://process")
	if uri, err := connectionURI(); err != nil || uri != "mongodb://process" {
		t.Fatal(uri, err)
	}
	t.Setenv(uriName, "")
	if err := os.WriteFile(EnvFile, []byte("topsecret value without a name\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := connectionURI(); err == nil || strings.Contains(err.Error(), "topsecret") {
		t.Fatal("unsafe parse error", err)
	}
}

func TestLookupFailureCanRecover(t *testing.T) {
	defer func() { link.questions = nil }()
	link.questions = nil
	t.Setenv(uriName, "mongodb+srv://user:topsecret@cluster0.localops.invalid/")
	if _, err := questions(); !errors.Is(err, ErrUnreachable) {
		t.Fatal(err)
	}
	t.Setenv(uriName, "user:topsecret@nowhere")
	if _, err := questions(); err == nil || errors.Is(err, ErrUnreachable) || strings.Contains(err.Error(), "topsecret") {
		t.Fatal(err)
	}
	t.Setenv(uriName, "mongodb://127.0.0.1:1")
	if c, err := questions(); err != nil || c.Name() != "questions" {
		t.Fatal("still failing after the address was fixed", err)
	}
}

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
	if err != nil || info.Mode().Perm() != 0600 {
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
