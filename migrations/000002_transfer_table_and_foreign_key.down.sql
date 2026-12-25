DROP TABLE IF EXISTS transfers;

ALTER TABLE wallets
    ALTER COLUMN id SET DEFAULT gen_random_uuid();

ALTER TABLE users
    ALTER COLUMN id SET DEFAULT gen_random_uuid();

ALTER TABLE wallets
    DROP COLUMN IF EXISTS user_id;