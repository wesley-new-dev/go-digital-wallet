ALTER TABLE users
DROP CONSTRAINT IF EXISTS users_full_name_check;

ALTER TABLE users
ADD CONSTRAINT chk_user_full_name_length
CHECK (char_length(btrim(full_name)) BETWEEN 2 AND 120);

ALTER TABLE users
ADD CONSTRAINT chk_user_email_not_blank
CHECK (btrim(email) <> '');

ALTER TABLE users
ADD CONSTRAINT chk_user_email_normalized
CHECK (email = lower(btrim(email)));

ALTER TABLE wallets
ADD CONSTRAINT chk_wallets_balance_positive
CHECK (balance >= 0);

ALTER TABLE wallets
ADD CONSTRAINT uq_wallets_user_currency
UNIQUE (user_id, currency);

ALTER TABLE wallets
ADD CONSTRAINT chk_wallets_currency_normalized
CHECK (currency = upper(btrim(currency)) AND char_length(currency) = 3);

ALTER TABLE transfers
ADD CONSTRAINT chk_transfers_amount_positive
CHECK (amount > 0);

ALTER TABLE transfers
ADD CONSTRAINT chk_transfers_distinct_wallets
CHECK (wallet_from <> wallet_to);

ALTER TABLE transfers
ADD CONSTRAINT chk_transfers_currency_normalized
CHECK (currency = upper(btrim(currency)) AND char_length(currency) = 3);