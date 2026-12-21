CREATE TYPE wallet_entry_reason AS ENUM ('credit', 'spend', 'refund', 'reversal', 'flag_withdrawn');

DROP INDEX wallet_single_posting, wallet_reversal_posted;
ALTER TABLE wallet_entries DROP CONSTRAINT wallet_entries_check;
ALTER TABLE wallet_entries ALTER COLUMN reason TYPE wallet_entry_reason USING reason::wallet_entry_reason;

CREATE UNIQUE INDEX wallet_single_posting ON wallet_entries (order_id, reason) WHERE reason <> 'reversal';
CREATE UNIQUE INDEX wallet_one_return ON wallet_entries (order_id) WHERE reason IN ('refund', 'flag_withdrawn');
CREATE INDEX wallet_reversal_posted ON wallet_entries (recorded_at) WHERE reason='reversal';
ALTER TABLE wallet_entries ADD CONSTRAINT wallet_entries_check CHECK (
    (reason='reversal' AND refunded_cents>=0 AND (
        (refund_delta_cents BETWEEN 1 AND refunded_cents AND delta<=0)
        OR (refund_delta_cents<0 AND delta>=0)))
    OR (refunded_cents=0 AND refund_delta_cents=0 AND (
        (reason='spend' AND delta<0) OR (reason IN ('credit','refund','flag_withdrawn') AND delta>0)))
);

CREATE TABLE wallet_direct_returns (
    payment_id text PRIMARY KEY REFERENCES payments(id),
    id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    reason wallet_entry_reason NOT NULL CHECK (reason='flag_withdrawn'),
    delta integer NOT NULL CHECK (delta>0),
    recorded_at timestamptz NOT NULL
);
CREATE TRIGGER wallet_direct_returns_append_only BEFORE UPDATE OR DELETE ON wallet_direct_returns
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();

CREATE TABLE flag_removals (
    target_kind target_kind NOT NULL,
    target text NOT NULL,
    removed_at timestamptz NOT NULL,
    PRIMARY KEY (target_kind, target)
);
