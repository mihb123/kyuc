package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

const (
	TokenPrefix = "kyuc_"
	useStep     = 5 * time.Minute
)

type Token struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Owner     string `json:"owner"`
	CreatedAt int64  `json:"created_at"`
	UsedAt    int64  `json:"used_at"`
	ExpiresAt int64  `json:"expires_at"`
}

const tokenCols = `id, name, kind, owner, created_at, used_at, expires_at`

func (t *Token) scan(row interface{ Scan(...any) error }) error {
	return row.Scan(&t.ID, &t.Name, &t.Kind, &t.Owner, &t.CreatedAt, &t.UsedAt, &t.ExpiresAt)
}

func tokenHash(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}

func (s *Store) AddToken(ctx context.Context, name, kind, owner, parent string, life time.Duration) (string, Token, error) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	secret := TokenPrefix + base64.RawURLEncoding.EncodeToString(b)
	t := Token{ID: NewUID()[:8], Name: name, Kind: kind, Owner: owner, CreatedAt: now(), UsedAt: now()}
	if life > 0 {
		t.ExpiresAt = now() + life.Milliseconds()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO tokens(id, hash, name, kind, owner, parent, created_at, used_at, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, tokenHash(secret), t.Name, t.Kind, t.Owner, parent, t.CreatedAt, t.UsedAt, t.ExpiresAt)
	return secret, t, err
}

func (s *Store) UseToken(ctx context.Context, secret string) (Token, error) {
	var t Token
	err := t.scan(s.ro.QueryRowContext(ctx, `SELECT `+tokenCols+` FROM tokens WHERE hash = ? AND (expires_at = 0 OR expires_at > ?)`, tokenHash(secret), now()))
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	if err != nil || now()-t.UsedAt < useStep.Milliseconds() {
		return t, err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE tokens SET used_at = ?1, expires_at = CASE expires_at WHEN 0 THEN 0 ELSE expires_at + ?1 - used_at END WHERE id = ?2`, now(), t.ID)
	return t, err
}

func (s *Store) Tokens(ctx context.Context) ([]Token, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT `+tokenCols+` FROM tokens WHERE expires_at = 0 OR expires_at > ? ORDER BY used_at DESC`, now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Token{}
	for rows.Next() {
		var t Token
		if err := t.scan(rows); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) ReplaceTokens(ctx context.Context, name, kind, owner string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM tokens WHERE name = ? AND kind = ? AND owner = ?`, name, kind, owner)
	return err
}

func (s *Store) DeleteToken(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM tokens WHERE id = ?1 OR parent = ?1 OR (expires_at > 0 AND expires_at <= ?2)`, id, now())
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, ErrNotFound)
	}
	return nil
}
