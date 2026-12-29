package catalog

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"localops/internal/docker"
	"localops/internal/lab"
)

func TestUsable(t *testing.T) {
	good := Document{ID: 33, Slug: "report-access", Question: "Fix it", Setup: "true\r\n", Check: "false", Solution: "true"}
	if !good.usable() {
		t.Fatal("rejected a complete question")
	}
	if e := good.Exercise(); e.Setup != "true\n" || !e.Catalog || e.Task != "Fix it" || len(e.Solutions) != 1 {
		t.Fatal("incorrect projection", e)
	}
	for name, change := range map[string]func(*Document){
		"id":       func(d *Document) { d.ID = 0 },
		"slug":     func(d *Document) { d.Slug = "Report Access" },
		"numeric":  func(d *Document) { d.Slug = "34" },
		"question": func(d *Document) { d.Question = "" },
		"setup":    func(d *Document) { d.Setup = " \n" },
		"check":    func(d *Document) { d.Check = "" },
		"solution": func(d *Document) { d.Solution = "" },
	} {
		bad := good
		change(&bad)
		if bad.usable() {
			t.Error("accepted invalid", name)
		}
	}
}

func TestStoredQuestions(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_MONGO") != "1" {
		t.Skip("set LOCALOPS_TEST_MONGO=1 to read the configured MongoDB")
	}
	ctx := t.Context()
	EnvFile = filepath.Join("..", "..", ".env")
	docs, broken, err := Load(ctx)
	if err != nil || len(docs) == 0 || len(broken) != 0 {
		t.Fatalf("%d usable questions, skipped _id %v, error %v", len(docs), broken, err)
	}
	for _, d := range docs {
		t.Run(d.Slug, func(t *testing.T) {
			for _, ref := range []string{d.Slug, strconv.Itoa(d.ID)} {
				if found, err := Lookup(ctx, ref); err != nil || found != d {
					t.Fatal(ref, err)
				}
			}
			if lab.Categories(d.Topic)[0] == "Other" {
				t.Error("missing category", d.Topic)
			}
			e := d.Exercise()
			for _, s := range []string{e.SetupScript(), e.Check, e.CheckScript(), e.Solutions[0]} {
				c := exec.Command("sh", "-n")
				c.Stdin = strings.NewReader(s)
				if out, err := c.CombinedOutput(); err != nil {
					t.Fatalf("%s: %v", out, err)
				}
			}
			if os.Getenv("LOCALOPS_TEST_DOCKER") == "1" {
				t.Parallel()
				if err := docker.Validate(ctx, strconv.Itoa(d.ID), e); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
