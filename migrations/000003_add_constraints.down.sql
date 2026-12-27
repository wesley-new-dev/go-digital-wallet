ALTER TABLE transfers
DROP CONSTRAINT IF EXISTS chk_transfers_currency_normalized;

ALTER TABLE transfers
DROP CONSTRAINT IF EXISTS chk_transfers_distinct_wallets;

ALTER TABLE transfers
DROP CONSTRAINT IF EXISTS chk_transfers_amount_positive;

ALTER TABLE wallets
DROP CONSTRAINT IF EXISTS chk_wallets_currency_normalized;

ALTER TABLE wallets
DROP CONSTRAINT IF EXISTS uq_wallets_user_currency;

ALTER TABLE wallets
DROP CONSTRAINT IF EXISTS chk_wallets_balance_positive;

ALTER TABLE users
DROP CONSTRAINT IF EXISTS chk_user_email_normalized;

ALTER TABLE users
DROP CONSTRAINT IF EXISTS chk_user_email_not_blank;

ALTER TABLE users
DROP CONSTRAINT IF EXISTS chk_user_full_name_length;

ALTER TABLE users
ADD CONSTRAINT users_full_name_check
CHECK (char_length(full_name) BETWEEN 2 AND 120);