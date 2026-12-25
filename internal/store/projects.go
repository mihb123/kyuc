package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
)

type ProjectPath struct {
	Host, Path, Remote string
	Sessions           int
	LastAt             int64
}

type Project struct {
	UID, Name string
	Paths     []ProjectPath
}

func NewUID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Store) EnsurePath(ctx context.Context, host, path, remote string) error {
	return s.tx(ctx, func(tx *sql.Tx) error { return ensurePath(ctx, tx, host, path, remote) })
}

func ensurePath(ctx context.Context, tx *sql.Tx, host, path, remote string) error {
	var old string
	err := tx.QueryRowContext(ctx, `SELECT remote FROM project_paths WHERE host = ? AND path = ?`, host, path).Scan(&old)
	if err == nil {
		if remote != "" && remote != old {
			_, err = tx.ExecContext(ctx, `UPDATE project_paths SET remote = ? WHERE host = ? AND path = ?`, remote, host, path)
		}
		return err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	uid, err := ruledProject(ctx, tx, path)
	if err != nil {
		return err
	}
	if uid == "" {
		name := i18n.T("(không rõ thư mục)", "(unknown folder)")
		if path != "" {
			name = filepath.Base(path)
		}
		if uid, err = addProject(ctx, tx, name); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_paths(host, path, project_uid, remote, updated_at) VALUES (?, ?, ?, ?, ?)`, host, path, uid, remote, now())
	return err
}

func (s *Store) Projects(ctx context.Context) ([]Project, error) {
	rows, err := s.ro.QueryContext(ctx, `
		SELECT p.uid, p.name, pp.host, pp.path, pp.remote, count(s.id), coalesce(max(s.updated_at), 0)
		FROM projects p JOIN project_paths pp ON pp.project_uid = p.uid
		LEFT JOIN sessions s ON s.host = pp.host AND s.root = pp.path AND s.agent <> 'git'
		GROUP BY pp.host, pp.path
		ORDER BY max(max(coalesce(s.updated_at, 0))) OVER (PARTITION BY p.uid) DESC, p.uid, pp.host, pp.path`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		var pp ProjectPath
		if err := rows.Scan(&p.UID, &p.Name, &pp.Host, &pp.Path, &pp.Remote, &pp.Sessions, &pp.LastAt); err != nil {
			return nil, err
		}
		if n := len(out); n == 0 || out[n-1].UID != p.UID {
			out = append(out, p)
		}
		out[len(out)-1].Paths = append(out[len(out)-1].Paths, pp)
	}
	return out, rows.Err()
}

func (s *Store) ProjectUIDs(ctx context.Context) (map[string]bool, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT uid FROM projects`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		out[uid] = true
	}
	return out, rows.Err()
}

func (s *Store) Roots(ctx context.Context, host string) ([]string, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT path FROM project_paths WHERE host = ? AND path <> '' ORDER BY path`, host)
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

func (s *Store) Project(ctx context.Context, host, ref string) (Project, error) {
	all, err := s.Projects(ctx)
	if err != nil {
		return Project{}, err
	}
	h, path, qualified := strings.Cut(ref, ":")
	var named []Project
	for _, p := range all {
		if p.UID == ref {
			return p, nil
		}
		for _, pp := range p.Paths {
			if pp.Path == ref && pp.Host == host || qualified && pp.Host == h && pp.Path == path {
				return p, nil
			}
		}
		if strings.EqualFold(p.Name, ref) {
			named = append(named, p)
		}
	}
	switch len(named) {
	case 1:
		return named[0], nil
	case 0:
		for _, p := range all {
			for _, pp := range p.Paths {
				if pp.Path == ref {
					return p, nil
				}
			}
		}
		return Project{}, i18n.Errorf("dự án %q: %w", "project %q: %w", ref, ErrNotFound)
	}
	return Project{}, i18n.Errorf("có %d dự án tên %q, hãy dùng host:/đường/dẫn hoặc uid (xem kyuc project)", "%d projects are named %q, use host:/path or the uid (see kyuc project)", len(named), ref)
}

func (s *Store) MergeProjects(ctx context.Context, target Project, sources []Project) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		for _, p := range sources {
			if p.UID == target.UID {
				continue
			}
			if _, err := tx.ExecContext(ctx, `UPDATE project_paths SET project_uid = ?, updated_at = ? WHERE project_uid = ?`, target.UID, now(), p.UID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM projects WHERE uid = ?`, p.UID); err != nil {
				return err
			}
			if err := repointRules(ctx, tx, p.Name, target.Name); err != nil {
				return err
			}
		}
		return nil
	})
}

type SameName struct {
	Name     string
	Paths    []string
	Conflict []string
}

func (s *Store) MergeSameName(ctx context.Context, touching map[string]bool) ([]SameName, error) {
	all, err := s.Projects(ctx)
	if err != nil {
		return nil, err
	}
	groups := map[string][]Project{}
	var order []string
	for _, p := range all {
		if !slices.ContainsFunc(p.Paths, func(x ProjectPath) bool { return x.Path != "" }) {
			continue
		}
		k := strings.ToLower(p.Name)
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], p)
	}
	var out []SameName
	for _, k := range order {
		g := groups[k]
		if len(g) < 2 || touching != nil && !slices.ContainsFunc(g, func(p Project) bool { return touching[p.UID] }) {
			continue
		}
		target, most := g[0], -1
		r := SameName{}
		for _, p := range g {
			n := 0
			for _, x := range p.Paths {
				n += x.Sessions
				r.Paths = append(r.Paths, x.Host+":"+x.Path)
				if x.Remote != "" && !slices.Contains(r.Conflict, x.Remote) {
					r.Conflict = append(r.Conflict, x.Remote)
				}
			}
			if n > most {
				target, most = p, n
			}
		}
		r.Name = target.Name
		if len(r.Conflict) < 2 {
			r.Conflict = nil
			if err := s.MergeProjects(ctx, target, g); err != nil {
				return out, err
			}
		}
		out = append(out, r)
	}
	return out, nil
}

func (s *Store) SplitPath(ctx context.Context, host, path string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		uid, err := addProject(ctx, tx, filepath.Base(path))
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE project_paths SET project_uid = ?1, updated_at = ?2 WHERE host = ?3 AND path = ?4
			AND (SELECT count(*) FROM project_paths x WHERE x.project_uid = project_paths.project_uid) > 1`, uid, now(), host, path)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, i18n.Errorf("%s:%s không nằm trong dự án gộp nào", "%s:%s is not part of a merged project", host, path))
		}
		return nil
	})
}

func (s *Store) RenameProject(ctx context.Context, uid, name string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var old string
		if err := tx.QueryRowContext(ctx, `SELECT name FROM projects WHERE uid = ?`, uid).Scan(&old); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE projects SET name = ?, updated_at = ? WHERE uid = ?`, name, now(), uid); err != nil {
			return err
		}
		return repointRules(ctx, tx, old, name)
	})
}
