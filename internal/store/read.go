package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mihb123/kyuc/internal/textx"
)

const sessionCols = `s.id, s.uid, s.agent, s.host, s.root, s.cwd, s.title, s.model, s.branch, s.child, s.parent_uid, s.parent_key, s.started_at, s.updated_at,
	s.archived, coalesce(p.name, ''), (SELECT count(*) FROM messages m WHERE m.session_id = s.id)`

const sessionFrom = ` FROM sessions s LEFT JOIN project_paths pp ON pp.host = s.host AND pp.path = s.root LEFT JOIN projects p ON p.uid = pp.project_uid `

func (s *Store) sessions(ctx context.Context, tail string, args ...any) ([]Session, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT `+sessionCols+sessionFrom+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var v Session
		if err := rows.Scan(&v.ID, &v.UID, &v.Agent, &v.Host, &v.Root, &v.Cwd, &v.Title, &v.Model, &v.Branch, &v.Child, &v.ParentUID, &v.ParentKey, &v.StartedAt, &v.UpdatedAt, &v.Archived, &v.Project, &v.Messages); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) Sessions(ctx context.Context, f Filter, children bool, limit int) ([]Session, error) {
	w, args := sessionWhere(f, children)
	return s.sessions(ctx, w+" ORDER BY s.updated_at DESC LIMIT ?", append(args, limit)...)
}

func (s *Store) SessionPage(ctx context.Context, f Filter, limit, offset int) ([]Session, int, error) {
	w, args := sessionWhere(f, false)
	var total int
	if err := s.ro.QueryRowContext(ctx, `SELECT count(*)`+sessionFrom+w, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	l, err := s.sessions(ctx, w+" ORDER BY s.updated_at DESC, s.id LIMIT ? OFFSET ?", append(args, limit, offset)...)
	return l, total, err
}

func sessionWhere(f Filter, children bool) (string, []any) {
	w, args := "WHERE s.archived = ?", []any{f.Archived}
	if f.ProjectUID != "" {
		w, args = w+" AND pp.project_uid = ?", append(args, f.ProjectUID)
	}
	if f.Agent != "" {
		w, args = w+" AND s.agent = ?", append(args, f.Agent)
	}
	if f.From > 0 {
		w, args = w+" AND s.updated_at >= ?", append(args, f.From)
	}
	if f.To > 0 {
		w, args = w+" AND s.started_at < ?", append(args, f.To)
	}
	if !children {
		w += " AND s.child = 0"
	}
	if f.Title != "" {
		w, args = w+" AND instr(fold(s.title), ?) > 0", append(args, textx.Fold(f.Title))
	}
	return w, args
}

func (s *Store) Session(ctx context.Context, ref string) (Session, error) {
	l, err := s.sessions(ctx, "WHERE s.uid = ?", ref)
	if err == nil && len(l) == 0 {
		q := escapeLike(ref) + "%"
		l, err = s.sessions(ctx, `WHERE (s.uid LIKE ?1 ESCAPE '\' OR s.uid LIKE s.agent || ':' || ?1 ESCAPE '\') ORDER BY s.child, s.updated_at DESC LIMIT 5`, q)
		if len(l) > 1 && !l[0].Child && l[1].Child && strings.HasPrefix(l[1].UID, l[0].UID) {
			l = l[:1]
		}
	}
	if err != nil {
		return Session{}, err
	}
	switch len(l) {
	case 0:
		return Session{}, fmt.Errorf("phiên %q: %w", ref, ErrNotFound)
	case 1:
		return l[0], nil
	}
	return Session{}, fmt.Errorf("%q khớp nhiều phiên, ví dụ %s và %s", ref, l[0].UID, l[1].UID)
}

func (s *Store) Children(ctx context.Context, uid string) ([]Session, error) {
	return s.sessions(ctx, "WHERE s.parent_uid = ? ORDER BY s.started_at", uid)
}

func (s *Store) Messages(ctx context.Context, session int64, from, to int, tools bool) ([]Message, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT id, key, n, role, text, tool, input, output, failed, ts, done_ts FROM messages
		WHERE session_id = ? AND n >= ? AND (? = 0 OR n <= ?) AND (? OR role <> 'tool') ORDER BY n`, session, from, to, to, tools)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Key, &m.N, &m.Role, &m.Text, &m.Tool, &m.Input, &m.Output, &m.Failed, &m.TS, &m.DoneTS); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) MessageN(ctx context.Context, session int64, key string) (int, error) {
	var n int
	err := s.ro.QueryRowContext(ctx, `SELECT n FROM messages WHERE session_id = ? AND key = ?`, session, key).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return n, err
}

func (s *Store) EditedFiles(ctx context.Context, session int64, from, to int) ([]string, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT e.path FROM edits e JOIN messages m ON m.id = e.message_id WHERE m.session_id = ? AND m.n >= ? AND (? = 0 OR m.n <= ?) GROUP BY e.path ORDER BY min(m.n)`, session, from, to, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type EditHit struct {
	Added, Session, Agent, Title string
	N                            int
	TS                           int64
	Ask                          string
	AskN                         int
}

func (s *Store) EditsOf(ctx context.Context, project, rel, abs string) ([]EditHit, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT e.added, s.uid, s.agent, s.title, m.n, m.ts, coalesce(q.text, ''), coalesce(q.n, 0)
		FROM edits e JOIN messages m ON m.id = e.message_id JOIN sessions s ON s.id = m.session_id
		LEFT JOIN project_paths pp ON pp.host = s.host AND pp.path = s.root
		LEFT JOIN messages q ON q.id = (SELECT x.id FROM messages x WHERE x.session_id = s.id AND x.n < m.n AND x.role IN ('user', 'agent') ORDER BY x.n DESC LIMIT 1)
		WHERE (e.path = ? AND pp.project_uid = ?) OR e.path = ? ORDER BY m.ts DESC`, rel, project, abs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EditHit
	for rows.Next() {
		var h EditHit
		if err := rows.Scan(&h.Added, &h.Session, &h.Agent, &h.Title, &h.N, &h.TS, &h.Ask, &h.AskN); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *Store) SessionAt(ctx context.Context, project string, ts int64) (EditHit, error) {
	var h EditHit
	err := s.ro.QueryRowContext(ctx, `SELECT s.uid, s.agent, s.title, m.n, m.ts FROM messages m JOIN sessions s ON s.id = m.session_id
		JOIN project_paths pp ON pp.host = s.host AND pp.path = s.root
		WHERE pp.project_uid = ? AND m.role = 'tool' AND (m.input LIKE '%git%commit%' OR m.input LIKE '%ship.sh pr%') AND m.ts BETWEEN ? AND ? ORDER BY m.ts DESC LIMIT 1`,
		project, ts-900_000, ts+5_000).Scan(&h.Session, &h.Agent, &h.Title, &h.N, &h.TS)
	if errors.Is(err, sql.ErrNoRows) {
		return h, ErrNotFound
	}
	return h, err
}

func (s *Store) DeleteSession(ctx context.Context, uid string) error {
	return s.deleteWhere(ctx, "uid = ?1 OR parent_uid = ?1", uid)
}

func (s *Store) SetArchived(ctx context.Context, uid string, archived bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET archived = ?1 WHERE uid = ?2 OR parent_uid = ?2`, archived, uid)
	return err
}

func (s *Store) OlderThan(ctx context.Context, before int64) (int, error) {
	var n int
	err := s.ro.QueryRowContext(ctx, `SELECT count(*) FROM sessions WHERE updated_at < ? AND updated_at > 0`, before).Scan(&n)
	return n, err
}

func (s *Store) Prune(ctx context.Context, before int64) error {
	return s.deleteWhere(ctx, "updated_at < ?1 AND updated_at > 0", before)
}

func (s *Store) deleteWhere(ctx context.Context, cond string, arg any) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := clearAccents(ctx, tx); err != nil {
			return err
		}
		for _, q := range []string{
			`INSERT OR REPLACE INTO deleted_sessions(uid, deleted_at) SELECT uid, unixepoch() * 1000 FROM sessions WHERE ` + cond,
			`DELETE FROM chunks WHERE message_id IN (SELECT m.id FROM messages m JOIN sessions s ON s.id = m.session_id WHERE ` + strings.NewReplacer("parent_uid", "s.parent_uid", "uid", "s.uid", "updated_at", "s.updated_at").Replace(cond) + `)`,
			`DELETE FROM sessions WHERE ` + cond,
		} {
			if _, err := tx.ExecContext(ctx, q, arg); err != nil {
				return err
			}
		}
		return nil
	})
}
