-- Up Migration

-- Tags for documents (comma-separated, e.g. "warranty, paid, important")
ALTER TABLE documents ADD COLUMN IF NOT EXISTS tags TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_documents_tags ON documents (vehicle_id, tags);
