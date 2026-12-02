ALTER TYPE entry_source ADD VALUE 'purchase';
ALTER TYPE entry_source ADD VALUE 'refund';

CREATE TYPE bonus_kind AS ENUM (
    'refill', 'spread_clicks', 'bomb', 'enclose_clicks', 'shields', 'virus', 'mine', 'rally', 'trap'
);

CREATE TABLE purchases (
    id         uuid        PRIMARY KEY,
    account_id uuid        NOT NULL,
    kind       bonus_kind  NOT NULL,
    quantity   integer     NOT NULL CHECK (quantity > 0),
    price      bigint      NOT NULL CHECK (price > 0),
    bought_at  timestamptz NOT NULL,
    delivered  boolean     NOT NULL,
    kept       integer     NOT NULL CHECK (kept >= 0 AND kept <= quantity),
    refunded   bigint      NOT NULL CHECK (refunded >= 0 AND refunded <= price)
);

CREATE INDEX purchases_by_account ON purchases (account_id, bought_at DESC);

-- BonusBought waits here with the debit until Redis takes it: a purchase paid is a purchase delivered or refunded.
CREATE TYPE outbox_event AS ENUM ('coins.v1.BonusBought');

CREATE TABLE outbox (
    position bigserial    PRIMARY KEY,
    event    outbox_event NOT NULL,
    payload  bytea        NOT NULL
);
