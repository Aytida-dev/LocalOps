package catalog

import (
	"os/exec"
	"strings"
	"testing"
)

func TestDocuments(t *testing.T) {

	docs, e := Documents("../..", true)
	if e != nil {
		t.Fatal(e)
	}
	if len(docs) < 30 {
		t.Fatal("incomplete library")
	}
	for i, d := range docs {
		want := i + 1
		if i >= 7 {
			want += 2
		}
		if i < 30 && d.ID != want {
			t.Fatalf("unexpected ID %d", d.ID)
		}
		t.Run(d.Slug, func(t *testing.T) {
			lab := d.Exercise()
			if lab.Task != d.Question || lab.Check != d.Check || lab.Setup != d.Setup || lab.Solutions[0] != d.Solution {
				t.Fatal("incorrect projection")
			}
			for _, s := range []string{lab.SetupScript(), lab.Check, lab.CheckScript(), d.Solution} {
				c := exec.Command("sh", "-n")
				c.Stdin = strings.NewReader(s)
				if out, e := c.CombinedOutput(); e != nil {
					t.Fatalf("%s: %v", out, e)
				}
			}
		})
	}
}
