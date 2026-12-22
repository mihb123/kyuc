CREATE TABLE projects (
  uid TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  updated_at INTEGER NOT NULL
) WITHOUT ROWID;

CREATE TABLE project_paths (
  host TEXT NOT NULL,
  path TEXT NOT NULL,
  project_uid TEXT NOT NULL REFERENCES projects(uid),
  remote TEXT NOT NULL DEFAULT '',
  updated_at INTEGER NOT NULL,
  PRIMARY KEY (host, path)
) WITHOUT ROWID;
CREATE INDEX idx_project_paths_project ON project_paths(project_uid);

CREATE TABLE files (
  path TEXT PRIMARY KEY,
  size INTEGER NOT NULL,
  mtime INTEGER NOT NULL,
  offset INTEGER NOT NULL,
  state TEXT NOT NULL DEFAULT ''
) WITHOUT ROWID;

CREATE TABLE sessions (
  id INTEGER PRIMARY KEY,
  uid TEXT NOT NULL UNIQUE,
  agent TEXT NOT NULL,
  host TEXT NOT NULL,
  root TEXT NOT NULL DEFAULT '',
  cwd TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  model TEXT NOT NULL DEFAULT '',
  branch TEXT NOT NULL DEFAULT '',
  child INTEGER NOT NULL DEFAULT 0,
  parent_uid TEXT NOT NULL DEFAULT '',
  parent_key TEXT NOT NULL DEFAULT '',
  started_at INTEGER NOT NULL DEFAULT 0,
  updated_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_sessions_root ON sessions(host, root);
CREATE INDEX idx_sessions_parent ON sessions(parent_uid) WHERE parent_uid <> '';
CREATE INDEX idx_sessions_updated ON sessions(updated_at);

CREATE TABLE messages (
  id INTEGER PRIMARY KEY,
  session_id INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  n INTEGER NOT NULL,
  role TEXT NOT NULL,
  text TEXT NOT NULL DEFAULT '',
  tool TEXT NOT NULL DEFAULT '',
  input TEXT NOT NULL DEFAULT '',
  output TEXT NOT NULL DEFAULT '',
  failed INTEGER NOT NULL DEFAULT 0,
  ts INTEGER NOT NULL,
  done_ts INTEGER NOT NULL DEFAULT 0,
  UNIQUE (session_id, key)
);
CREATE UNIQUE INDEX idx_messages_n ON messages(session_id, n);
CREATE INDEX idx_messages_ts ON messages(ts);

CREATE TABLE edits (
  id INTEGER PRIMARY KEY,
  message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
  path TEXT NOT NULL,
  added TEXT NOT NULL
);
CREATE INDEX idx_edits_path ON edits(path);
CREATE INDEX idx_edits_message ON edits(message_id);

CREATE TABLE decisions (
  id INTEGER PRIMARY KEY,
  uid TEXT NOT NULL UNIQUE,
  host TEXT NOT NULL,
  root TEXT NOT NULL,
  title TEXT NOT NULL,
  choice TEXT NOT NULL,
  why TEXT NOT NULL DEFAULT '',
  rejected TEXT NOT NULL DEFAULT '',
  session_uid TEXT NOT NULL DEFAULT '',
  message_n INTEGER NOT NULL DEFAULT 0,
  replaced_by TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX idx_decisions_root ON decisions(host, root);

CREATE TABLE chunks (
  id INTEGER PRIMARY KEY,
  message_id INTEGER REFERENCES messages(id) ON DELETE CASCADE,
  decision_id INTEGER REFERENCES decisions(id) ON DELETE CASCADE,
  start INTEGER NOT NULL,
  stop INTEGER NOT NULL,
  embed INTEGER NOT NULL DEFAULT 0,
  vec BLOB
);
CREATE INDEX idx_chunks_message ON chunks(message_id);
CREATE INDEX idx_chunks_decision ON chunks(decision_id) WHERE decision_id IS NOT NULL;
CREATE INDEX idx_chunks_todo ON chunks(id) WHERE embed = 1 AND vec IS NULL;

CREATE VIRTUAL TABLE chunks_fts USING fts5(raw, folded, content='', contentless_delete=1, tokenize="unicode61 remove_diacritics 0");
CREATE TRIGGER chunks_ad AFTER DELETE ON chunks BEGIN
  DELETE FROM chunks_fts WHERE rowid = old.id;
END;

CREATE TABLE deleted_sessions (
  uid TEXT PRIMARY KEY,
  deleted_at INTEGER NOT NULL
) WITHOUT ROWID;

CREATE TABLE meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
) WITHOUT ROWID;

CREATE VIEW v_messages AS
SELECT m.id, p.name AS project, s.host, s.root, s.agent, s.uid AS session, s.title, m.n, m.role, m.text, m.tool, m.input, m.output, m.failed,
       datetime(m.ts / 1000, 'unixepoch', 'localtime') AS at
FROM messages m
JOIN sessions s ON s.id = m.session_id
LEFT JOIN project_paths pp ON pp.host = s.host AND pp.path = s.root
LEFT JOIN projects p ON p.uid = pp.project_uid;

CREATE VIEW v_decisions AS
SELECT d.uid, p.name AS project, d.host, d.root, d.title, d.choice, d.why, d.rejected, d.session_uid AS session, d.message_n AS n, d.replaced_by,
       datetime(d.created_at / 1000, 'unixepoch', 'localtime') AS at
FROM decisions d
LEFT JOIN project_paths pp ON pp.host = d.host AND pp.path = d.root
LEFT JOIN projects p ON p.uid = pp.project_uid;
