package core

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"localops/internal/catalog"
)

const list = `{"questions":[{"_id":3,"slug":"noisy-telemetry","title":"Noisy telemetry","topic":"Processes","difficulty":"Easy","question":"Fix it","setup":"true","check":"true","solution":"true"}]}`

func serve(t *testing.T, address string) *httptest.Server {
	t.Helper()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, list) }))
	s.Listener.Close()
	s.Listener = listener
	s.Start()
	t.Cleanup(s.Close)
	return s
}

func hurry(t *testing.T) {
	old := pause
	pause = 50 * time.Millisecond
	t.Cleanup(func() { pause = old })
}

func TestReconnect(t *testing.T) {
	app := testApp(t)
	hurry(t)
	ctx := t.Context()
	server := serve(t, "127.0.0.1:0")
	catalog.Server = server.URL
	if app.Due() {
		t.Fatal("reconnected before anyone asked for a connection")
	}
	if err := app.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	if !app.Online() || app.Reconnecting() || app.Due() {
		t.Fatal("not online after connecting", app.Online(), app.Reconnecting())
	}
	server.Close()
	q := app.Questions()[0]
	if got, err := app.latest(ctx, q); err != nil || got.Key != q.Key {
		t.Fatal("saved question lost with the connection", err)
	}
	if app.Online() || !app.Due() {
		t.Fatal("a lost connection must be retried")
	}
	done := make(chan error, 1)
	go func() { done <- app.Connect(ctx) }()
	for range 100 {
		if app.Reconnecting() {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !app.Reconnecting() || app.Due() {
		t.Fatal("reconnecting is not visible")
	}
	serve(t, server.Listener.Addr().String())
	if err := <-done; err != nil || !app.Online() || app.Reconnecting() {
		t.Fatal("did not come back", err)
	}
	app.Disconnect()
	if app.Due() || app.Online() {
		t.Fatal("reconnected after choosing offline")
	}
}

func TestGiveUp(t *testing.T) {
	app := testApp(t)
	hurry(t)
	app.library.met = true
	catalog.Server = "http://127.0.0.1:1"
	if err := app.Connect(t.Context()); !errors.Is(err, catalog.ErrUnreachable) {
		t.Fatal(err)
	}
	if app.Online() || app.Reconnecting() || app.Due() {
		t.Fatal("kept trying after giving up")
	}
}

func TestSwitch(t *testing.T) {
	one := testApp(t)
	ctx := t.Context()
	if err := one.Profile.SelectUser(ctx, "add", "sam"); err != nil {
		t.Fatal(err)
	}
	if _, err := one.Switch(ctx, "nobody"); err == nil {
		t.Fatal("opened a profile that does not exist")
	}
	two, err := one.Switch(ctx, "sam")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { two.Profile.Close() })
	if err = two.Profile.Bookmark(ctx, "backup", true); err != nil {
		t.Fatal(err)
	}
	if v, err := one.Activity(ctx); err != nil || v.Marks["backup"].Saved {
		t.Fatal("bookmark reached the other profile", err)
	}
	doc := catalog.Document{ID: 3, Slug: "noisy-telemetry", Question: "Fix it", Setup: "true", Check: "true", Solution: "true"}
	one.library.docs, one.library.online = []catalog.Document{doc}, true
	if !two.Online() || len(two.Questions()) != len(one.Questions()) {
		t.Fatal("profiles must share questions and the connection")
	}
}
