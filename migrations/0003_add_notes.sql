-- Note gifts: text-only sharing alongside file gifts.
-- kind distinguishes a file gift ("file") from a text note ("note").
ALTER TABLE tbl_files ADD COLUMN IF NOT EXISTS kind VARCHAR(16) NOT NULL DEFAULT 'file';

-- note_body holds the shared text. Open notes store raw text; sealed notes store
-- an AES-GCM blob encoded as "aesgcm1$<base64(salt||nonce||ciphertext)>".
ALTER TABLE tbl_files ADD COLUMN IF NOT EXISTS note_body TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_tbl_files_kind ON tbl_files (kind);

-- Backfill defensively (should not exist with NOT NULL + DEFAULT).
UPDATE tbl_files SET kind = 'file' WHERE kind IS NULL OR kind = '';
UPDATE tbl_files SET note_body = '' WHERE note_body IS NULL;