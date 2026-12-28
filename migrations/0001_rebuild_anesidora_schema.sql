-- Anesidora schema (tbl_*). Safe to run on fresh DBs.
-- For existing dev DBs with old placeholder tbl_users/tbl_files, this rebuilds them.
DROP TABLE IF EXISTS tbl_sessions CASCADE;
DROP TABLE IF EXISTS tbl_files CASCADE;
DROP TABLE IF EXISTS tbl_users CASCADE;

CREATE TABLE tbl_users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(60) NOT NULL UNIQUE,
    display_name VARCHAR(120) NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tbl_files (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES tbl_users(id) ON DELETE SET NULL,
    uploader_name VARCHAR(120) NOT NULL DEFAULT 'Anonymous',
    name VARCHAR(255) NOT NULL,
    original_name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    -- JSONB array of Telegram chunks: [{"file_id":"...","size":123,"index":0,"name":"..."}, ...]
    file_chunk JSONB NOT NULL DEFAULT '[]'::jsonb,
    public_url VARCHAR(32) NOT NULL UNIQUE,
    password_hash TEXT,
    expires_at TIMESTAMPTZ,
    size_bytes BIGINT NOT NULL DEFAULT 0,
    mime_type VARCHAR(120) NOT NULL DEFAULT 'application/octet-stream',
    downloads BIGINT NOT NULL DEFAULT 0,
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_tbl_files_public_url ON tbl_files (public_url);
CREATE INDEX IF NOT EXISTS idx_tbl_files_user_id ON tbl_files (user_id);
CREATE INDEX IF NOT EXISTS idx_tbl_files_is_public ON tbl_files (is_public);
CREATE INDEX IF NOT EXISTS idx_tbl_files_created_at ON tbl_files (created_at DESC);

CREATE TABLE tbl_sessions (
    token VARCHAR(64) PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES tbl_users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_tbl_sessions_user_id ON tbl_sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_tbl_sessions_expires_at ON tbl_sessions (expires_at);
