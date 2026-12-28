-- Add visibility flag for gifts. Public gifts appear in Discover/search.
-- Private gifts remain accessible by direct link but are not listed publicly.
ALTER TABLE tbl_files ADD COLUMN IF NOT EXISTS is_public BOOLEAN NOT NULL DEFAULT TRUE;

CREATE INDEX IF NOT EXISTS idx_tbl_files_is_public ON tbl_files (is_public);

-- Backfill any NULLs defensively (should not exist with NOT NULL + DEFAULT).
UPDATE tbl_files SET is_public = TRUE WHERE is_public IS NULL;
