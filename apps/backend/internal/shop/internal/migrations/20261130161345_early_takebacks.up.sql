-- The subscription an invoice was paid for: a refused payment cancels it, whether the subscription's own event came
-- first or not. Null for a week, and for the payments kept before.
ALTER TABLE payments ADD COLUMN subscription text;

-- A refund in full or a dispute lost heard before any payment of its intent: the payment, if it is told later, is kept
-- taken back and buys nothing. Most are the Stripe account's other sales, whose payments never come: each is
-- forgotten 30 days after it was decided, as Stripe sends no event older than that.
CREATE TABLE early_takebacks (
    intent     text        PRIMARY KEY,
    decided_at timestamptz NOT NULL
);

CREATE INDEX early_takebacks_decided ON early_takebacks (decided_at);
