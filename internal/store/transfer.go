package store

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
)

type Manifest map[string]int

type Record struct {
	Rule     *Rule       `json:"rule,omitempty"`
	Project  *ProjectRow `json:"project,omitempty"`
	Path     *PathRow    `json:"path,omitempty"`
	Session  *SessionRow `json:"session,omitempty"`
	Decision *Decision   `json:"decision,omitempty"`
}

type ProjectRow struct {
	UID       string `json:"uid"`
	Name      string `json:"name"`
	UpdatedAt int64  `json:"updated_at"`
}

type PathRow struct {
	Host      string `json:"host"`
	Path      string `json:"path"`
	Project   string `json:"project"`
	Remote    string `json:"remote"`
	UpdatedAt int64  `json:"updated_at"`
}

type SessionRow struct {
	Session  Session   `json:"meta"`
	Messages []Message `json:"messages"`
}

const manifestSQL = `SELECT uid, n FROM (SELECT s.uid, (SELECT count(*) + coalesce(sum(m.done_ts > 0), 0) FROM messages m WHERE m.session_id = s.id) AS n FROM sessions s
	UNION ALL SELECT uid, -1 FROM deleted_sessions)`

func (s *Store) Manifest(ctx context.Context) (Manifest, error) { return s.manifest(ctx, manifestSQL) }

func (s *Store) manifest(ctx context.Context, query string, args ...any) (Manifest, error) {
	rows, err := s.ro.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := Manifest{}
	for rows.Next() {
		var uid string
		var n int
		if err := rows.Scan(&uid, &n); err != nil {
			return nil, err
		}
		out[uid] = n
	}
	return out, rows.Err()
}

func (m Manifest) Missing(from Manifest) []string {
	var out []string
	for uid, n := range from {
		if have, ok := m[uid]; n > 0 && (!ok || have >= 0 && have < n) {
			out = append(out, uid)
		}
	}
	return out
}

func (s *Store) Counted(ctx context.Context, uids []string) (Manifest, error) {
	list, err := json.Marshal(uids)
	if err != nil {
		return nil, err
	}
	return s.manifest(ctx, manifestSQL+` WHERE uid IN (SELECT value FROM json_each(?))`, string(list))
}

type Head struct {
	Last int64
	Meta string
}

func (s *Store) Heads(ctx context.Context) (map[string]Head, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT s.uid, coalesce((SELECT max(m.id) FROM messages m WHERE m.session_id = s.id), 0),
		s.title || char(31) || s.model || char(31) || s.branch || char(31) || s.parent_uid || char(31) || s.parent_key FROM sessions s`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Head{}
	for rows.Next() {
		var uid string
		var h Head
		if err := rows.Scan(&uid, &h.Last, &h.Meta); err != nil {
			return nil, err
		}
		out[uid] = h
	}
	return out, rows.Err()
}

func (s *Store) Export(ctx context.Context, w io.Writer, uids []string) error {
	if err := s.ExportMeta(ctx, w); err != nil {
		return err
	}
	for _, uid := range uids {
		if _, err := s.ExportSession(ctx, w, uid, nil); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ExportMeta(ctx context.Context, w io.Writer) error {
	enc := json.NewEncoder(w)
	if err := errors.Join(s.exportRules(ctx, enc), s.exportProjects(ctx, enc)); err != nil {
		return err
	}
	ds, err := s.Decisions(ctx, "", true, -1)
	if err != nil {
		return err
	}
	for _, d := range ds {
		if err := enc.Encode(Record{Decision: &d}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ExportSession(ctx context.Context, w io.Writer, uid string, keep func(Message) bool) ([]int64, error) {
	v, err := s.Session(ctx, uid)
	if err != nil {
		return nil, err
	}
	all, err := s.Messages(ctx, v.ID, 0, 0, true)
	if err != nil {
		return nil, err
	}
	edits, err := s.sessionEdits(ctx, v.ID)
	if err != nil {
		return nil, err
	}
	var open []int64
	msgs := []Message{}
	for _, m := range all {
		if m.Role == "tool" && m.DoneTS == 0 {
			open = append(open, m.ID)
		}
		if keep == nil || keep(m) {
			m.Edits = edits[m.ID]
			msgs = append(msgs, m)
		}
	}
	return open, json.NewEncoder(w).Encode(Record{Session: &SessionRow{v, msgs}})
}

func (s *Store) exportProjects(ctx context.Context, enc *json.Encoder) error {
	rows, err := s.ro.QueryContext(ctx, `SELECT p.uid, p.name, p.updated_at, pp.host, pp.path, pp.remote, pp.updated_at FROM project_paths pp JOIN projects p ON p.uid = pp.project_uid ORDER BY p.uid`)
	if err != nil {
		return err
	}
	defer rows.Close()
	last := ""
	for rows.Next() {
		var p ProjectRow
		var x PathRow
		if err := rows.Scan(&p.UID, &p.Name, &p.UpdatedAt, &x.Host, &x.Path, &x.Remote, &x.UpdatedAt); err != nil {
			return err
		}
		if p.UID != last {
			last = p.UID
			if err := enc.Encode(Record{Project: &p}); err != nil {
				return err
			}
		}
		x.Project = p.UID
		if err := enc.Encode(Record{Path: &x}); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (s *Store) sessionEdits(ctx context.Context, session int64) (map[int64][]Edit, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT e.message_id, e.path, e.added FROM edits e JOIN messages m ON m.id = e.message_id WHERE m.session_id = ? ORDER BY e.id`, session)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]Edit{}
	for rows.Next() {
		var id int64
		var e Edit
		if err := rows.Scan(&id, &e.Path, &e.Added); err != nil {
			return nil, err
		}
		out[id] = append(out[id], e)
	}
	return out, rows.Err()
}

func (s *Store) Import(ctx context.Context, r io.Reader) ([]string, error) {
	dec := json.NewDecoder(r)
	uids := []string{}
	for {
		var rec Record
		if err := dec.Decode(&rec); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return uids, err
		}
		if rec.Session != nil {
			uids = append(uids, rec.Session.Session.UID)
		}
		if err := s.importRecord(ctx, rec); err != nil {
			return uids, err
		}
	}
	return uids, s.tx(ctx, func(tx *sql.Tx) error { return dropEmpty(ctx, tx) })
}

func (s *Store) importRecord(ctx context.Context, rec Record) error {
	if v := rec.Session; v != nil {
		var results []Result
		for _, m := range v.Messages {
			if m.DoneTS > 0 {
				results = append(results, Result{m.Key, m.Output, m.Failed, m.DoneTS})
			}
		}
		return s.Apply(ctx, "", FileState{}, v.Session, "", v.Messages, results)
	}
	if rec.Rule != nil {
		return s.PutRules(ctx, []Rule{*rec.Rule})
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		switch {
		case rec.Project != nil:
			_, err := tx.ExecContext(ctx, `INSERT INTO projects(uid, name, updated_at) VALUES (?, ?, ?)
				ON CONFLICT(uid) DO UPDATE SET name = excluded.name, updated_at = excluded.updated_at WHERE excluded.updated_at > projects.updated_at`,
				rec.Project.UID, rec.Project.Name, rec.Project.UpdatedAt)
			return err
		case rec.Path != nil:
			var known int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM project_paths WHERE host = ? AND path = ?`, rec.Path.Host, rec.Path.Path).Scan(&known); err != nil {
				return err
			}
			if known == 0 {
				uid, err := ruledProject(ctx, tx, rec.Path.Path)
				if err != nil {
					return err
				}
				rec.Path.Project = cmp.Or(uid, rec.Path.Project)
			}
			_, err := tx.ExecContext(ctx, `INSERT INTO project_paths(host, path, project_uid, remote, updated_at) VALUES (?, ?, ?, ?, ?)
				ON CONFLICT(host, path) DO UPDATE SET project_uid = excluded.project_uid, remote = excluded.remote, updated_at = excluded.updated_at WHERE excluded.updated_at > project_paths.updated_at`,
				rec.Path.Host, rec.Path.Path, rec.Path.Project, rec.Path.Remote, rec.Path.UpdatedAt)
			return err
		case rec.Decision != nil:
			var dead int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM deleted_sessions WHERE uid = ?`, rec.Decision.UID).Scan(&dead); err != nil || dead > 0 {
				return err
			}
			if err := ensurePath(ctx, tx, rec.Decision.Host, rec.Decision.Root, ""); err != nil {
				return err
			}
			_, err := putDecision(ctx, tx, *rec.Decision)
			return err
		}
		return nil
	})
}

func (s *Store) FindCall(ctx context.Context, needle string, since int64) (string, int, error) {
	var uid string
	var n int
	err := s.ro.QueryRowContext(ctx, `SELECT s.uid, m.n FROM messages m JOIN sessions s ON s.id = m.session_id
		WHERE m.ts >= ? AND m.role = 'tool' AND instr(m.input, ?) > 0 ORDER BY m.ts DESC LIMIT 1`, since, needle).Scan(&uid, &n)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, nil
	}
	return uid, n, err
}
