package update

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("LOCALOPS_TEST_WAIT") != "" {
		fmt.Println("waiting")
		io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func place(t *testing.T, path string) {
	t.Helper()
	before := Path
	Path = path
	t.Cleanup(func() { Path = before })
}

func busy(t *testing.T, path string) func() {
	t.Helper()
	self, err := os.ReadFile(os.Args[0])
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0755)
	}
	if err == nil {
		err = os.WriteFile(path, self, 0755)
	}
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path)
	cmd.Env = append(os.Environ(), "LOCALOPS_TEST_WAIT=1")
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err = io.ReadFull(out, make([]byte, 7)); err != nil {
		t.Fatal(err)
	}
	return func() {
		in.Close()
		if err := cmd.Wait(); err != nil {
			t.Error("the running copy did not survive the update", err)
		}
	}
}

func pack(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var raw bytes.Buffer
	z := zip.NewWriter(&raw)
	for name, body := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, body)
	}
	z.Close()
	return raw.Bytes()
}

func read(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestDownload(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(nil)
	_, stranger, _ := ed25519.GenerateKey(nil)
	before := trusted
	trusted = public
	defer func() { trusted = before }()
	if len(before) != ed25519.PublicKeySize {
		t.Fatal("the built-in key is broken")
	}
	const name = "localops_1.10.0_windows_amd64.zip"
	good := bytes.Repeat([]byte("update"), 100_000)
	var files map[string][]byte
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[filepath.Base(r.URL.Path)]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(body)))
		w.Write(body)
	}))
	defer s.Close()
	release := func(key ed25519.PrivateKey, listed string, body []byte) map[string][]byte {
		list := fmt.Appendf(nil, "%x  other.zip\n%x  %s\n", sha256.Sum256(nil), sha256.Sum256(good), listed)
		return map[string][]byte{"SHA256SUMS": list, "SHA256SUMS.sig": ed25519.Sign(key, list), name: body}
	}
	offer := Offer{Version: "1.10.0", Link: s.URL + "/v1.10.0/" + name}

	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("TMP", os.Getenv("TMPDIR"))
	files = release(private, name, good)
	last := 0
	file, err := offer.Download(t.Context(), func(n int) {
		if n < last || n > 100 {
			t.Error("progress went from", last, "to", n)
		}
		last = n
	})
	if err != nil || last != 100 || read(t, file) != string(good) || filepath.Base(file) != name {
		t.Fatal(file, last, err)
	}
	os.RemoveAll(filepath.Dir(file))

	old := offer
	old.Version = "9.9.9"
	unsigned := release(private, name, good)
	delete(unsigned, "SHA256SUMS.sig")
	for why, c := range map[string]struct {
		offer Offer
		files map[string][]byte
	}{
		"not signed by LocalOps": {offer, release(stranger, name, good)},
		"damaged":                {offer, release(private, name, append([]byte("x"), good...))},
		"missing from":           {offer, release(private, "else.zip", good)},
		"not the version":        {old, release(private, name, good)},
		"404":                    {offer, unsigned},
	} {
		files = c.files
		if file, err := c.offer.Download(t.Context(), func(int) {}); err == nil || file != "" || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %q %v", why, file, err)
		}
	}
	if left, _ := os.ReadDir(os.Getenv("TMPDIR")); len(left) != 0 {
		t.Error("left files behind", left)
	}
}

func TestReplacePrograms(t *testing.T) {
	dir := t.TempDir()
	app, terminal := filepath.Join(dir, "localops-app.exe"), filepath.Join(dir, "localops.exe")
	place(t, terminal)
	finish := busy(t, terminal)
	os.WriteFile(app, []byte("old app"), 0755)
	file := filepath.Join(t.TempDir(), "localops_1.0.0_windows_amd64.zip")
	os.WriteFile(file, pack(t, map[string]string{"localops-app.exe": "new app", "localops.exe": "new terminal", "LICENSE.txt": "x"}), 0644)
	if err := replacePrograms(file, true); err != nil {
		t.Fatal(err)
	}
	if read(t, app) != "new app" || read(t, terminal) != "new terminal" {
		t.Fatal("the programs were not replaced")
	}
	finish()
	tidy()
	if left, _ := os.ReadDir(dir); len(left) != 2 {
		t.Fatal("old files stayed", left)
	}

	os.WriteFile(file, pack(t, map[string]string{"localops.exe": "newer terminal"}), 0644)
	if err := replacePrograms(file, true); err == nil {
		t.Fatal("installed half an update")
	}
	if err := swap(map[string]string{app: filepath.Join(dir, "nothing")}); err == nil {
		t.Fatal("swapped in a missing file")
	}
	if left, _ := os.ReadDir(dir); len(left) != 2 || read(t, app) != "new app" || read(t, terminal) != "new terminal" {
		t.Fatal("a failed update changed the programs", left)
	}
}

func TestApply(t *testing.T) {
	for file, want := range map[string]string{
		"/tmp/x/localops_1.0.0_amd64.deb":            "apt-get install -y -o DPkg::Lock::Timeout=60 /tmp/x/localops_1.0.0_amd64.deb",
		"/tmp/x/localops-1.0.0-1-x86_64.pkg.tar.zst": "pacman -U --noconfirm /tmp/x/localops-1.0.0-1-x86_64.pkg.tar.zst",
	} {
		if got, err := (Offer{}).Apply(file); err != nil || strings.Join(got, " ") != want {
			t.Error(got, err)
		}
	}
}

func TestPackage(t *testing.T) {
	file := os.Getenv("LOCALOPS_TEST_PACKAGE")
	if file == "" {
		t.Skip("set LOCALOPS_TEST_PACKAGE to a Windows or Mac package")
	}
	dir := t.TempDir()
	app, terminal := filepath.Join(dir, "localops-app.exe"), filepath.Join(dir, "localops.exe")
	if runtime.GOOS == "darwin" {
		inside := filepath.Join(dir, "LocalOps.app", "Contents", "MacOS")
		app, terminal = filepath.Join(inside, "localops-app"), filepath.Join(inside, "localops")
	}
	place(t, app)
	defer busy(t, app)()
	os.WriteFile(terminal, []byte("old"), 0755)
	if command, err := (Offer{}).Apply(file); err != nil || command != nil {
		t.Fatal(command, err)
	}
	if out, _ := exec.Command(terminal, "x").CombinedOutput(); !strings.Contains(string(out), "there are no commands") {
		t.Fatalf("the new terminal app did not run: %s", out)
	}
	if read(t, app) == read(t, os.Args[0]) {
		t.Fatal("the desktop app was not replaced")
	}
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("codesign", "--verify", "--deep", "--strict", bundle()).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
}
