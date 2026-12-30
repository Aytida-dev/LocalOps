package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"time"
)

var Server = "https://localops-bk.vercel.app/api/questions"

var (
	ErrNotFound    = errors.New("unknown question")
	ErrUnreachable = errors.New("cannot reach the questions. Check your internet connection")
)

var calm, worried = time.Minute, 10 * time.Second

var web = http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 5 || !private(r.URL) {
			return errors.New("unsafe redirect")
		}
		return nil
	},
}

var remote struct {
	sync.Mutex
	tag         string
	docs        []Document
	broken      []string
	asked       time.Time
	alive, busy bool
}

func private(u *url.URL) bool {
	ip := net.ParseIP(u.Hostname())
	return u.Host != "" && (u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()))
}

func Alive() bool {
	remote.Lock()
	defer remote.Unlock()
	wait := worried
	if remote.alive {
		wait = calm
	}
	if !remote.asked.IsZero() && !remote.busy && time.Since(remote.asked) > wait {
		remote.busy = true
		go knock(Server)
	}
	return remote.alive
}

func knock(address string) {
	resp, err := ask(context.Background(), http.MethodHead, address, "")
	if err == nil {
		resp.Body.Close()
	}
	remote.Lock()
	remote.busy = false
	remote.Unlock()
}

func ask(ctx context.Context, method, address, tag string) (*http.Response, error) {
	u, err := url.Parse(address)
	if err != nil || !private(u) {
		return nil, fmt.Errorf("the question server needs an https:// address, not %q", address)
	}
	r, err := http.NewRequestWithContext(ctx, method, address, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "LocalOps")
	if tag != "" {
		r.Header.Set("If-None-Match", tag)
	}
	resp, err := web.Do(r)
	if errors.Is(ctx.Err(), context.Canceled) {
		if err == nil {
			resp.Body.Close()
		}
		return nil, ctx.Err()
	}
	if err == nil && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotModified {
		resp.Body.Close()
		err = fmt.Errorf("status %d", resp.StatusCode)
	}
	remote.Lock()
	defer remote.Unlock()
	remote.asked, remote.alive = time.Now(), err == nil
	if err != nil {
		return nil, ErrUnreachable
	}
	return resp, nil
}

func Load(ctx context.Context) ([]Document, []string, error) {
	remote.Lock()
	tag, docs, broken := remote.tag, remote.docs, remote.broken
	remote.Unlock()
	resp, err := ask(ctx, http.MethodGet, Server, tag)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return docs, broken, nil
	}
	var body struct {
		Questions []json.RawMessage `json:"questions"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&body); err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil, nil, ctx.Err()
		}
		remote.Lock()
		defer remote.Unlock()
		remote.alive = false
		return nil, nil, ErrUnreachable
	}
	docs, broken = nil, nil
	for _, row := range body.Questions {
		var d Document
		if err := json.Unmarshal(row, &d); err != nil || !d.usable() {
			broken = append(broken, strconv.Itoa(d.ID))
			continue
		}
		docs = append(docs, d)
	}
	remote.Lock()
	defer remote.Unlock()
	remote.tag, remote.docs, remote.broken = resp.Header.Get("ETag"), docs, broken
	return docs, broken, nil
}

func List(ctx context.Context) ([]Document, error) {
	docs, _, err := Load(ctx)
	if err == nil && len(docs) == 0 {
		err = errors.New("there are no usable questions")
	}
	return docs, err
}

func Lookup(ctx context.Context, ref string) (Document, error) {
	docs, broken, err := Load(ctx)
	if err != nil {
		return Document{}, err
	}
	for _, d := range docs {
		if d.Slug == ref || strconv.Itoa(d.ID) == ref {
			return d, nil
		}
	}
	if slices.Contains(broken, ref) {
		return Document{}, fmt.Errorf("question %q is incomplete", ref)
	}
	return Document{}, fmt.Errorf("%w %q", ErrNotFound, ref)
}
