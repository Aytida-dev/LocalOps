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

func system(terminal bool) string {
	switch runtime.GOOS {
	case "darwin":
		if terminal {
			return "mac/terminal"
		}
		return "mac"
	case "linux":
		for _, kind := range [][2]string{{"dpkg", "deb/"}, {"pacman", "arch/"}} {
			if _, err := exec.LookPath(kind[0]); err == nil {
				return kind[1] + runtime.GOARCH
			}
		}
	}
	return runtime.GOOS + "/" + runtime.GOARCH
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

func Check(ctx context.Context, terminal bool) (Offer, error) {
	mine := numbers(Version)
	if mine == nil {
		return Offer{}, nil
	}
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
	kind := system(terminal)
	if link := latest.Files[kind]; safe.MatchString(link) {
		return Offer{latest.Version, link, command(kind, link)}, nil
	}
	if !safe.MatchString(latest.Page) {
		return Offer{}, errors.New("the update server sent an unsafe link")
	}
	return Offer{Version: latest.Version, Link: latest.Page}, nil
}
