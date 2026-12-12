CREATE TABLE season_moves (
    account_id uuid NOT NULL,
    season_id text CHECK (season_id <> ''),
    moved_at timestamptz NOT NULL,
    flag text NOT NULL CHECK (flag <> ''),
    UNIQUE (account_id, season_id)
);

-- Earlier offers did not know the season. Preserve every move, even several in one season.
INSERT INTO season_moves (account_id, moved_at, flag)
SELECT account_id, decided_at, flag FROM move_offers WHERE state = 'moved';

-- The previous writer could persist a batch before marking the offer moved. Use
-- the account/kind/country index to find evidence even after a later dismissal.
INSERT INTO season_moves (account_id, moved_at, flag)
SELECT offer.account_id, batch.moved_at, offer.flag
FROM move_offers offer
CROSS JOIN LATERAL (
    SELECT max(taken_at) AS moved_at
    FROM ledger_events
    WHERE account = offer.account_id AND kind = 'move' AND country = offer.flag AND tile > 0
) batch
WHERE offer.state <> 'moved' AND batch.moved_at IS NOT NULL;
