package store

import "context"

type Activity struct {
	Day      string `json:"day"`
	Agent    string `json:"agent"`
	Messages int    `json:"messages"`
	Sessions int    `json:"sessions"`
}

type Summary struct {
	Sessions  int   `json:"sessions"`
	Children  int   `json:"children"`
	Messages  int   `json:"messages"`
	Requests  int   `json:"requests"`
	Files     int   `json:"files"`
	Decisions int   `json:"decisions"`
	Since     int64 `json:"since"`
}

const inProject = ` LEFT JOIN project_paths pp ON pp.host = s.host AND pp.path = s.root WHERE s.archived = 0 AND s.agent <> 'git' AND (?1 = '' OR pp.project_uid = ?1)`

func (s *Store) Activity(ctx context.Context, project string, since int64) ([]Activity, error) {
	rows, err := s.ro.QueryContext(ctx, `SELECT date(m.ts / 1000, 'unixepoch', 'localtime') AS day, s.agent, count(*), count(DISTINCT s.id)
		FROM messages m JOIN sessions s ON s.id = m.session_id`+inProject+` AND m.ts >= ?2 GROUP BY day, s.agent ORDER BY day`, project, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Activity{}
	for rows.Next() {
		var a Activity
		if err := rows.Scan(&a.Day, &a.Agent, &a.Messages, &a.Sessions); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Summary(ctx context.Context, project string) (Summary, error) {
	var v Summary
	err := s.ro.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM sessions s`+inProject+` AND s.child = 0),
		(SELECT count(*) FROM sessions s`+inProject+` AND s.child = 1),
		(SELECT count(*) FROM messages m JOIN sessions s ON s.id = m.session_id`+inProject+`),
		(SELECT count(*) FROM messages m JOIN sessions s ON s.id = m.session_id`+inProject+` AND m.role = 'user'),
		(SELECT count(DISTINCT s.root || '/' || e.path) FROM edits e JOIN messages m ON m.id = e.message_id AND e.path <> '' JOIN sessions s ON s.id = m.session_id`+inProject+`),
		(SELECT count(*) FROM decisions d LEFT JOIN project_paths dp ON dp.host = d.host AND dp.path = d.root WHERE ?1 = '' OR dp.project_uid = ?1),
		(SELECT coalesce(min(s.started_at), 0) FROM sessions s`+inProject+` AND s.started_at > 0)`, project).
		Scan(&v.Sessions, &v.Children, &v.Messages, &v.Requests, &v.Files, &v.Decisions, &v.Since)
	return v, err
}
