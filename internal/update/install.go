package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const (
	patience = 30 * time.Second
	largest  = 512 << 20
)

//go:embed release.pub
var published []byte

var (
	ErrDismissed = errors.New("update cancelled")
	Path         = located()
	trusted      = public(published)
	leftover     = regexp.MustCompile(`^localops(-app)?\.exe\.\d+\.old$`)
)

func public(raw []byte) ed25519.PublicKey {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil
	}
	key, _ := x509.ParsePKIXPublicKey(block.Bytes)
	public, _ := key.(ed25519.PublicKey)
	return public
}

func located() string {
	file, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(file); err == nil {
		return real
	}
	return file
}

func bundle() string {
	root, _, ok := strings.Cut(Path, ".app/Contents/MacOS/")
	if !ok {
		return ""
	}
	return root + ".app"
}

type meter struct {
	out         io.Writer
	done, total int64
	clock       *time.Timer
	report      func(int)
}

func (m *meter) Write(p []byte) (int, error) {
	m.clock.Reset(patience)
	before := m.done
	m.done += int64(len(p))
	if m.done > largest {
		return 0, errors.New("the download is too large")
	}
	if m.total > 0 && (before == 0 || before*100/m.total != m.done*100/m.total) {
		m.report(int(m.done * 100 / m.total))
	}
	return m.out.Write(p)
}

func fetch(ctx context.Context, link string, out io.Writer, report func(int)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	clock := time.AfterFunc(patience, cancel)
	defer clock.Stop()
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return err
	}
	r.Header.Set("User-Agent", "LocalOps")
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return errors.New("the download could not start. Check your internet connection")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("the download answered " + resp.Status)
	}
	if _, err = io.Copy(&meter{out, 0, resp.ContentLength, clock, report}, resp.Body); err != nil {
		return fmt.Errorf("the download stopped: %w", err)
	}
	return nil
}

func (o Offer) sum(ctx context.Context) ([]byte, error) {
	name := path.Base(o.Link)
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '_' || r == '-' })
	if len(parts) < 3 || parts[1] != o.Version {
		return nil, errors.New("the update is not the version it claims to be")
	}
	var list, seal bytes.Buffer
	from := strings.TrimSuffix(o.Link, name)
	for file, out := range map[string]*bytes.Buffer{"SHA256SUMS": &list, "SHA256SUMS.sig": &seal} {
		if err := fetch(ctx, from+file, out, func(int) {}); err != nil {
			return nil, err
		}
	}
	if len(trusted) != ed25519.PublicKeySize || !ed25519.Verify(trusted, list.Bytes(), seal.Bytes()) {
		return nil, errors.New("the update is not signed by LocalOps")
	}
	for line := range strings.Lines(list.String()) {
		if sum, file, _ := strings.Cut(strings.TrimSpace(line), "  "); file == name {
			return hex.DecodeString(sum)
		}
	}
	return nil, errors.New("the update is missing from its signed list")
}

func (o Offer) Download(ctx context.Context, report func(int)) (string, error) {
	want, err := o.sum(ctx)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "localops-update-")
	if err != nil {
		return "", err
	}
	name := filepath.Join(dir, path.Base(o.Link))
	file, err := os.Create(name)
	if err == nil {
		hash := sha256.New()
		err = fetch(ctx, o.Link, io.MultiWriter(file, hash), report)
		err = errors.Join(err, file.Close())
		if err == nil && !bytes.Equal(hash.Sum(nil), want) {
			err = errors.New("the download is damaged")
		}
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return name, nil
}

func (o Offer) Apply(file string) ([]string, error) {
	var err error
	switch {
	case strings.HasSuffix(file, ".deb"):
		return []string{"apt-get", "install", "-y", "-o", "DPkg::Lock::Timeout=60", file}, nil
	case strings.HasSuffix(file, ".pkg.tar.zst"):
		return []string{"pacman", "-U", "--noconfirm", file}, nil
	case runtime.GOOS == "darwin":
		err = replaceBundle(file)
	default:
		err = replacePrograms(file, o.terminal)
	}
	if errors.Is(err, fs.ErrPermission) {
		err = errors.New("your user can't change the folder LocalOps is in")
	}
	return nil, err
}

func replaceBundle(file string) error {
	app := bundle()
	if strings.Contains(app, "/AppTranslocation/") {
		return errors.New("move LocalOps to your Applications folder, open it from there and try again")
	}
	dir, err := os.MkdirTemp(filepath.Dir(app), ".localops-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if out, err := exec.Command("ditto", "-x", "-k", file, dir).CombinedOutput(); err != nil {
		return fmt.Errorf("the update could not be unpacked: %s", bytes.TrimSpace(out))
	}
	fresh := filepath.Join(dir, "LocalOps.app")
	if _, err = os.Stat(filepath.Join(fresh, "Contents", "MacOS", filepath.Base(Path))); err != nil {
		return err
	}
	return swap(map[string]string{app: fresh})
}

func replacePrograms(file string, terminal bool) error {
	z, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer z.Close()
	own, other := "localops-app.exe", "localops.exe"
	if terminal {
		own, other = other, own
	}
	targets := map[string]string{own: Path}
	if beside := filepath.Join(filepath.Dir(Path), other); beside != Path {
		if _, err = os.Stat(beside); err == nil {
			targets[other] = beside
		}
	}
	fresh := map[string]string{}
	for name, target := range targets {
		fresh[target] = target + ".new"
		defer os.Remove(target + ".new")
		if err = extract(z, name, target+".new"); err != nil {
			return err
		}
	}
	return swap(fresh)
}

func extract(z *zip.ReadCloser, name, target string) error {
	in, err := z.Open(name)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

func swap(fresh map[string]string) (err error) {
	old := fmt.Sprintf(".%d.old", time.Now().Unix())
	var moved []string
	defer func() {
		for _, target := range moved {
			if err == nil {
				os.RemoveAll(target + old)
				continue
			}
			os.RemoveAll(target)
			os.Rename(target+old, target)
		}
	}()
	for target, file := range fresh {
		if err = os.Rename(target, target+old); err != nil {
			return err
		}
		moved = append(moved, target)
		if err = os.Rename(file, target); err != nil {
			return err
		}
	}
	return nil
}

func tidy() {
	dir := filepath.Dir(Path)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if leftover.MatchString(e.Name()) {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

func Elevate(command []string) error {
	out, err := exec.Command("pkexec", command...).CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 126 {
		return ErrDismissed
	}
	if text := strings.TrimSpace(string(out)); err != nil && text != "" {
		return errors.New(text[strings.LastIndex(text, "\n")+1:])
	}
	return err
}

func Open() error {
	if app := bundle(); app != "" {
		return exec.Command("open", "-n", app).Run()
	}
	return exec.Command(Path, os.Args[1:]...).Start()
}
