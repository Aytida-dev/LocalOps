package core

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"localops/internal/lab"
	"localops/internal/personal"
)

func testApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("MONGODB_URI", "")
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "labs"), os.DirFS("../../labs")); err != nil {
		t.Fatal(err)
	}
	app, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = app.OpenProfile(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Profile.Close() })
	return app
}

func TestQuestionsWithoutCatalog(t *testing.T) {
	app := testApp(t)
	list, err := app.Questions(t.Context())
	if err == nil || len(list) != len(app.Labs) || list[0].Key != "backup" {
		t.Fatal("local labs must stay available", len(list), err)
	}
}

func TestSearchAndProgress(t *testing.T) {
	list := []Question{
		{Key: "3", Slug: "noisy-telemetry", Level: "Easy", Exercise: lab.Exercise{Title: "Noisy telemetry", Topic: "Processes"}},
		{Key: "26", Slug: "invisible-release", Level: "Hard", Exercise: lab.Exercise{Title: "Invisible release", Topic: "Filesystem"}},
		{Key: "mixed", Slug: "mixed", Level: "Local", Exercise: lab.Exercise{Topic: "permissions, processes"}},
		{Key: "release", Slug: "release", Level: "Local", Exercise: lab.Exercise{Topic: "Symbolic links"}},
	}
	for _, test := range []struct{ query, category, want string }{
		{"", "", "3 26 mixed release"},
		{"release", "", "release 26"},
		{"3", "", "3"},
		{"Noisy Telemetry", "", "3"},
		{"", "Linux Processes", "3 mixed"},
		{"easy", "Files & Storage", ""},
	} {
		var keys []string
		for _, q := range Search(list, test.query, test.category) {
			keys = append(keys, q.Key)
		}
		if got := strings.Join(keys, " "); got != test.want {
			t.Errorf("%q in %q: got %q, want %q", test.query, test.category, got, test.want)
		}
	}
	if !list[0].Matches("reboot", "", "check after reboot") {
		t.Error("note text ignored")
	}
	groups := Progress(list, map[string]personal.Mark{"mixed": {Passed: true}, "3": {Saved: true}})
	want := []Category{{"", 4, 1}, {"Files & Storage", 3, 1}, {"Linux Processes", 2, 1}}
	if len(groups) != len(want) {
		t.Fatal(groups)
	}
	for i := range want {
		if groups[i] != want[i] {
			t.Errorf("got %v, want %v", groups[i], want[i])
		}
	}
}

func TestGenerate(t *testing.T) {
	app := testApp(t)
	before := len(app.Labs)
	q, err := app.Generate("Networking")
	if err != nil || !strings.HasPrefix(q.Key, "ports-") || q.Level != "Local" || len(q.Exercise.Solutions) != 1 {
		t.Fatal(q, err)
	}
	other, err := app.Generate("")
	if err != nil || other.Key == q.Key {
		t.Fatal(other, err)
	}
	saved, err := lab.Load(filepath.Join(app.Root, "labs"))
	if err != nil || len(saved) != before+2 || !reflect.DeepEqual(saved[q.Key], q.Exercise) || !reflect.DeepEqual(saved, app.Labs) {
		t.Fatal("random labs must survive a restart", len(saved), err)
	}
	if _, err = app.Generate("Databases"); !errors.Is(err, ErrNoTemplate) || len(app.Labs) != before+2 {
		t.Fatal(err)
	}
}

func TestCoreStaysHeadless(t *testing.T) {
	for _, name := range []string{"core", "catalog", "docker", "generator", "lab", "personal"} {
		files, err := filepath.Glob(filepath.Join("..", name, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatal(name, err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range file.Imports {
				for _, banned := range []string{"charm", "x/term", "internal/tui", "pflag"} {
					if strings.Contains(spec.Path.Value, banned) {
						t.Errorf("%s imports %s", path, spec.Path.Value)
					}
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if s, ok := n.(*ast.SelectorExpr); ok {
					if x, ok := s.X.(*ast.Ident); ok {
						switch use := x.Name + "." + s.Sel.Name; use {
						case "fmt.Print", "fmt.Println", "fmt.Printf", "os.Stdin", "os.Stdout", "os.Stderr":
							t.Errorf("%s uses %s", path, use)
						}
					}
				}
				return true
			})
		}
	}
}
