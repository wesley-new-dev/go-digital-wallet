DROP INDEX IF EXISTS idx_transfers_metadata_gin;

ALTER TABLE transfers
DROP COLUMN IF EXISTS metadata;