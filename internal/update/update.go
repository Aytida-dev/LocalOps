package update

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os/exec"
	"path"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

const Wait = 24 * time.Hour

var (
	Version string
	Server  = "https://localops-bk.vercel.app/api/latest"
	web     = http.Client{Timeout: 10 * time.Second}
	safe    = regexp.MustCompile(`^https://[A-Za-z0-9._/-]+$`)
)

type Offer struct {
	Version string `json:"version"`
	Link    string `json:"link"`
	Command string `json:"command"`
	Auto    bool   `json:"auto"`

	terminal bool
}

func (o Offer) Text() string {
	if o.Command != "" {
		return o.Command
	}
	return o.Link
}

func numbers(version string) []int {
	parts := strings.Split(version, ".")
	list := make([]int, len(parts))
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil
		}
		list[i] = n
	}
	return list
}

func system() string {
	switch runtime.GOOS {
	case "darwin":
		return "mac"
	case "linux":
		for kind, owner := range map[string][]string{"deb/": {"dpkg-query", "-S"}, "arch/": {"pacman", "-Qqo"}} {
			out, _ := exec.Command(owner[0], owner[1], Path).Output()
			if name := strings.FieldsFunc(string(out), func(r rune) bool { return r == ':' || r == '\n' }); len(name) > 0 && name[0] == "localops-bin" {
				return "aur"
			} else if len(name) > 0 && name[0] == "localops" {
				return kind + runtime.GOARCH
			}
		}
	}
	return runtime.GOOS + "/" + runtime.GOARCH
}

func able(kind string, terminal bool) bool {
	switch {
	case kind == "mac":
		return bundle() != ""
	case strings.HasPrefix(kind, "windows/"):
		return true
	}
	root := "pkexec"
	if terminal {
		root = "sudo"
	}
	_, err := exec.LookPath(root)
	return err == nil
}

func command(system, link string) string {
	file := path.Base(link)
	switch {
	case strings.HasPrefix(system, "deb/"):
		return "wget " + link + " && sudo apt install ./" + file
	case strings.HasPrefix(system, "arch/"):
		return "curl -fLO " + link + " && sudo pacman -U ./" + file
	}
	return ""
}

func helper() string {
	for _, name := range []string{"yay", "paru"} {
		if _, err := exec.LookPath(name); err == nil {
			return name + " -S localops-bin"
		}
	}
	return ""
}

func Check(ctx context.Context, terminal bool) (Offer, error) {
	mine := numbers(Version)
	if mine == nil {
		return Offer{}, nil
	}
	tidy()
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, Server, nil)
	if err != nil {
		return Offer{}, err
	}
	r.Header.Set("User-Agent", "LocalOps")
	resp, err := web.Do(r)
	if err != nil {
		return Offer{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Offer{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return Offer{}, errors.New("the update server answered " + resp.Status)
	}
	var latest struct {
		Version string            `json:"version"`
		Page    string            `json:"page"`
		Files   map[string]string `json:"files"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&latest); err != nil {
		return Offer{}, err
	}
	if theirs := numbers(latest.Version); theirs == nil || slices.Compare(theirs, mine) <= 0 {
		return Offer{}, nil
	}
	kind := system()
	if kind == "aur" {
		return Offer{Version: latest.Version, Link: "https://aur.archlinux.org/packages/localops-bin", Command: helper()}, nil
	}
	if link := latest.Files[kind]; safe.MatchString(link) {
		return Offer{latest.Version, link, command(kind, link), able(kind, terminal), terminal}, nil
	}
	if !safe.MatchString(latest.Page) {
		return Offer{}, errors.New("the update server sent an unsafe link")
	}
	return Offer{Version: latest.Version, Link: latest.Page}, nil
}
