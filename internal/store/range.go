package store

import (
	"context"
	"strings"
)

func globEscape(s string) string {
	return strings.NewReplacer("[", "[[]", "*", "[*]", "?", "[?]").Replace(s)
}

func (s *Store) SessionsBetween(ctx context.Context, project, root, home string, from, to int64) ([]Session, error) {
	short := root
	if r, ok := strings.CutPrefix(root, home+"/"); ok {
		short = "~/" + r
	}
	glob := func(p string) string { return "*" + globEscape(p) + "[^a-zA-Z0-9_.-]*" }
	return s.sessions(ctx, `WHERE s.archived = 0 AND s.id IN (
		WITH RECURSIVE hit(id, uid, here) AS (
			SELECT x.id, x.uid, coalesce(xp.project_uid = ?3, 0) FROM messages m JOIN sessions x ON x.id = m.session_id
			LEFT JOIN project_paths xp ON xp.host = x.host AND xp.path = x.root
			WHERE m.ts BETWEEN ?1 AND ?2 AND (xp.project_uid = ?3
				OR EXISTS (SELECT 1 FROM edits e WHERE e.message_id = m.id AND e.path LIKE ?4 ESCAPE '\')
				OR (m.role = 'tool' AND (m.input LIKE '%git%commit%' OR m.input LIKE '%ship.sh pr%') AND (m.input GLOB ?5 OR m.input GLOB ?6)))
			UNION
			SELECT c.id, c.uid, 1 FROM sessions c JOIN hit ON c.parent_uid = hit.uid AND hit.here
		) SELECT id FROM hit)
		AND EXISTS (SELECT 1 FROM messages m WHERE m.session_id = s.id AND m.ts BETWEEN ?1 AND ?2)
		ORDER BY s.started_at`, from, to, project, escapeLike(root)+"/%", glob(root), glob(short))
}
