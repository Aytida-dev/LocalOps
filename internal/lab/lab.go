package lab

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

type Exercise struct {
	Title     string   `json:"title"`
	Topic     string   `json:"topic"`
	Task      string   `json:"task"`
	Hint      string   `json:"hint"`
	Review    string   `json:"review,omitempty"`
	Setup     string   `json:"setup"`
	Check     string   `json:"check"`
	Solutions []string `json:"solutions,omitempty"`
	Seed      int      `json:"seed"`
	Catalog   bool     `json:"-"`
}

var ValidID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
var NumericID = regexp.MustCompile(`^[0-9]+$`)
var fixes = map[string]string{
	"workers": `kill "$(cat run/replay.pid)" && sleep 1`,
	"release": `rm current && ln -s builds/r42 current`,
	"backup":  "chmod 700 bin/backup && ./bin/backup",
	"gateway": `sed -i 's/8080/8088/' conf/gateway.conf`,
	"outage":  `echo '14:06 22' > answer.txt`,
}

func Load(dir string) (map[string]Exercise, error) {
	labs := make(map[string]Exercise)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		key := strings.TrimSuffix(entry.Name(), ".json")
		if !ValidID.MatchString(key) {
			return nil, fmt.Errorf("invalid lab ID %q", key)
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		var l Exercise
		if err = json.Unmarshal(data, &l); err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if len(l.Solutions) == 0 && fixes[key] != "" {
			l.Solutions = []string{fixes[key]}
		}
		labs[key] = l
	}
	return labs, nil
}

// Always quote text tasks as data. Only setup, solution and check are executable.
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

func (l Exercise) CheckScript() string {
	check := l.Check
	if l.Catalog {
		check = "sh -eu -c " + quote(check)
	}
	return "cd /tmp || exit 2\nPATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin\nif (\n" + check +
		"\n) 2>/dev/null; then echo PASS; else echo 'Not solved yet. Try task or hint.'; exit 1; fi\n"
}

func (l Exercise) SetupScript() string {
	var b strings.Builder
	b.WriteString("set -eu\nmkdir .tools\n" + l.Setup + "\n")
	for _, tool := range []struct{ name, body string }{
		{"task", "printf '%s\\n' " + quote(l.Task)},
		{"hint", "printf '%s\\n' " + quote(l.Hint)},
		{"check", l.CheckScript()},
	} {
		script := "#!/bin/sh\ncd /tmp || exit 1\n" + tool.body
		fmt.Fprintf(&b, "printf '%%s\\n' %s > .tools/%s\n", quote(script), tool.name)
	}
	return b.String() + "chmod 700 .tools/*\n"
}

func (l Exercise) Fix() string {
	lines := strings.Split(strings.TrimSpace(strings.Join(l.Solutions, "\n")), "\n")
	for len(lines) > 1 && slices.Contains([]string{"#!/bin/sh", "set -eu", "cd /tmp", ""}, strings.TrimSpace(lines[0])) {
		lines = lines[1:]
	}
	return strings.Join(lines, "\n")
}

func NormalizeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, norm.NFKD.String(s))
	return strings.Join(strings.Fields(s), "-")
}
