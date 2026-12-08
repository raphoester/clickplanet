ALTER TABLE ledger_forgotten ADD COLUMN from_position bigint NOT NULL DEFAULT 0 CHECK (from_position >= 0);
ALTER TABLE ledger_forgotten_accounts ADD COLUMN from_position bigint NOT NULL DEFAULT 0 CHECK (from_position >= 0);
