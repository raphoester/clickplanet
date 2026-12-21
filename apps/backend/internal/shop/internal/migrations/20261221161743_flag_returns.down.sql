DO $$
BEGIN
    IF EXISTS (SELECT FROM wallet_direct_returns) OR EXISTS (SELECT FROM wallet_entries WHERE reason='flag_withdrawn') THEN
        RAISE EXCEPTION 'Cannot discard flag returns';
    END IF;
END $$;
DROP TABLE wallet_direct_returns;
DROP INDEX wallet_single_posting, wallet_one_return, wallet_reversal_posted;
ALTER TABLE wallet_entries DROP CONSTRAINT wallet_entries_check;
ALTER TABLE wallet_entries ALTER COLUMN reason TYPE text USING reason::text;
DROP TYPE wallet_entry_reason;
CREATE UNIQUE INDEX wallet_single_posting ON wallet_entries (order_id, reason) WHERE reason <> 'reversal';
CREATE INDEX wallet_reversal_posted ON wallet_entries (recorded_at) WHERE reason='reversal';
ALTER TABLE wallet_entries ADD CONSTRAINT wallet_entries_check CHECK (
    (reason='reversal' AND refunded_cents>=0 AND (
        (refund_delta_cents BETWEEN 1 AND refunded_cents AND delta<=0)
        OR (refund_delta_cents<0 AND delta>=0)))
    OR (refunded_cents=0 AND refund_delta_cents=0 AND (
        (reason='spend' AND delta<0) OR (reason IN ('credit','refund') AND delta>0)))
);
DROP TABLE flag_removals;
