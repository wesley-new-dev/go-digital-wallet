ALTER TABLE transfers
ADD COLUMN metadata JSONB NOT NULL DEFAULT '{}'::jsonb
CHECK (jsonb_typeof(metadata) = 'object');

CREATE INDEX idx_transfers_metadata_gin ON transfers USING GIN (metadata);