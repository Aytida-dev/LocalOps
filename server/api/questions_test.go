package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func ask(method, tag string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/api/questions", nil)
	if tag != "" {
		r.Header.Set("If-None-Match", tag)
	}
	w := httptest.NewRecorder()
	Questions(w, r)
	return w
}

func TestQuestions(t *testing.T) {
	store.data, store.at = []byte(`{"questions":[{"_id":1}]}`), time.Now()
	defer func() { store.data = nil }()
	full := ask(http.MethodGet, "")
	if full.Code != http.StatusOK || full.Body.String() != string(store.data) || !strings.Contains(full.Header().Get("Cache-Control"), "s-maxage=60") {
		t.Fatal(full.Code, full.Header(), full.Body)
	}
	if head := ask(http.MethodHead, ""); head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatal(head.Code, head.Body)
	}
	tag := full.Header().Get("ETag")
	if same := ask(http.MethodGet, tag); tag == "" || same.Code != http.StatusNotModified || same.Body.Len() != 0 {
		t.Fatal(tag, same.Code, same.Body)
	}
	store.data = []byte(`{"questions":[{"_id":2}]}`)
	if changed := ask(http.MethodGet, tag); changed.Code != http.StatusOK || changed.Header().Get("ETag") == tag {
		t.Fatal("a changed list kept its tag")
	}
	if post := ask(http.MethodPost, ""); post.Code != http.StatusMethodNotAllowed {
		t.Fatal(post.Code)
	}
}

func TestUnavailable(t *testing.T) {
	for _, uri := range []string{"", "mongodb+srv://user:topsecret@", "mongodb://user:topsecret@127.0.0.1:1/?serverSelectionTimeoutMS=50"} {
		store.questions, store.data = nil, nil
		t.Setenv("MONGODB_URI", uri)
		w := ask(http.MethodGet, "")
		if w.Code != http.StatusServiceUnavailable || w.Header().Get("Cache-Control") != "" || strings.Contains(w.Body.String(), "topsecret") {
			t.Fatal(uri, w.Code, w.Header(), w.Body)
		}
	}
	store.questions = nil
}
