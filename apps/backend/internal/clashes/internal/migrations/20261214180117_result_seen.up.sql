-- A player's end of a clash is shown once, on any device: the page asks for the ends not seen.
ALTER TABLE players ADD COLUMN result_seen boolean NOT NULL DEFAULT false;

CREATE INDEX players_unseen ON players (account_id) WHERE NOT result_seen AND NOT waiting;
