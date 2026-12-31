package docker

import (
	"strings"
	"testing"
)

func TestTyped(t *testing.T) {
	raw := "task\nls -l\nls -l\n\ncheck\npsql\nselect 1,\x01  2;\n\\q\nchmod 700 bin/backup\npause\nexit\n"
	if got := typed(raw); got != "ls -l\npsql\nselect 1,\n  2;\nchmod 700 bin/backup" {
		t.Fatalf("%q", got)
	}
	if got := typed("exit\n\n"); got != "" {
		t.Fatalf("%q", got)
	}
	long := typed("first\n" + strings.Repeat("a", 17<<10) + "\nlast\n")
	if long != "last" {
		t.Fatal(len(long))
	}
}
