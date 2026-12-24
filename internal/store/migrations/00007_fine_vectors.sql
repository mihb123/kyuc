ALTER TABLE chunks ADD COLUMN fine BLOB;
CREATE INDEX idx_chunks_fine_todo ON chunks(id) WHERE embed = 1 AND fine IS NULL;
