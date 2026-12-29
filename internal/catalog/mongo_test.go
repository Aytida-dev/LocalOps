package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
