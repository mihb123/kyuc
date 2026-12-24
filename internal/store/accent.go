package store

import (
	"context"
	"database/sql"

	"github.com/mihb123/kyuc/internal/accent"
	"github.com/mihb123/kyuc/internal/textx"
)

const (
	accentKey   = "accent_messages"
	modelKey    = "embed_model"
	accentForms = 8
)

func (s *Store) LearnAccents(ctx context.Context) (bool, error) {
	var now int
	var old sql.NullInt64
	if err := s.ro.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM messages), (SELECT CAST(value AS INTEGER) FROM meta WHERE key = ?)`, accentKey).Scan(&now, &old); err != nil {
		return false, err
	}
	if now == 0 || old.Valid && now < int(old.Int64)+max(500, int(old.Int64)/20) {
		return false, nil
	}
	st, err := s.accentStats(ctx)
	if err != nil {
		return false, err
	}
	return true, s.tx(ctx, func(tx *sql.Tx) error {
		if err := clearAccents(ctx, tx); err != nil {
			return err
		}
		for w, n := range st.Words {
			if _, err := tx.ExecContext(ctx, `INSERT INTO accent_words(plain, word, n) VALUES (?, ?, ?)`, textx.Fold(w), w, n); err != nil {
				return err
			}
		}
		for p, n := range st.Pairs {
			if _, err := tx.ExecContext(ctx, `INSERT INTO accent_pairs(a, b, n) VALUES (?, ?, ?)`, p.A, p.B, n); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO meta(key, value) VALUES (?, ?)`, accentKey, now)
		return err
	})
}

func (s *Store) accentStats(ctx context.Context) (*accent.Stats, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT text FROM messages WHERE role <> 'tool'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	st := accent.NewStats()
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		st.Add(t)
	}
	st.Trim()
	return st, rows.Err()
}

func clearAccents(ctx context.Context, tx *sql.Tx) error {
	for _, q := range []string{`DELETE FROM accent_words`, `DELETE FROM accent_pairs`, `DELETE FROM meta WHERE key = '` + accentKey + `'`} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) RestoreAccents(ctx context.Context, q string) (string, error) {
	plain := accent.Plain(q)
	if len(plain) == 0 || len(plain) > 60 {
		return q, nil
	}
	l := accent.Lookup{Words: map[string][]accent.Word{}, Pairs: map[accent.Pair]int{}}
	if err := s.ro.QueryRowContext(ctx, `SELECT coalesce(sum(n), 0) FROM accent_words`).Scan(&l.Total); err != nil || l.Total == 0 {
		return q, err
	}
	for i, p := range plain {
		if _, ok := l.Words[p]; !ok {
			if err := s.forms(ctx, p, l.Words); err != nil {
				return q, err
			}
		}
		if i == 0 {
			continue
		}
		if err := s.pairs(ctx, l.Words[plain[i-1]], l.Words[p], l.Pairs); err != nil {
			return q, err
		}
	}
	return accent.Restore(q, l), nil
}

func (s *Store) forms(ctx context.Context, plain string, into map[string][]accent.Word) error {
	rows, err := s.ro.QueryContext(ctx, `SELECT word, n FROM accent_words WHERE plain = ? ORDER BY n DESC LIMIT ?`, plain, accentForms)
	if err != nil {
		return err
	}
	defer rows.Close()
	into[plain] = nil
	for rows.Next() {
		var w accent.Word
		if err := rows.Scan(&w.Text, &w.N); err != nil {
			return err
		}
		into[plain] = append(into[plain], w)
	}
	return rows.Err()
}

func (s *Store) pairs(ctx context.Context, a, b []accent.Word, into map[accent.Pair]int) error {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	var args []any
	for _, w := range a {
		args = append(args, w.Text)
	}
	for _, w := range b {
		args = append(args, w.Text)
	}
	rows, err := s.ro.QueryContext(ctx, `SELECT a, b, n FROM accent_pairs WHERE a IN (`+marks(len(a))+`) AND b IN (`+marks(len(b))+`)`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var p accent.Pair
		var n int
		if err := rows.Scan(&p.A, &p.B, &n); err != nil {
			return err
		}
		into[p] = n
	}
	return rows.Err()
}

func (s *Store) UseModel(ctx context.Context, sp Space, model string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var old string
		if err := tx.QueryRowContext(ctx, `SELECT coalesce((SELECT value FROM meta WHERE key = ?), '')`, sp.key).Scan(&old); err != nil || old == model {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE chunks SET `+sp.column+` = NULL WHERE `+sp.column+` IS NOT NULL`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key, value) VALUES (?, ?)`, sp.key, model)
		return err
	})
}
