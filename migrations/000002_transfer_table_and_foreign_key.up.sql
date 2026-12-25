ALTER TABLE wallets
ADD COLUMN user_id UUID NOT NULL
    REFERENCES users(id) ON DELETE RESTRICT;

ALTER TABLE users
    ALTER COLUMN id SET DEFAULT uuidv7();

ALTER TABLE wallets
    ALTER COLUMN id SET DEFAULT uuidv7();

CREATE TABLE transfers (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    wallet_from UUID NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    wallet_to UUID NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    amount NUMERIC(12, 2) NOT NULL,
    currency TEXT NOT NULL CHECK (char_length(currency) = 3),
    happened_at TIMESTAMPTZ NOT NULL
);