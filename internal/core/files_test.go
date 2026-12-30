package core

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"localops/internal/catalog"
	"localops/internal/lab"
)

func TestInstalled(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	catalog.Server = ""
	t.Chdir(t.TempDir())
	if err := os.Mkdir("labs", 0700); err != nil {
		t.Fatal(err)
	}
	if root := Root(); root != "" {
		t.Fatalf("took %q for the project folder", root)
	}
	app, err := New(Root())
	if err != nil {
		t.Fatal(err)
	}
	if app.Root != filepath.Join(state, "localops") || app.Labs["backup"].Title == "" {
		t.Fatal(app.Root, len(app.Labs))
	}
	if err = app.OpenProfile(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	defer app.Profile.Close()
	made, err := app.Generate("")
	if err != nil {
		t.Fatal(err)
	}
	shipped := filepath.Join(app.Root, "labs", "backup.json")
	if err = os.WriteFile(shipped, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	again, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	if again.Labs["backup"].Title != app.Labs["backup"].Title || again.Labs[made.Key].Title == "" {
		t.Fatal("an update lost a lab")
	}
	left, err := filepath.Glob(filepath.Join(app.Root, "labs", ".pending-*"))
	if err != nil || len(left) != 0 {
		t.Fatal(left, err)
	}
	t.Setenv("PATH", t.TempDir())
	var setup SetupError
	err = again.installed(t.Context(), Question{Key: "1", Exercise: lab.Exercise{Catalog: true}})
	if !errors.As(err, &setup) {
		t.Fatal(err)
	}
	from := setup.Command[len(setup.Command)-1]
	if data, err := os.ReadFile(filepath.Join(from, "Dockerfile")); err != nil || !strings.HasPrefix(string(data), "FROM ") {
		t.Fatal(from, err)
	}
}
