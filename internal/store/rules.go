package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
)

type Rule struct {
	Folder    string `json:"folder"`
	Project   string `json:"project"`
	UpdatedAt int64  `json:"updated_at"`
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (s *Store) Rules(ctx context.Context) ([]Rule, error) { return rules(ctx, s.ro) }

func rules(ctx context.Context, q querier) ([]Rule, error) {
	rows, err := q.QueryContext(ctx, `SELECT folder, project, updated_at FROM project_rules ORDER BY length(folder) DESC, folder`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Rule{}
	for rows.Next() {
		var r Rule
		if err := rows.Scan(&r.Folder, &r.Project, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func ruleFor(rs []Rule, path string) Rule {
	parts := strings.Split(strings.ToLower(path), "/")
	for _, part := range slices.Backward(parts) {
		if part == "" {
			continue
		}
		for _, r := range rs {
			if ok, err := filepath.Match(r.Folder, part); r.Project != "" && err == nil && ok {
				return r
			}
		}
	}
	return Rule{}
}

func folderPattern(folder string) (string, error) {
	f := strings.ToLower(strings.TrimSpace(folder))
	if _, err := filepath.Match(f, ""); err != nil || strings.Trim(f, "*?.") == "" || strings.Contains(f, "/") {
		return "", i18n.Errorf("%q không phải tên thư mục; hãy dùng tên như shop-old hoặc 'shop-wt*'", "%q is not a folder name; use a name such as shop-old or 'shop-wt*'", folder)
	}
	return f, nil
}

func (s *Store) SetRules(ctx context.Context, project string, folders []string) error {
	old, err := s.Rules(ctx)
	if err != nil {
		return err
	}
	var rs []Rule
	for _, folder := range folders {
		f, err := folderPattern(folder)
		if err != nil {
			return err
		}
		r := Rule{f, strings.TrimSpace(project), now()}
		i := slices.IndexFunc(old, func(x Rule) bool { return x.Folder == f })
		if r.Project == "" && (i < 0 || old[i].Project == "") {
			return i18n.Errorf("chưa có luật cho thư mục %q", "there is no rule for folder %q", folder)
		}
		if i >= 0 {
			r.UpdatedAt = max(r.UpdatedAt, old[i].UpdatedAt+1)
		}
		rs = append(rs, r)
	}
	return s.PutRules(ctx, rs)
}

func (s *Store) PutRules(ctx context.Context, rs []Rule) error {
	if len(rs) == 0 {
		return nil
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		before, err := rules(ctx, tx)
		if err != nil {
			return err
		}
		had := map[string]Rule{}
		for _, r := range before {
			had[r.Folder] = r
		}
		changed := map[string]bool{}
		for _, r := range rs {
			old, ok := had[r.Folder]
			if ok && r.UpdatedAt <= old.UpdatedAt {
				continue
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO project_rules(folder, project, updated_at) VALUES (?, ?, ?)
				ON CONFLICT(folder) DO UPDATE SET project = excluded.project, updated_at = excluded.updated_at`, r.Folder, r.Project, r.UpdatedAt); err != nil {
				return err
			}
			changed[r.Folder] = r.Project != "" && r.Project != old.Project
		}
		return applyRules(ctx, tx, changed)
	})
}

func applyRules(ctx context.Context, tx *sql.Tx, changed map[string]bool) error {
	rs, err := rules(ctx, tx)
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT host, path FROM project_paths WHERE path <> ''`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type move struct{ host, path, project string }
	var moves []move
	for rows.Next() {
		var m move
		if err := rows.Scan(&m.host, &m.path); err != nil {
			return err
		}
		if r := ruleFor(rs, m.path); changed[r.Folder] {
			m.project = r.Project
			moves = append(moves, m)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, m := range moves {
		uid, err := projectNamed(ctx, tx, m.project)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE project_paths SET project_uid = ? WHERE host = ? AND path = ?`, uid, m.host, m.path); err != nil {
			return err
		}
	}
	return dropEmpty(ctx, tx)
}

func dropEmpty(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM projects WHERE uid NOT IN (SELECT project_uid FROM project_paths)`)
	return err
}

func projectNamed(ctx context.Context, tx *sql.Tx, name string) (string, error) {
	var uid string
	err := tx.QueryRowContext(ctx, `SELECT p.uid FROM projects p WHERE lower(p.name) = lower(?)
		ORDER BY (SELECT count(*) FROM project_paths pp JOIN sessions s ON s.host = pp.host AND s.root = pp.path WHERE pp.project_uid = p.uid) DESC, p.uid LIMIT 1`, name).Scan(&uid)
	if errors.Is(err, sql.ErrNoRows) {
		return addProject(ctx, tx, name)
	}
	return uid, err
}

func addProject(ctx context.Context, tx *sql.Tx, name string) (string, error) {
	uid := NewUID()
	_, err := tx.ExecContext(ctx, `INSERT INTO projects(uid, name, updated_at) VALUES (?, ?, ?)`, uid, name, now())
	return uid, err
}

func ruledProject(ctx context.Context, tx *sql.Tx, path string) (string, error) {
	rs, err := rules(ctx, tx)
	if err != nil {
		return "", err
	}
	r := ruleFor(rs, path)
	if r.Project == "" {
		return "", nil
	}
	return projectNamed(ctx, tx, r.Project)
}

func repointRules(ctx context.Context, tx *sql.Tx, from, to string) error {
	_, err := tx.ExecContext(ctx, `UPDATE project_rules SET project = ?1, updated_at = max(?2, updated_at + 1)
		WHERE lower(project) = lower(?3) AND project <> ?1 AND NOT EXISTS (SELECT 1 FROM projects WHERE lower(name) = lower(?3))`, to, now(), from)
	return err
}

func (s *Store) exportRules(ctx context.Context, enc *json.Encoder) error {
	rs, err := s.Rules(ctx)
	if err != nil {
		return err
	}
	for _, r := range rs {
		if err := enc.Encode(Record{Rule: &r}); err != nil {
			return err
		}
	}
	return nil
}
