-- Earlier wallets accepted only sandbox orders. Keep the original tax treatment
-- for a Checkout retry even if the configured product tax code changes.
ALTER TABLE wallet_orders
    ADD COLUMN livemode boolean NOT NULL DEFAULT false,
    ADD COLUMN tax_code text NOT NULL DEFAULT '',
    ADD CONSTRAINT wallet_tax_code CHECK (
        (kind='spend' AND tax_code='') OR
        (kind='topup' AND ((NOT livemode AND tax_code='') OR tax_code ~ '^txcd_[0-9]{8}$'))
    );

CREATE TRIGGER wallet_environment BEFORE UPDATE OF livemode, tax_code ON wallet_orders
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();

-- A refund can fail after succeeding. Compensating it and then observing a
-- different refund can revisit the same net total. Only the other reasons
-- are unique per order. Keep the order first for activity lookups.
ALTER TABLE wallet_entries
    ADD COLUMN entry_id bigint GENERATED ALWAYS AS IDENTITY,
    ADD COLUMN refund_delta_cents integer NOT NULL DEFAULT 0,
    DROP CONSTRAINT wallet_entries_pkey,
    ADD PRIMARY KEY (order_id, entry_id);
CREATE UNIQUE INDEX wallet_single_posting ON wallet_entries (order_id, reason) WHERE reason <> 'reversal';

-- Only populate the new column while holding the migration's exclusive lock.
-- Old cumulative amounts increased strictly, even for out-of-order notices.
ALTER TABLE wallet_entries DISABLE TRIGGER wallet_entries_append_only;
WITH changes AS (
    SELECT order_id, entry_id, refunded_cents - lag(refunded_cents, 1, 0)
        OVER (PARTITION BY order_id ORDER BY refunded_cents) AS cents
    FROM wallet_entries WHERE reason='reversal'
)
UPDATE wallet_entries e SET refund_delta_cents=c.cents
FROM changes c WHERE e.order_id=c.order_id AND e.entry_id=c.entry_id;
ALTER TABLE wallet_entries ENABLE TRIGGER wallet_entries_append_only;

ALTER TABLE wallet_entries
    DROP CONSTRAINT wallet_entries_check,
    ADD CONSTRAINT wallet_entries_check CHECK (
        (reason='reversal' AND refunded_cents>=0 AND (
            (refund_delta_cents BETWEEN 1 AND refunded_cents AND delta<=0)
            OR (refund_delta_cents<0 AND delta>=0)))
        OR (refunded_cents=0 AND refund_delta_cents=0 AND (
            (reason='spend' AND delta<0) OR (reason IN ('credit','refund') AND delta>0)))
    );

-- A final fractional sandbox adjustment may have changed only the receipt.
-- There was no ledger timestamp for it, so record the difference at migration.
INSERT INTO wallet_entries (account_id, order_id, reason, delta, refunded_cents, refund_delta_cents, recorded_at)
SELECT o.account_id, o.id, 'reversal', 0, o.refunded_cents, o.refunded_cents - posted.cents, clock_timestamp()
FROM wallet_orders o CROSS JOIN LATERAL (
    SELECT COALESCE(max(refunded_cents), 0) AS cents FROM wallet_entries
    WHERE order_id=o.id AND reason='reversal'
) posted WHERE o.refunded_cents>posted.cents;

-- Prior verifications could reverse funds without a notice or any refund IDs.
-- Keep those totals as a floor. A zero notice means a lost dispute and wins.
ALTER TABLE wallet_reversals ADD COLUMN livemode boolean NOT NULL DEFAULT false;
INSERT INTO wallet_reversals (intent_hash, cents, reversed_at)
SELECT sha256(o.intent::bytea), o.refunded_cents, e.recorded_at
FROM wallet_orders o JOIN wallet_entries e ON e.order_id=o.id AND e.refunded_cents=o.refunded_cents
WHERE o.refunded_cents>0 AND e.reason='reversal'
ON CONFLICT (intent_hash) DO UPDATE SET cents=excluded.cents, reversed_at=excluded.reversed_at
WHERE wallet_reversals.cents>0 AND excluded.cents>wallet_reversals.cents;

-- An untagged charge can predate our payment or belong to another seller.
-- Keep only digests of the provider IDs, scoped to the Stripe environment.
CREATE TABLE wallet_refunds (
    livemode      boolean NOT NULL,
    refund_hash   bytea NOT NULL,
    intent_hash   bytea NOT NULL,
    cents         bigint NOT NULL CHECK (cents>0),
    failed        boolean NOT NULL,
    observed_at   timestamptz NOT NULL,
    PRIMARY KEY (livemode, refund_hash)
);
CREATE INDEX wallet_refunds_intent ON wallet_refunds (intent_hash);

DROP INDEX wallet_reconciliation;
CREATE INDEX wallet_reconciliation ON wallet_orders (check_at) WHERE state IN ('paid','reversed');

CREATE INDEX wallet_paid ON wallet_orders (paid_at)
    WHERE kind='topup' AND livemode AND paid_at IS NOT NULL;
CREATE INDEX wallet_buyer_paid ON wallet_orders (account_id, paid_at)
    WHERE kind='topup' AND livemode AND paid_at IS NOT NULL;
CREATE INDEX wallet_reversal_posted ON wallet_entries (recorded_at) WHERE reason='reversal';
