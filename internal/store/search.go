package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"github.com/mihb123/kyuc/internal/textx"
)

const commitWindow = 30 * 60_000

type Filter struct {
	ProjectUID string
	Agent      string
	Roles      []string
	SessionUID string
	Sessions   []string
	File       string
	Title      string
	From, To   int64
	Archived   bool
	Not        []Filter
}

type Hit struct {
	Chunk              int64
	Session, Agent     string
	Project, Title     string
	N                  int
	Role, Text         string
	Start, Stop        int
	TS                 int64
	Decision, Replaced string
	Child              bool
	Commit, Host       string
}

const hitFrom = `
	FROM chunks c
	LEFT JOIN messages m ON m.id = c.message_id
	LEFT JOIN decisions d ON d.id = c.decision_id
	LEFT JOIN sessions s ON s.id = m.session_id
	LEFT JOIN project_paths pp ON pp.host = coalesce(s.host, d.host) AND pp.path = coalesce(s.root, d.root)
	LEFT JOIN projects p ON p.uid = pp.project_uid `

func (f Filter) where() (string, []any) {
	w, a := f.conds()
	if f.Archived {
		w = append(w, "s.archived = 1")
	} else {
		w = append(w, "coalesce(s.archived, 0) = 0")
	}
	return " AND " + strings.Join(w, " AND "), a
}

func (f Filter) conds() ([]string, []any) {
	var w []string
	var a []any
	add := func(q string, v ...any) { w, a = append(w, q), append(a, v...) }
	if f.ProjectUID != "" {
		add("pp.project_uid = ?", f.ProjectUID)
	}
	if f.Agent != "" {
		add("s.agent = ?", f.Agent)
	}
	if f.SessionUID != "" {
		add("s.uid = ?", f.SessionUID)
	}
	if f.Sessions != nil {
		v := make([]any, len(f.Sessions))
		for i, uid := range f.Sessions {
			v[i] = uid
		}
		add("s.uid IN ("+marks(len(v))+")", v...)
	}
	if f.Title != "" {
		t := textx.Fold(f.Title)
		add("(s.id IN (SELECT id FROM sessions WHERE instr(fold(title), ?) > 0) OR d.id IN (SELECT id FROM decisions WHERE instr(fold(title), ?) > 0))", t, t)
	}
	if f.From > 0 {
		add("coalesce(m.ts, d.created_at) >= ?", f.From)
	}
	if f.To > 0 {
		add("coalesce(m.ts, d.created_at) < ?", f.To)
	}
	if f.File != "" {
		add(`s.id IN (SELECT x.session_id FROM edits e JOIN messages x ON x.id = e.message_id WHERE e.path = ? OR e.path LIKE ? ESCAPE '\')`, f.File, "%/"+escapeLike(f.File))
	}
	if len(f.Roles) > 0 {
		v := make([]any, len(f.Roles))
		for i, r := range f.Roles {
			v[i] = r
		}
		q := "m.role IN (" + marks(len(v)) + ")"
		if slices.Contains(f.Roles, "decision") {
			q = "(" + q + " OR d.id IS NOT NULL)"
		}
		add(q, v...)
	}
	for _, n := range f.Not {
		if x, v := n.conds(); len(x) > 0 {
			add("coalesce(("+strings.Join(x, " AND ")+"), 0) = 0", v...)
		}
	}
	return w, a
}

func marks(n int) string { return strings.TrimSuffix(strings.Repeat("?, ", n), ", ") }

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (s *Store) MatchText(ctx context.Context, match string, f Filter, limit int) ([]int64, error) {
	w, args := f.where()
	rows, err := s.ro.QueryContext(ctx, `SELECT c.id FROM (SELECT rowid AS id, bm25(chunks_fts, 1.0, 1.0) AS score FROM chunks_fts WHERE chunks_fts MATCH ?) r
		CROSS JOIN chunks c ON c.id = r.id`+strings.TrimPrefix(hitFrom, "\n\tFROM chunks c")+`WHERE 1`+w+` ORDER BY r.score LIMIT ?`,
		append(append([]any{match}, args...), limit)...)
	return ids(rows, err)
}

func (s *Store) Latest(ctx context.Context, f Filter, limit int) ([]int64, error) {
	w, args := f.where()
	rows, err := s.ro.QueryContext(ctx, `SELECT c.id`+hitFrom+`WHERE 1`+w+` ORDER BY coalesce(m.ts, d.created_at) DESC, c.id LIMIT ?`, append(args, limit)...)
	return ids(rows, err)
}

func ids(rows *sql.Rows, err error) ([]int64, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

type Space struct{ column, key string }

var (
	Light = Space{"vec", modelKey}
	Fine  = Space{"fine", "fine_model"}
)

func (s *Store) EachVector(ctx context.Context, sp Space, f Filter, each func(id int64, vec []byte)) error {
	w, args := f.where()
	rows, err := s.ro.QueryContext(ctx, `SELECT c.id, c.`+sp.column+hitFrom+`WHERE c.embed = 1`+w, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var v sql.RawBytes
		if err := rows.Scan(&id, &v); err != nil {
			return err
		}
		each(id, v)
	}
	return rows.Err()
}

func (s *Store) Hits(ctx context.Context, chunks []int64) (map[int64]Hit, error) {
	out := map[int64]Hit{}
	if len(chunks) == 0 {
		return out, nil
	}
	args := make([]any, len(chunks))
	for i, id := range chunks {
		args[i] = id
	}
	rows, err := s.ro.QueryContext(ctx, `SELECT c.id, coalesce(s.uid, d.session_uid), coalesce(s.agent, ''), coalesce(p.name, ''), coalesce(s.title, ''),
		coalesce(m.n, d.message_n), coalesce(m.role, 'decision'),
		CASE WHEN d.id IS NOT NULL THEN `+decisionText+` WHEN m.tool <> '' THEN m.tool || ' ' || m.input ELSE m.text END,
		c.start, c.stop, coalesce(m.ts, d.created_at), coalesce(d.uid, ''), coalesce(d.replaced_by, ''), coalesce(s.child, 0),
		CASE m.role WHEN 'commit' THEN m.output ELSE '' END, coalesce(s.host, d.host)`+hitFrom+
		`WHERE c.id IN (`+marks(len(chunks))+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var h Hit
		if err := rows.Scan(&h.Chunk, &h.Session, &h.Agent, &h.Project, &h.Title, &h.N, &h.Role, &h.Text, &h.Start, &h.Stop, &h.TS, &h.Decision, &h.Replaced, &h.Child, &h.Commit, &h.Host); err != nil {
			return nil, err
		}
		out[h.Chunk] = h
	}
	return out, rows.Err()
}

func (s *Store) CommitChat(ctx context.Context, host, subject string, at int64) (string, int, error) {
	var uid string
	var n int
	err := s.ro.QueryRowContext(ctx, `SELECT s.uid, m.n FROM messages m CROSS JOIN sessions s ON s.id = m.session_id
		WHERE m.ts BETWEEN ? AND ? AND m.role = 'tool' AND s.host = ? AND instr(m.input, ?) > 0 ORDER BY m.ts DESC LIMIT 1`,
		at-commitWindow, at+1000, host, subject).Scan(&uid, &n)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, nil
	}
	return uid, n, err
}

type Todo struct {
	ID   int64
	Text string
}

func (s *Store) PendingVectors(ctx context.Context, sp Space, limit int) ([]Todo, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT c.id, CASE WHEN d.id IS NOT NULL THEN `+decisionText+` ELSE m.text END, c.start, c.stop
		FROM chunks c LEFT JOIN messages m ON m.id = c.message_id LEFT JOIN decisions d ON d.id = c.decision_id
		WHERE c.embed = 1 AND c.`+sp.column+` IS NULL ORDER BY c.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Todo
	for rows.Next() {
		var t Todo
		var a, b int
		if err := rows.Scan(&t.ID, &t.Text, &a, &b); err != nil {
			return nil, err
		}
		t.Text = cut(t.Text, a, b)
		out = append(out, t)
	}
	return out, rows.Err()
}

func cut(s string, a, b int) string {
	b = min(b, len(s))
	if a > b {
		return ""
	}
	return s[a:b]
}

func (h Hit) Part() string { return cut(h.Text, h.Start, h.Stop) }

func (s *Store) SaveVectors(ctx context.Context, sp Space, ids []int64, vecs [][]byte) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		for i, id := range ids {
			if _, err := tx.ExecContext(ctx, `UPDATE chunks SET `+sp.column+` = ? WHERE id = ?`, vecs[i], id); err != nil {
				return err
			}
		}
		return nil
	})
}

type Counts struct {
	Sessions, Messages, Commits, Decisions, Chunks, Vectors, Pending, Fine, Edits, FindPending int
}

func (s *Store) Counts(ctx context.Context) (Counts, error) {
	var c Counts
	err := s.ro.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM sessions WHERE agent <> 'git'), (SELECT count(*) FROM messages WHERE role <> 'commit'),
		(SELECT count(*) FROM messages WHERE role = 'commit'), (SELECT count(*) FROM decisions),
		(SELECT count(*) FROM chunks), (SELECT count(*) FROM chunks WHERE vec IS NOT NULL), (SELECT count(*) FROM chunks WHERE embed = 1 AND vec IS NULL), (SELECT count(*) FROM chunks WHERE fine IS NOT NULL), (SELECT count(*) FROM edits),
		(SELECT count(DISTINCT chunk_id) FROM find_queue)`).
		Scan(&c.Sessions, &c.Messages, &c.Commits, &c.Decisions, &c.Chunks, &c.Vectors, &c.Pending, &c.Fine, &c.Edits, &c.FindPending)
	return c, err
}
