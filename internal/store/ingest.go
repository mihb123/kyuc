package store

import (
	"context"
	"database/sql"
	"errors"
	"unicode/utf8"

	"github.com/mihb123/kyuc/internal/textx"
)

const minEmbedRunes = 40

type FileState struct {
	Size, MTime, Offset int64
	State               string
}

type Session struct {
	ID                          int64
	UID, Agent, Host, Root, Cwd string
	Title, Model, Branch        string
	Child                       bool
	ParentUID, ParentKey        string
	StartedAt, UpdatedAt        int64
	Project                     string
	Messages                    int
	Archived                    bool
}

type Edit struct{ Path, Added string }

type Message struct {
	ID                              int64
	Key                             string
	N                               int
	Role, Text, Tool, Input, Output string
	Failed                          bool
	TS, DoneTS                      int64
	Edits                           []Edit
}

type Result struct {
	Key, Output string
	Failed      bool
	TS          int64
}

func (s *Store) Files(ctx context.Context) (map[string]FileState, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT path, size, mtime, offset, state FROM files`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]FileState{}
	for rows.Next() {
		var p string
		var f FileState
		if err := rows.Scan(&p, &f.Size, &f.MTime, &f.Offset, &f.State); err != nil {
			return nil, err
		}
		out[p] = f
	}
	return out, rows.Err()
}

func (s *Store) SaveFile(ctx context.Context, path string, f FileState) error {
	return s.tx(ctx, func(tx *sql.Tx) error { return saveFile(ctx, tx, path, f) })
}

func saveFile(ctx context.Context, tx *sql.Tx, path string, f FileState) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO files(path, size, mtime, offset, state) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET size = excluded.size, mtime = excluded.mtime, offset = excluded.offset, state = excluded.state`,
		path, f.Size, f.MTime, f.Offset, f.State)
	return err
}

func (s *Store) Apply(ctx context.Context, path string, f FileState, sess Session, remote string, msgs []Message, results []Result) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if len(msgs) > 0 || len(results) > 0 || sess.Title != "" {
			id, ok, err := upsertSession(ctx, tx, sess, remote, len(msgs) > 0)
			if err != nil {
				return err
			}
			if ok {
				if err := writeMessages(ctx, tx, id, msgs, results); err != nil {
					return err
				}
			}
		}
		if path == "" {
			return nil
		}
		return saveFile(ctx, tx, path, f)
	})
}

func upsertSession(ctx context.Context, tx *sql.Tx, v Session, remote string, create bool) (int64, bool, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM sessions WHERE uid = ?`, v.UID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		var dead int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM deleted_sessions WHERE uid = ?`, v.UID).Scan(&dead); err != nil || dead > 0 || !create {
			return 0, false, err
		}
		if err := ensurePath(ctx, tx, v.Host, v.Root, remote); err != nil {
			return 0, false, err
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO sessions(uid, agent, host, root, cwd, started_at) VALUES (?, ?, ?, ?, ?, ?) RETURNING id`,
			v.UID, v.Agent, v.Host, v.Root, v.Cwd, v.StartedAt).Scan(&id)
	}
	if err != nil {
		return 0, false, err
	}
	if v.Root != "" {
		if err := ensurePath(ctx, tx, v.Host, v.Root, remote); err != nil {
			return 0, false, err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE sessions SET root = CASE WHEN root = '' THEN ?10 ELSE root END, cwd = CASE WHEN cwd = '' THEN ?11 ELSE cwd END,
		title = coalesce(nullif(?2, ''), title), model = coalesce(nullif(?3, ''), model), branch = coalesce(nullif(?4, ''), branch),
		child = max(child, ?5), parent_uid = coalesce(nullif(?6, ''), parent_uid), parent_key = coalesce(nullif(?7, ''), parent_key),
		started_at = CASE WHEN ?8 > 0 AND (started_at = 0 OR ?8 < started_at) THEN ?8 ELSE started_at END, updated_at = max(updated_at, ?9)
		WHERE id = ?1`, id, v.Title, v.Model, v.Branch, v.Child, v.ParentUID, v.ParentKey, v.StartedAt, v.UpdatedAt, v.Root, v.Cwd)
	return id, true, err
}

func writeMessages(ctx context.Context, tx *sql.Tx, session int64, msgs []Message, results []Result) error {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT coalesce(max(n), 0) FROM messages WHERE session_id = ?`, session).Scan(&n); err != nil {
		return err
	}
	for _, m := range msgs {
		var id int64
		err := tx.QueryRowContext(ctx, `INSERT INTO messages(session_id, key, n, role, text, tool, input, output, failed, ts, done_ts) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(session_id, key) DO NOTHING RETURNING id`, session, m.Key, n+1, m.Role, m.Text, m.Tool, m.Input, m.Output, m.Failed, m.TS, m.DoneTS).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			if err := addShellEdits(ctx, tx, session, m); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		n++
		for _, e := range m.Edits {
			if _, err := tx.ExecContext(ctx, `INSERT INTO edits(message_id, path, added) VALUES (?, ?, ?)`, id, e.Path, e.Added); err != nil {
				return err
			}
		}
		text := m.Text
		if m.Tool != "" {
			text = m.Tool + " " + m.Input
		}
		if err := index(ctx, tx, "message_id", id, text, m.Tool == ""); err != nil {
			return err
		}
	}
	for _, r := range results {
		if _, err := tx.ExecContext(ctx, `UPDATE messages SET output = ?, failed = ?, done_ts = ? WHERE session_id = ? AND key = ?`, r.Output, r.Failed, r.TS, session, r.Key); err != nil {
			return err
		}
	}
	return nil
}

func addShellEdits(ctx context.Context, tx *sql.Tx, session int64, m Message) error {
	for _, e := range m.Edits {
		if e.Path != "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO edits(message_id, path, added) SELECT m.id, '', ?3 FROM messages m
			WHERE m.session_id = ?1 AND m.key = ?2 AND NOT EXISTS (SELECT 1 FROM edits e WHERE e.message_id = m.id AND e.path = '')`, session, m.Key, e.Added); err != nil {
			return err
		}
	}
	return nil
}

func index(ctx context.Context, tx *sql.Tx, owner string, id int64, text string, embed bool) error {
	for _, sp := range textx.Chunks(text) {
		part := text[sp.Start:sp.End]
		var chunk int64
		if err := tx.QueryRowContext(ctx, `INSERT INTO chunks(`+owner+`, start, stop, embed) VALUES (?, ?, ?, ?) RETURNING id`,
			id, sp.Start, sp.End, embed && utf8.RuneCountInString(part) >= minEmbedRunes).Scan(&chunk); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO chunks_fts(rowid, raw, folded) VALUES (?, ?, ?)`, chunk, textx.Lower(part), textx.Fold(part)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) LinkChildren(ctx context.Context, since int64) (int64, error) {
	var total int64
	err := s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			WITH c AS (
			  SELECT id, uid, agent, host, started_at, CASE agent WHEN 'codex' THEN '*codex*' WHEN 'agy' THEN '*agy*' ELSE '*claude*-p*' END AS pat
			  FROM sessions WHERE parent_uid = '' AND child = 0 AND agent <> 'git' AND started_at > ?1
			), hit AS MATERIALIZED (
			  SELECT c.id, (
			    SELECT m.id FROM messages m JOIN sessions p ON p.id = m.session_id
			    WHERE m.ts BETWEEN c.started_at - 1800000 AND c.started_at + 2000
			      AND m.role = 'tool' AND m.input GLOB c.pat AND p.host = c.host AND p.uid <> c.uid AND p.agent <> c.agent
			      AND (m.input GLOB '*codex exec*' OR m.input GLOB '*codex-[a-z]*.sh*' OR m.input GLOB '*agy-[a-z]*.sh*' OR m.input GLOB '*agy *-p*' OR m.input GLOB '*claude *-p*')
			      AND c.started_at <= CASE WHEN m.done_ts > 0 THEN max(m.done_ts, m.ts + 30000) ELSE m.ts + 1800000 END + 5000
			    ORDER BY m.ts DESC LIMIT 1) AS mid
			  FROM c
			)
			UPDATE sessions SET child = 1,
			  parent_uid = (SELECT p.uid FROM messages m JOIN sessions p ON p.id = m.session_id WHERE m.id = hit.mid),
			  parent_key = (SELECT m.key FROM messages m WHERE m.id = hit.mid)
			FROM hit WHERE hit.id = sessions.id AND hit.mid IS NOT NULL`, since)
		if err != nil {
			return err
		}
		if total, err = res.RowsAffected(); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE messages SET role = 'agent' WHERE role = 'user' AND session_id IN (SELECT id FROM sessions WHERE child = 1 AND updated_at > ?)`, since)
		return err
	})
	return total, err
}
