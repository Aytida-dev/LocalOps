package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatest(t *testing.T) {
	official := releases
	defer func() { releases = official }()
	status, location := http.StatusFound, ""
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/releases/latest" {
			t.Error(r.URL)
		}
		w.Header().Set("Location", location)
		w.WriteHeader(status)
	}))
	defer github.Close()
	releases = github.URL + "/releases"
	get := func(method string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		Latest(w, httptest.NewRequest(method, "/api/latest", nil))
		return w
	}

	location = releases + "/tag/v1.12.0"
	var body struct {
		Version, Page string
		Files         map[string]string
	}
	w := get(http.MethodGet)
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusOK {
		t.Fatal(w.Code, err, w.Body)
	}
	if body.Version != "1.12.0" || body.Page != location || len(body.Files) != len(packages) {
		t.Fatal(body)
	}
	if got := body.Files["arch/amd64"]; got != releases+"/download/v1.12.0/localops-1.12.0-1-x86_64.pkg.tar.zst" {
		t.Fatal(got)
	}
	for _, none := range []string{releases, releases + "/tag/nightly", ""} {
		location = none
		if w = get(http.MethodGet); w.Code != http.StatusNotFound {
			t.Fatal(none, w.Code)
		}
	}
	status = http.StatusTooManyRequests
	if w = get(http.MethodGet); w.Code != http.StatusServiceUnavailable || w.Header().Get("Cache-Control") != "" {
		t.Fatal(w.Code, w.Header())
	}
	if w = get(http.MethodPost); w.Code != http.StatusMethodNotAllowed {
		t.Fatal(w.Code)
	}
}
