package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
)

type EditHit struct {
	Path, Added, Session, Agent, Title string
	N                                  int
	TS                                 int64
}

func (s *Store) EditsOf(ctx context.Context, project, root, rel, abs string) ([]EditHit, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT e.path, e.added, s.uid, s.agent, s.title, m.n, m.ts
		FROM edits e JOIN messages m ON m.id = e.message_id JOIN sessions s ON s.id = m.session_id
		LEFT JOIN project_paths pp ON pp.host = s.host AND pp.path = s.root
		WHERE (e.path <> '' AND NOT m.failed AND (e.path = ?1 OR (pp.project_uid = ?2 AND (e.path = ?3 OR e.path LIKE ?4 ESCAPE '\'))))
			OR (e.path = '' AND instr(e.added, ?5) > 0 AND (pp.project_uid = ?2 OR instr(e.added, ?6) > 0))
		ORDER BY m.ts, m.id`, abs, project, rel, "%/"+escapeLike(rel), filepath.Base(rel), filepath.Base(root))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EditHit
	for rows.Next() {
		var h EditHit
		if err := rows.Scan(&h.Path, &h.Added, &h.Session, &h.Agent, &h.Title, &h.N, &h.TS); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *Store) CommitCall(ctx context.Context, project, root, rel, subject string, ts int64) (EditHit, error) {
	var h EditHit
	var id int64
	err := s.ro.QueryRowContext(ctx, `SELECT s.id, s.uid, s.agent, s.title, m.n, m.ts FROM messages m JOIN sessions s ON s.id = m.session_id
		LEFT JOIN project_paths pp ON pp.host = s.host AND pp.path = s.root
		WHERE m.ts BETWEEN ?1 - 900000 AND ?1 + 1000 AND m.role = 'tool' AND (m.input LIKE '%git%commit%' OR m.input LIKE '%ship.sh pr%')
			AND (m.done_ts = 0 OR m.done_ts >= ?1 - 1000) AND (pp.project_uid = ?2 OR instr(m.input, ?3) > 0)
		ORDER BY instr(m.input, ?4) > 0 DESC, m.ts DESC LIMIT 1`, ts, project, filepath.Base(root), subject).Scan(&id, &h.Session, &h.Agent, &h.Title, &h.N, &h.TS)
	if errors.Is(err, sql.ErrNoRows) {
		return h, ErrNotFound
	}
	if err != nil {
		return h, err
	}
	err = s.ro.QueryRowContext(ctx, `SELECT n, ts FROM messages WHERE session_id = ? AND n < ? AND role = 'tool' AND instr(input, ?) > 0 ORDER BY n DESC LIMIT 1`,
		id, h.N, filepath.Base(rel)).Scan(&h.N, &h.TS)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return h, err
}
