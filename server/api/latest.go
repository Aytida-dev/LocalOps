package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var (
	releases = "https://github.com/Aytida-dev/LocalOps/releases"
	tagged   = regexp.MustCompile(`/releases/tag/v(\d+\.\d+\.\d+)$`)
	github   = http.Client{
		Timeout:       8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
)

var packages = map[string]string{
	"windows/amd64": "localops_VERSION_windows_amd64.zip",
	"windows/arm64": "localops_VERSION_windows_arm64.zip",
	"mac":           "localops_VERSION_mac.zip",
	"mac/terminal":  "localops_VERSION_mac_terminal.tar.gz",
	"deb/amd64":     "localops_VERSION_amd64.deb",
	"arch/amd64":    "localops-VERSION-1-x86_64.pkg.tar.zst",
}

func newest(r *http.Request) (string, error) {
	ask, err := http.NewRequestWithContext(r.Context(), http.MethodHead, releases+"/latest", nil)
	if err != nil {
		return "", err
	}
	resp, err := github.Do(ask)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusNotFound {
		return "", errors.New("GitHub answered " + resp.Status)
	}
	if found := tagged.FindStringSubmatch(resp.Header.Get("Location")); found != nil {
		return found[1], nil
	}
	return "", nil
}

func Latest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "use GET", http.StatusMethodNotAllowed)
		return
	}
	version, err := newest(r)
	if err != nil {
		log.Print(err)
		http.Error(w, "the newest version is not known right now", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=0, s-maxage=300, stale-while-revalidate=3600, stale-if-error=86400")
	if version == "" {
		http.Error(w, "there is no release yet", http.StatusNotFound)
		return
	}
	files := map[string]string{}
	for system, name := range packages {
		files[system] = releases + "/download/v" + version + "/" + strings.ReplaceAll(name, "VERSION", version)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"version": version, "page": releases + "/tag/v" + version, "files": files})
}
