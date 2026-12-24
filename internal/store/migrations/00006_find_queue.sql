CREATE TABLE find_queue (
  seq INTEGER PRIMARY KEY AUTOINCREMENT,
  chunk_id INTEGER NOT NULL
);

CREATE TRIGGER find_chunk_added AFTER INSERT ON chunks
WHEN new.message_id IS NULL OR (SELECT role FROM messages WHERE id = new.message_id) <> 'tool' BEGIN
  INSERT INTO find_queue(chunk_id) VALUES (new.id);
END;

CREATE TRIGGER find_chunk_gone AFTER DELETE ON chunks BEGIN
  INSERT INTO find_queue(chunk_id) VALUES (old.id);
END;

CREATE TRIGGER find_role_changed AFTER UPDATE OF role ON messages WHEN old.role <> new.role BEGIN
  INSERT INTO find_queue(chunk_id) SELECT id FROM chunks WHERE message_id = new.id;
END;

CREATE TRIGGER find_root_changed AFTER UPDATE OF root ON sessions WHEN old.root <> new.root BEGIN
  INSERT INTO find_queue(chunk_id) SELECT c.id FROM chunks c JOIN messages m ON m.id = c.message_id WHERE m.session_id = new.id AND m.role <> 'tool';
END;

DELETE FROM chunks WHERE message_id IN (
  SELECT id FROM messages WHERE role = 'user' AND key LIKE '%.answer' AND text LIKE 'The user doesn''t want to proceed with this tool use.%'
);
