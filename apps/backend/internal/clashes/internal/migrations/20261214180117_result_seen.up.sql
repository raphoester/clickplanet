ALTER TABLE players ADD COLUMN result_seen boolean NOT NULL DEFAULT false;

CREATE INDEX players_unseen ON players (account_id) WHERE NOT result_seen AND NOT waiting;
