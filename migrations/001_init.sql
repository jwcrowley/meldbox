CREATE TABLE IF NOT EXISTS schema_migrations (
  version INTEGER PRIMARY KEY,
  applied_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS pastes (
  id TEXT PRIMARY KEY,
  title TEXT,
  filename TEXT,
  language TEXT,
  content_type TEXT NOT NULL DEFAULT 'text/plain; charset=utf-8',
  visibility TEXT NOT NULL CHECK (visibility IN ('private', 'unlisted', 'shared')),
  body TEXT NOT NULL,
  body_size INTEGER NOT NULL,
  sha256 TEXT NOT NULL,
  burn_after_read INTEGER NOT NULL DEFAULT 0,
  read_count INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  expires_at TEXT,
  deleted_at TEXT
);

CREATE INDEX IF NOT EXISTS idx_pastes_created_at ON pastes(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_pastes_expires_at ON pastes(expires_at);
CREATE INDEX IF NOT EXISTS idx_pastes_visibility_created_at ON pastes(visibility, created_at DESC);
