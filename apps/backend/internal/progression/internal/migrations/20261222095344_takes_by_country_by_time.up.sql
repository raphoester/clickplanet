-- Count looks up the newest take and expires the oldest ones for the same account.
-- A live database can build this index concurrently before the rollout.
CREATE INDEX IF NOT EXISTS takes_by_country_takes_account_time ON takes_by_country_takes (account_id, taken_at);
