package personal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Attempt struct {
	Lab       string
	Session   int64
	Submitted time.Time
	Elapsed   time.Duration
	Passed    bool
}

func (s *Store) History(ctx context.Context, lab string) ([]Attempt, error) {
	rows, err := s.QueryContext(ctx, `SELECT lab,session_id,submitted_ms,elapsed_ms,passed FROM history
 WHERE user_id=? AND (?='' OR lab=?) ORDER BY submitted_ms DESC,id DESC`, s.ID, lab, lab)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var attempts []Attempt
	for rows.Next() {
		var a Attempt
		var at, ms int64
		if err = rows.Scan(&a.Lab, &a.Session, &at, &ms, &a.Passed); err != nil {
			return nil, err
		}
		a.Submitted = time.UnixMilli(at)
		a.Elapsed = time.Duration(ms) * time.Millisecond
		attempts = append(attempts, a)
	}
	return attempts, rows.Err()
}

type Review struct {
	Elapsed  time.Duration
	Failed   int
	Commands string
}

func (s *Store) Review(ctx context.Context, lab string, session int64) (Review, error) {
	var r Review
	var ms int64
	err := s.QueryRowContext(ctx, `SELECT MIN(CASE WHEN passed THEN elapsed_ms END),SUM(NOT passed),
 COALESCE((SELECT body FROM commands WHERE session_id=history.session_id),'')
 FROM history WHERE user_id=? AND lab=? GROUP BY session_id HAVING MAX(passed)
 ORDER BY session_id=? DESC,session_id DESC LIMIT 1`, s.ID, lab, session).Scan(&ms, &r.Failed, &r.Commands)
	if errors.Is(err, sql.ErrNoRows) {
		return r, nil
	}
	r.Elapsed = time.Duration(ms) * time.Millisecond
	return r, err
}

func (s *Store) Bookmark(ctx context.Context, lab string, add bool) error {
	if add {
		_, err := s.ExecContext(ctx, "INSERT INTO bookmarks VALUES(?,?,?) ON CONFLICT DO NOTHING", s.ID, lab, time.Now().UnixMilli())
		return err
	}
	_, err := s.ExecContext(ctx, "DELETE FROM bookmarks WHERE user_id=? AND lab=?", s.ID, lab)
	return err
}

func (s *Store) SaveNote(ctx context.Context, lab string, id int64, body string) (int64, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return 0, errors.New("note cannot be empty")
	}
	now := time.Now().UnixMilli()
	var err error
	if id == 0 {
		err = s.QueryRowContext(ctx, "INSERT INTO notes(user_id,lab,body,created_ms,updated_ms) VALUES(?,?,?,?,?) RETURNING id", s.ID, lab, body, now, now).Scan(&id)
	} else {
		err = s.QueryRowContext(ctx, "UPDATE notes SET body=?,updated_ms=? WHERE user_id=? AND id=? RETURNING id", body, now, s.ID, id).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("note not found for %s", s.Name)
		}
	}
	return id, err
}

func (s *Store) RemoveNote(ctx context.Context, id int64) error {
	r, err := s.ExecContext(ctx, "DELETE FROM notes WHERE user_id=? AND id=?", s.ID, id)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return fmt.Errorf("note %d not found for %s", id, s.Name)
	}
	return nil
}

type Profile struct {
	Name    string
	Default bool
}

func (s *Store) Profiles(ctx context.Context) ([]Profile, error) {
	rows, err := s.QueryContext(ctx, `SELECT name,users.id=active_user FROM users CROSS JOIN settings ORDER BY users.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var profiles []Profile
	for rows.Next() {
		var p Profile
		if err = rows.Scan(&p.Name, &p.Default); err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return profiles, rows.Err()
}

type Entry struct {
	ID        int64
	Lab, Body string
	Updated   time.Time
}

func (s *Store) Entries(ctx context.Context, kind, lab string) ([]Entry, error) {
	var rows *sql.Rows
	var err error
	switch kind {
	case "bookmarks":
		rows, err = s.QueryContext(ctx, `SELECT 0,lab,created_ms,'' FROM bookmarks
  WHERE user_id=? ORDER BY created_ms DESC,lab`, s.ID)
	case "notes":
		rows, err = s.QueryContext(ctx, `SELECT id,lab,updated_ms,body FROM notes
  WHERE user_id=? AND (?='' OR lab=?) ORDER BY updated_ms DESC,id DESC`, s.ID, lab, lab)
	default:
		return nil, fmt.Errorf("unknown entry type %q", kind)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []Entry
	for rows.Next() {
		var e Entry
		var at int64
		if err = rows.Scan(&e.ID, &e.Lab, &at, &e.Body); err != nil {
			return nil, err
		}
		e.Updated = time.UnixMilli(at)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
