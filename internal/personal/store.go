package personal

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"localops/internal/lab"
)

//go:embed schema.sql
var schema string

//go:embed commands.sql
var commandsTable string

type Store struct {
	*sql.DB
	ID                int64
	Name, Owner, Path string
}

var validUser = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

func Dir() (string, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local/state")
	}
	return filepath.Abs(filepath.Join(base, "localops"))
}

func Open(ctx context.Context, name string) (*Store, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "personal.sqlite3")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = file.Close(); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", address(path))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{DB: db, Path: path}
	if err = s.initialize(ctx, dir); err != nil {
		db.Close()
		return nil, err
	}
	row := db.QueryRowContext(ctx, `SELECT id,name,owner FROM users WHERE id=CASE WHEN ?='' THEN
 (SELECT active_user FROM settings) ELSE (SELECT id FROM users WHERE name=?) END`, name, name)
	if err = row.Scan(&s.ID, &s.Name, &s.Owner); err != nil {
		db.Close()
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("unknown profile %q in LOCALOPS_USER", name)
		}
		return nil, err
	}
	return s, nil
}

func address(path string) string {
	path = strings.ReplaceAll(path, string(filepath.Separator), "/")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate"}
	return uri.String()
}

func (s *Store) Version(ctx context.Context) (int64, error) {
	var version int64
	err := s.QueryRowContext(ctx, "PRAGMA data_version").Scan(&version)
	return version, err
}

func (s *Store) initialize(ctx context.Context, dir string) error {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err = tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version < 0 || version > 2 {
		return fmt.Errorf("unsupported personal database version %d", version)
	}
	if _, err = tx.ExecContext(ctx, commandsTable); err != nil {
		return err
	}
	if version == 2 {
		return tx.Commit()
	}
	account, err := user.Current()
	if err != nil {
		return err
	}
	account.Username = account.Username[strings.LastIndex(account.Username, `\`)+1:]
	if account.Username == "" {
		return errors.New("cannot determine current username")
	}
	if version == 1 {
		// Keep both profiles if the learner already created a profile with this name.
		if _, err = tx.ExecContext(ctx, `UPDATE users SET name=? WHERE id=1
   AND NOT EXISTS(SELECT 1 FROM users WHERE name=? AND id<>1)`, account.Username, account.Username); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE settings SET active_user=(SELECT id FROM users WHERE name=?) WHERE active_user=1`, account.Username); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "PRAGMA user_version=2"); err != nil {
			return err
		}
		return tx.Commit()
	}
	if _, err = tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO users(id,name,created_ms) VALUES(1,?,?)", account.Username, time.Now().UnixMilli()); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO settings VALUES(1,1)"); err != nil {
		return err
	}

	// Legacy markers contain no submission timestamp or duration.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !lab.ValidID.MatchString(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Size() == 0 {
			if _, err = tx.ExecContext(ctx, "INSERT INTO completions(user_id,lab) VALUES(1,?)", entry.Name()); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) SelectUser(ctx context.Context, action, name string) error {
	switch action {
	case "add":
		if !validUser.MatchString(name) {
			return errors.New("use 1–64 letters, digits, dots, underscores or hyphens starting with a letter or digit")
		}
		r, err := s.ExecContext(ctx, "INSERT INTO users(name,created_ms) VALUES(?,?) ON CONFLICT(name) DO NOTHING", name, time.Now().UnixMilli())
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return fmt.Errorf("profile %q already exists", name)
		}
	case "use", "switch":
		r, err := s.ExecContext(ctx, "UPDATE settings SET active_user=(SELECT id FROM users WHERE name=?) WHERE EXISTS(SELECT 1 FROM users WHERE name=?)", name, name)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return fmt.Errorf("unknown profile %q", name)
		}
	default:
		return errors.New("unknown profile action")
	}
	return nil
}

type Mark struct{ Passed, Saved bool }

func (m Mark) String() string {
	text := "[ ]"
	if m.Passed {
		text = "[x]"
	}
	if m.Saved {
		text += " *"
	}
	return text
}

func (s *Store) Marks(ctx context.Context) (map[string]Mark, error) {
	rows, err := s.QueryContext(ctx, `SELECT lab,MAX(done),MAX(star) FROM (
 SELECT lab,1 done,0 star FROM completions WHERE user_id=?
 UNION ALL SELECT lab,0,1 FROM bookmarks WHERE user_id=?
 ) GROUP BY lab`, s.ID, s.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	marks := map[string]Mark{}
	for rows.Next() {
		var key string
		var mark Mark
		if err = rows.Scan(&key, &mark.Passed, &mark.Saved); err != nil {
			return nil, err
		}
		marks[key] = mark
	}
	return marks, rows.Err()
}

func (s *Store) BeginLab(ctx context.Context, id, key, mode string, started time.Time) error {
	_, err := s.ExecContext(ctx, `INSERT INTO sessions(user_id,lab,container_id,started_ms,mode)
 VALUES(?,?,?,?,?)`, s.ID, key, id, started.UnixMilli(), mode)
	return err
}

func (s *Store) OpenLabs(ctx context.Context) (map[string]time.Time, error) {
	rows, err := s.QueryContext(ctx, "SELECT container_id,started_ms FROM sessions WHERE user_id=? AND ended_ms IS NULL", s.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	open := map[string]time.Time{}
	for rows.Next() {
		var id string
		var at int64
		if err = rows.Scan(&id, &at); err != nil {
			return nil, err
		}
		open[id] = time.UnixMilli(at)
	}
	return open, rows.Err()
}

func (s *Store) EndLab(ctx context.Context, id string) error {
	_, err := s.ExecContext(ctx, `UPDATE sessions SET ended_ms=? WHERE user_id=? AND container_id=? AND ended_ms IS NULL`, time.Now().UnixMilli(), s.ID, id)
	return err
}

func (s *Store) Submit(ctx context.Context, id string, at time.Time, passed bool, commands string) (time.Duration, error) {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var session, start int64
	var key string
	err = tx.QueryRowContext(ctx, `SELECT id,lab,started_ms FROM sessions WHERE container_id=? AND user_id=? AND ended_ms IS NULL`, id, s.ID).Scan(&session, &key, &start)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.New("no open session for this profile")
	}
	if err != nil {
		return 0, err
	}
	elapsed := max(int64(0), at.UnixMilli()-start)
	if _, err = tx.ExecContext(ctx, `INSERT INTO attempts(session_id,submitted_ms,elapsed_ms,passed) VALUES(?,?,?,?)`, session, at.UnixMilli(), elapsed, passed); err != nil {
		return 0, err
	}
	if passed {
		if _, err = tx.ExecContext(ctx, `INSERT INTO completions(user_id,lab,first_pass_ms) VALUES(?,?,?) ON CONFLICT DO NOTHING`, s.ID, key, at.UnixMilli()); err != nil {
			return 0, err
		}
	}
	if commands != "" {
		if _, err = tx.ExecContext(ctx, `INSERT INTO commands VALUES(?,?) ON CONFLICT DO UPDATE SET body=excluded.body`, session, commands); err != nil {
			return 0, err
		}
	}
	return time.Duration(elapsed) * time.Millisecond, tx.Commit()
}
