package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
)

const decisionText = `(d.title || char(10) || d.choice || char(10) || d.why || char(10) || d.rejected)`

type Decision struct {
	UID, Host, Root, Project string
	Title, Choice            string
	Why, Rejected            string
	Session                  string
	N                        int
	ReplacedBy               string
	CreatedAt, UpdatedAt     int64
}

func (d Decision) text() string {
	return strings.Join([]string{d.Title, d.Choice, d.Why, d.Rejected}, "\n")
}

func (s *Store) AddDecision(ctx context.Context, d Decision, replaces string) (Decision, error) {
	if d.UID == "" {
		d.UID = NewUID()
	}
	if d.CreatedAt == 0 {
		d.CreatedAt = now()
	}
	d.UpdatedAt = now()
	err := s.tx(ctx, func(tx *sql.Tx) error {
		if err := ensurePath(ctx, tx, d.Host, d.Root, ""); err != nil {
			return err
		}
		if _, err := putDecision(ctx, tx, d); err != nil {
			return err
		}
		if replaces == "" {
			return nil
		}
		res, err := tx.ExecContext(ctx, `UPDATE decisions SET replaced_by = ?, updated_at = ? WHERE uid = ?`, d.UID, now(), replaces)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, i18n.Errorf("quyết định %q: %w", "decision %q: %w", replaces, ErrNotFound))
		}
		return nil
	})
	return d, err
}

func putDecision(ctx context.Context, tx *sql.Tx, d Decision) (bool, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO decisions(uid, host, root, title, choice, why, rejected, session_uid, message_n, replaced_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(uid) DO UPDATE SET replaced_by = excluded.replaced_by, updated_at = excluded.updated_at WHERE excluded.updated_at > decisions.updated_at RETURNING id`,
		d.UID, d.Host, d.Root, d.Title, d.Choice, d.Why, d.Rejected, d.Session, d.N, d.ReplacedBy, d.CreatedAt, d.UpdatedAt).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var have int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM chunks WHERE decision_id = ?`, id).Scan(&have); err != nil || have > 0 {
		return false, err
	}
	return true, index(ctx, tx, "decision_id", id, d.text(), true)
}

func (s *Store) Decisions(ctx context.Context, project string, all bool, limit int) ([]Decision, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT d.uid, d.host, d.root, coalesce(p.name, ''), d.title, d.choice, d.why, d.rejected, d.session_uid, d.message_n, d.replaced_by, d.created_at, d.updated_at
		FROM decisions d LEFT JOIN project_paths pp ON pp.host = d.host AND pp.path = d.root LEFT JOIN projects p ON p.uid = pp.project_uid
		WHERE (?1 = '' OR pp.project_uid = ?1) AND (?2 OR d.replaced_by = '') ORDER BY d.created_at DESC LIMIT ?3`, project, all, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Decision
	for rows.Next() {
		var d Decision
		if err := rows.Scan(&d.UID, &d.Host, &d.Root, &d.Project, &d.Title, &d.Choice, &d.Why, &d.Rejected, &d.Session, &d.N, &d.ReplacedBy, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) DeleteDecision(ctx context.Context, uid string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM chunks WHERE decision_id IN (SELECT id FROM decisions WHERE uid = ?)`, uid); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM decisions WHERE uid = ?`, uid)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, i18n.Errorf("quyết định %q: %w", "decision %q: %w", uid, ErrNotFound))
		}
		_, err = tx.ExecContext(ctx, `INSERT OR REPLACE INTO deleted_sessions(uid, deleted_at) VALUES (?, ?)`, uid, now())
		return err
	})
}
