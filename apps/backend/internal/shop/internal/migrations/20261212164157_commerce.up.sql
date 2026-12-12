CREATE INDEX payments_paid ON payments (paid_at) WHERE amount > 0;
CREATE INDEX payments_buyer_paid ON payments (account_id, paid_at) WHERE amount > 0;
CREATE INDEX payments_order_paid ON payments (account_id, agreed_at, plan, target_kind, target, paid_at)
    WHERE amount > 0 AND plan <> 'week';
CREATE INDEX cosmetic_orders_paid ON cosmetic_orders (paid_at) WHERE state IN ('paid', 'reversed');
CREATE INDEX cosmetic_orders_buyer_paid ON cosmetic_orders (account_id, paid_at) WHERE state IN ('paid', 'reversed');

CREATE TABLE commerce_inputs (
    currency       text        NOT NULL CHECK (currency ~ '^[a-z]{3}$'),
    month_start    date        NOT NULL CHECK (extract(day FROM month_start) = 1),
    cost_names     text[]      NOT NULL,
    cost_amounts   bigint[]    NOT NULL,
    costs_complete boolean     NOT NULL,
    net_settlement bigint,
    revision       integer     NOT NULL DEFAULT 1,
    operator_id    uuid        NOT NULL,
    updated_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (currency, month_start),
    CHECK (cardinality(cost_names) = cardinality(cost_amounts)),
    CHECK (cardinality(cost_names) <= 20 AND 0 <= ALL (cost_amounts)),
    CHECK (NOT costs_complete OR cardinality(cost_names) > 0)
);
