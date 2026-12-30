package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const row = `{"_id":%d,"slug":"%s","title":"T","question":"Fix it","setup":"true","check":"true","solution":"true","difficulty":"Easy"}`

func clean(t *testing.T, address string) {
	t.Helper()
	official, quiet, bad := Server, calm, worried
	Server = address
	t.Cleanup(func() {
		Server, calm, worried = official, quiet, bad
		remote.Lock()
		defer remote.Unlock()
		remote.tag, remote.docs, remote.broken, remote.asked, remote.alive = "", nil, nil, time.Time{}, false
	})
}

func TestServer(t *testing.T) {
	var full, same atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"one"` {
			same.Add(1)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		full.Add(1)
		w.Header().Set("ETag", `"one"`)
		fmt.Fprintf(w, `{"questions":[`+row+`,`+row+`,{"_id":9,"slug":"half"},{"_id":"x"}]}`, 3, "noisy-telemetry", 4, "late-report")
	}))
	defer s.Close()
	clean(t, s.URL)
	docs, broken, err := Load(t.Context())
	if err != nil || len(docs) != 2 || len(broken) != 2 || docs[0].Question != "Fix it" {
		t.Fatal(docs, broken, err)
	}
	for _, ref := range []string{"4", "late-report"} {
		if d, err := Lookup(t.Context(), ref); err != nil || d.ID != 4 {
			t.Fatal(ref, d, err)
		}
	}
	if _, err = Lookup(t.Context(), "9"); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatal("incomplete question", err)
	}
	if _, err = Lookup(t.Context(), "77"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if full.Load() != 1 || same.Load() != 4 || !Alive() {
		t.Fatal("downloaded the list again", full.Load(), same.Load(), Alive())
	}
}

func TestServerFailures(t *testing.T) {
	status, text := http.StatusServiceUnavailable, ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status == http.StatusFound {
			w.Header().Set("Location", "http://example.invalid/")
		}
		w.WriteHeader(status)
		fmt.Fprint(w, text)
	}))
	defer s.Close()
	clean(t, s.URL)
	for _, test := range []struct {
		status int
		text   string
	}{{503, ""}, {404, "gone"}, {302, ""}, {200, "<html>Sign in to the hotel Wi-Fi"}, {200, `{"questions":[{"_id":1`}} {
		status, text = test.status, test.text
		remote.alive = true
		if _, err := List(t.Context()); !errors.Is(err, ErrUnreachable) || Alive() {
			t.Error(test, err)
		}
	}
	status, text = 200, `{"questions":[]}`
	if _, err := List(t.Context()); err == nil || errors.Is(err, ErrUnreachable) {
		t.Error("empty list", err)
	}
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := List(stopped); !errors.Is(err, context.Canceled) || !Alive() {
		t.Error("cancelling is not an outage", err)
	}
	for _, address := range []string{"http://example.invalid/", "http://127.0.0.1.example.invalid/", "example.invalid", "file:///etc/passwd", "https://", ""} {
		Server = address
		if _, err := List(t.Context()); err == nil || errors.Is(err, ErrUnreachable) || !strings.Contains(err.Error(), "https://") {
			t.Error(address, err)
		}
	}
}

func TestAliveAsksTheServer(t *testing.T) {
	var down atomic.Bool
	var heads atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			heads.Add(1)
		}
		if down.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		fmt.Fprintf(w, `{"questions":[`+row+`]}`, 3, "noisy-telemetry")
	}))
	defer s.Close()
	clean(t, s.URL)
	if Alive() || heads.Load() != 0 {
		t.Fatal("asked before anyone wanted questions")
	}
	if _, err := List(t.Context()); err != nil || !Alive() {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Millisecond)
	if !Alive() || heads.Load() != 0 {
		t.Fatal("asked again too soon")
	}
	calm, worried = 5*time.Millisecond, 5*time.Millisecond
	turn := func(want bool) {
		t.Helper()
		for range 400 {
			if Alive() == want {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("never became", want)
	}
	down.Store(true)
	turn(false)
	down.Store(false)
	turn(true)
}
