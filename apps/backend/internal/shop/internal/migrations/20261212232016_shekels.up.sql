-- A single namespace for a buyer's idempotency keys, including across top-ups and spends.
-- The client UUID is never the provider or downstream grant key.
CREATE TABLE wallet_orders (
    id              uuid PRIMARY KEY,
    account_id      uuid NOT NULL,
    request_id      uuid NOT NULL,
    agreed_at       timestamptz NOT NULL,
    kind            text NOT NULL CHECK (kind IN ('topup','spend')),
    sku             text NOT NULL,
    quantity        integer NOT NULL CHECK (quantity BETWEEN 1 AND 1875),
    cents           integer NOT NULL DEFAULT 0,
    source          text NOT NULL DEFAULT '',
    submission      text NOT NULL DEFAULT '',
    flag            text NOT NULL DEFAULT '',
    items           jsonb,
    state           text NOT NULL,
    check_at        timestamptz NOT NULL,
    revoking        boolean NOT NULL DEFAULT false CHECK (NOT revoking OR (state='processing' AND submission<>'')),
    session_id      text UNIQUE,
    intent          text UNIQUE,
    paid_at         timestamptz,
    refunded_cents  integer NOT NULL DEFAULT 0 CHECK (refunded_cents BETWEEN 0 AND cents),
    UNIQUE (account_id, request_id),
    UNIQUE (account_id, id),
    CHECK (
        (kind='topup' AND cents>0 AND submission='' AND flag='' AND items IS NULL
          AND state IN ('pending','processing','paid','reversed','expired','failed')
          AND (paid_at IS NOT NULL) = (state IN ('paid','reversed'))
          AND (paid_at IS NULL OR (session_id IS NOT NULL AND intent IS NOT NULL))
          AND (state='reversed') = (refunded_cents=cents))
        OR
        (kind='spend' AND cents=0 AND sku<>'' AND session_id IS NULL AND intent IS NULL AND paid_at IS NULL
          AND state IN ('processing','delivered','refunded') AND (submission='' OR flag='')
          AND (items IS NULL OR (state='delivered' AND jsonb_array_length(items)>0)))
    )
);
CREATE INDEX wallet_recent ON wallet_orders (account_id, agreed_at DESC, id DESC);
CREATE INDEX wallet_recovery ON wallet_orders (check_at) WHERE state IN ('pending','processing');
CREATE INDEX wallet_reconciliation ON wallet_orders (check_at) WHERE state='paid';
CREATE INDEX wallet_submissions ON wallet_orders (submission) WHERE submission<>'';

-- Another tab can resume the same open pack. Its retry key must still resolve
-- to the first checkout after that checkout settles or expires.
CREATE TABLE wallet_requests (
    account_id uuid NOT NULL,
    request_id uuid NOT NULL,
    order_id   uuid NOT NULL,
    PRIMARY KEY (account_id, request_id),
    FOREIGN KEY (account_id, order_id) REFERENCES wallet_orders (account_id, id)
);
CREATE UNIQUE INDEX wallet_open_quote ON wallet_orders (account_id, quantity, cents, sku)
    WHERE kind='topup' AND state IN ('pending','processing');

-- A rejection can race the gap between a successful preflight and its debit.
CREATE TABLE wallet_rejections (
    submission  text PRIMARY KEY,
    rejected_at timestamptz NOT NULL
);

-- The balance is the sum of immutable entries. A cumulative partial refund only posts
-- the additional units revoked, never an update to a previous posting.
CREATE TABLE wallet_entries (
    account_id      uuid NOT NULL,
    order_id        uuid NOT NULL,
    reason          text NOT NULL,
    refunded_cents  integer NOT NULL DEFAULT 0,
    delta           integer NOT NULL,
    recorded_at     timestamptz NOT NULL,
    PRIMARY KEY (order_id, reason, refunded_cents),
    FOREIGN KEY (account_id, order_id) REFERENCES wallet_orders (account_id, id),
    CHECK (
        (reason='reversal' AND delta<0 AND refunded_cents>0)
        OR (reason='spend' AND delta<0 AND refunded_cents=0)
        OR (reason IN ('credit','refund') AND delta>0 AND refunded_cents=0)
    )
);
CREATE INDEX wallet_balance ON wallet_entries (account_id) INCLUDE (delta);

-- Unknown test intents can be another business's. Keep only the digest until settlement.
CREATE TABLE wallet_reversals (
    intent_hash bytea PRIMARY KEY,
    cents       bigint NOT NULL CHECK (cents>=0),
    reversed_at timestamptz NOT NULL
);

ALTER TABLE cosmetic_items
    DROP CONSTRAINT cosmetic_items_one_source,
    ADD COLUMN wallet_order_id uuid,
    ADD CONSTRAINT cosmetic_items_wallet_fk FOREIGN KEY (account_id, wallet_order_id)
        REFERENCES wallet_orders (account_id, id),
    ADD CONSTRAINT cosmetic_items_one_source CHECK (num_nonnulls(order_id, gift_product_id, wallet_order_id)=1);

-- Provider state and retry deadlines can advance, but a historical quote or
-- posting can only be corrected by appending a compensating entry.
CREATE FUNCTION keep_wallet_history() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'Cannot change wallet terms or postings';
END $$;
CREATE TRIGGER wallet_entries_append_only BEFORE UPDATE OR DELETE ON wallet_entries
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();
CREATE TRIGGER wallet_terms BEFORE DELETE OR UPDATE OF id, account_id, request_id, agreed_at,
    kind, sku, quantity, cents, source, submission, flag, items ON wallet_orders
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();
