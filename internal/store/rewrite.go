package store

import (
	"context"
	"database/sql"
	"errors"
)

const rewriteBatch = 2000

func (s *Store) Rewrite(ctx context.Context, clean func(text, root string) string) (int, error) {
	total := 0
	for last := int64(0); ; {
		n, next, err := s.rewriteMessages(ctx, last, clean)
		total += n
		if err != nil {
			return total, err
		}
		if next == last {
			break
		}
		last = next
	}
	n, err := s.rewriteEdits(ctx, clean)
	if total+n > 0 {
		err = errors.Join(err, s.tx(ctx, func(tx *sql.Tx) error { return clearAccents(ctx, tx) }))
	}
	return total + n, err
}

func (s *Store) rewriteMessages(ctx context.Context, after int64, clean func(text, root string) string) (int, int64, error) {
	type row struct {
		id                        int64
		root, text, tool, in, out string
	}
	rows, err := s.ro.QueryContext(ctx, `SELECT m.id, s.root, m.text, m.tool, m.input, m.output FROM messages m JOIN sessions s ON s.id = m.session_id WHERE m.id > ? ORDER BY m.id LIMIT ?`, after, rewriteBatch)
	if err != nil {
		return 0, after, err
	}
	defer rows.Close()
	var dirty []row
	last := after
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.root, &r.text, &r.tool, &r.in, &r.out); err != nil {
			return 0, after, err
		}
		last = r.id
		t, i, o := clean(r.text, r.root), clean(r.in, r.root), clean(r.out, r.root)
		if t != r.text || i != r.in || o != r.out {
			r.text, r.in, r.out = t, i, o
			dirty = append(dirty, r)
		}
	}
	if err := rows.Err(); err != nil {
		return 0, after, err
	}
	return len(dirty), last, s.tx(ctx, func(tx *sql.Tx) error {
		for _, r := range dirty {
			if _, err := tx.ExecContext(ctx, `UPDATE messages SET text = ?, input = ?, output = ? WHERE id = ?`, r.text, r.in, r.out, r.id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM chunks WHERE message_id = ?`, r.id); err != nil {
				return err
			}
			text := r.text
			if r.tool != "" {
				text = r.tool + " " + r.in
			}
			if err := index(ctx, tx, "message_id", r.id, text, r.tool == ""); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) rewriteEdits(ctx context.Context, clean func(text, root string) string) (int, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT e.id, s.root, e.added FROM edits e JOIN messages m ON m.id = e.message_id JOIN sessions s ON s.id = m.session_id`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	dirty := map[int64]string{}
	for rows.Next() {
		var id int64
		var root, added string
		if err := rows.Scan(&id, &root, &added); err != nil {
			return 0, err
		}
		if c := clean(added, root); c != added {
			dirty[id] = c
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	return len(dirty), s.tx(ctx, func(tx *sql.Tx) error {
		for id, added := range dirty {
			if _, err := tx.ExecContext(ctx, `UPDATE edits SET added = ? WHERE id = ?`, added, id); err != nil {
				return err
			}
		}
		return nil
	})
}
