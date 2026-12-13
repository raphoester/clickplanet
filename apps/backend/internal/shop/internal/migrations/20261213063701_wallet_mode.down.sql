-- Older writers would treat live funds as test funds and lose the original
-- Checkout parameters of a taxable sandbox order.
DO $$
BEGIN
    IF EXISTS (SELECT FROM wallet_orders WHERE livemode OR tax_code <> '')
        OR EXISTS (SELECT FROM wallet_reversals WHERE livemode) THEN
        RAISE EXCEPTION 'Cannot remove mode or tax evidence from Shekel orders';
    END IF;
    IF EXISTS (SELECT FROM wallet_entries WHERE delta=0) THEN
        RAISE EXCEPTION 'Cannot discard fractional Shekel refunds';
    END IF;
    IF EXISTS (SELECT FROM wallet_refunds) OR EXISTS (SELECT FROM wallet_entries WHERE refund_delta_cents<0) THEN
        RAISE EXCEPTION 'Cannot discard Shekel refund evidence or corrections';
    END IF;
END $$;

DROP TABLE wallet_refunds;
ALTER TABLE wallet_reversals DROP COLUMN livemode;
DROP INDEX wallet_reversal_posted, wallet_buyer_paid, wallet_paid, wallet_single_posting, wallet_reconciliation;
CREATE INDEX wallet_reconciliation ON wallet_orders (check_at) WHERE state='paid';

ALTER TABLE wallet_entries
    DROP CONSTRAINT wallet_entries_pkey,
    DROP CONSTRAINT wallet_entries_check,
    DROP COLUMN entry_id,
    DROP COLUMN refund_delta_cents,
    ADD PRIMARY KEY (order_id, reason, refunded_cents),
    ADD CONSTRAINT wallet_entries_check CHECK (
        (reason='reversal' AND delta<0 AND refunded_cents>0)
        OR (reason='spend' AND delta<0 AND refunded_cents=0)
        OR (reason IN ('credit','refund') AND delta>0 AND refunded_cents=0)
    );

DROP TRIGGER wallet_environment ON wallet_orders;
ALTER TABLE wallet_orders DROP COLUMN tax_code, DROP COLUMN livemode;
