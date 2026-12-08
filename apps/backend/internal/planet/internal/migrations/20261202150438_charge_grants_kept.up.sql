ALTER TABLE charge_grants ADD COLUMN kept integer NOT NULL DEFAULT 0 CHECK (kept >= 0);
ALTER TABLE charge_grants ALTER COLUMN kept DROP DEFAULT;
