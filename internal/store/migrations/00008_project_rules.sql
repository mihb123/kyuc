CREATE TABLE project_rules (
  folder TEXT PRIMARY KEY,
  project TEXT NOT NULL,
  updated_at INTEGER NOT NULL
) WITHOUT ROWID;
