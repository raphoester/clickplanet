CREATE TABLE cosmetic_orders (
    id          uuid PRIMARY KEY,
    account_id  uuid NOT NULL,
    product_id  text NOT NULL,
    price_id    text NOT NULL,
    amount      bigint NOT NULL CHECK (amount > 0),
    currency    text NOT NULL,
    items       jsonb NOT NULL CHECK (jsonb_array_length(items) > 0),
    country     text NOT NULL,
    season      text NOT NULL,
    starts_at   timestamptz,
    ends_at     timestamptz,
    source      text NOT NULL,
    agreed_at   timestamptz NOT NULL,
    session_id  text UNIQUE,
    opened_at   timestamptz,
    intent      text UNIQUE,
    state       text NOT NULL CHECK (state IN ('pending', 'processing', 'paid', 'failed', 'expired', 'reversed')),
    paid_at     timestamptz,
    reversed_at timestamptz,
    check_at    timestamptz NOT NULL,
    UNIQUE (id, account_id)
);

CREATE INDEX cosmetic_inventory ON cosmetic_orders (account_id, agreed_at) WHERE state IN ('paid', 'pending', 'processing');
CREATE UNIQUE INDEX cosmetic_checkout ON cosmetic_orders (account_id, product_id)
    WHERE state IN ('pending', 'processing');
CREATE INDEX cosmetic_recovery ON cosmetic_orders (check_at)
    WHERE state IN ('pending', 'processing');

-- The same row reserves an item, then grants it once its order is paid.
-- Removing the row frees the item and takes it off without destroying the order's snapshot.
CREATE TABLE cosmetic_items (
    account_id uuid NOT NULL,
    item_id    text NOT NULL,
    slot       text NOT NULL CHECK (slot IN ('nameplate', 'frame', 'emote_pack', 'badge')),
    order_id   uuid NOT NULL,
    worn       boolean NOT NULL DEFAULT false,
    PRIMARY KEY (account_id, item_id),
    FOREIGN KEY (order_id, account_id) REFERENCES cosmetic_orders (id, account_id)
);

CREATE UNIQUE INDEX cosmetic_worn ON cosmetic_items (account_id, slot) WHERE worn;
CREATE INDEX cosmetic_grant ON cosmetic_items (order_id);

-- A reversal can be the first event for an intent, before we know whose payment it was.
CREATE TABLE cosmetic_reversals (
    intent_hash bytea PRIMARY KEY,
    reversed_at timestamptz NOT NULL
);
