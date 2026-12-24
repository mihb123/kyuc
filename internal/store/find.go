package store

import (
	"context"
	"database/sql"
	"errors"
)

const findKey = "find_index"

type FindDoc struct {
	ID                       int64
	Text, Place, Role, Agent string
	Session                  string
	TS                       int64
	Exists                   bool
}

func (s *Store) FindStamp(ctx context.Context) (string, error) { return s.Meta(ctx, findKey) }

func (s *Store) RebuildFind(ctx context.Context, stamp string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM find_queue`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO find_queue(chunk_id) SELECT c.id FROM chunks c LEFT JOIN messages m ON m.id = c.message_id WHERE coalesce(m.role, '') <> 'tool' ORDER BY c.id DESC`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO meta(key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, findKey, stamp)
		return err
	})
}

func (s *Store) DropFind(ctx context.Context) error {
	var n int
	if err := s.ro.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM find_queue) + EXISTS (SELECT 1 FROM meta WHERE key = ?)`, findKey).Scan(&n); err != nil || n == 0 {
		return err
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM find_queue`)
		_, err2 := tx.ExecContext(ctx, `DELETE FROM meta WHERE key = ?`, findKey)
		return errors.Join(err, err2)
	})
}

func (s *Store) FindTodo(ctx context.Context, limit int) ([]FindDoc, int64, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT q.chunk_id, max(q.seq), c.id IS NOT NULL, CASE WHEN d.id IS NOT NULL THEN `+decisionText+` WHEN m.tool <> '' THEN m.tool || ' ' || m.input ELSE m.text END,
		c.start, c.stop, coalesce(s.host, d.host) || ':' || coalesce(s.root, d.root), coalesce(m.role, 'decision'), coalesce(s.agent, ''), coalesce(s.uid, ''),
		coalesce(m.ts, d.created_at)
		FROM (SELECT seq, chunk_id FROM find_queue ORDER BY seq LIMIT ?) q
		LEFT JOIN chunks c ON c.id = q.chunk_id
		LEFT JOIN messages m ON m.id = c.message_id
		LEFT JOIN decisions d ON d.id = c.decision_id
		LEFT JOIN sessions s ON s.id = m.session_id
		GROUP BY q.chunk_id`, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []FindDoc
	last := int64(0)
	for rows.Next() {
		var d FindDoc
		var seq int64
		var text, place, role, agent, session sql.NullString
		var start, stop, ts sql.NullInt64
		if err := rows.Scan(&d.ID, &seq, &d.Exists, &text, &start, &stop, &place, &role, &agent, &session, &ts); err != nil {
			return nil, 0, err
		}
		last = max(last, seq)
		if d.Exists {
			d.Text, d.Place, d.Role, d.Agent, d.Session, d.TS = cut(text.String, int(start.Int64), int(stop.Int64)), place.String, role.String, agent.String, session.String, ts.Int64
		}
		out = append(out, d)
	}
	return out, last, rows.Err()
}

func (s *Store) FindDone(ctx context.Context, last int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM find_queue WHERE seq <= ?`, last)
	return err
}

func (s *Store) Keep(ctx context.Context, chunks []int64, f Filter) ([]int64, error) {
	if len(chunks) == 0 {
		return nil, nil
	}
	args := make([]any, len(chunks))
	for i, id := range chunks {
		args[i] = id
	}
	w, more := f.where()
	rows, err := s.ro.QueryContext(ctx, `SELECT c.id`+hitFrom+`WHERE c.id IN (`+marks(len(chunks))+`)`+w, append(args, more...)...)
	ok, err := ids(rows, err)
	if err != nil {
		return nil, err
	}
	have := make(map[int64]bool, len(ok))
	for _, id := range ok {
		have[id] = true
	}
	var out []int64
	for _, id := range chunks {
		if have[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

func (s *Store) Places(ctx context.Context, project string) ([]string, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT host || ':' || path FROM project_paths WHERE project_uid = ?`, project)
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
