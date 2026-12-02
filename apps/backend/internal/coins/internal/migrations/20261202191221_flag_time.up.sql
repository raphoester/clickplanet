ALTER TYPE outbox_event ADD VALUE 'coins.v1.FlagTimeBought';

CREATE TYPE time_period AS ENUM ('week', 'month', 'year');

-- Delivered once the flags module answered: holding the credit coins:<id>, or refusing it, its price refunded.
CREATE TABLE flag_time_purchases (
    id         uuid        PRIMARY KEY,
    account_id uuid        NOT NULL,
    period     time_period NOT NULL,
    price      bigint      NOT NULL CHECK (price > 0),
    bought_at  timestamptz NOT NULL,
    delivered  boolean     NOT NULL,
    refunded   boolean     NOT NULL CHECK (delivered OR NOT refunded)
);

CREATE INDEX flag_time_purchases_by_account ON flag_time_purchases (account_id, bought_at DESC);

CREATE TABLE days_played (
    account_id uuid        PRIMARY KEY,
    days       bigint      NOT NULL CHECK (days >= 0),
    decided_at timestamptz NOT NULL
);

UPDATE rules SET rules = jsonb_set(rules, '{flagTime}', '{
    "daysPlayed": 7,
    "offers": [
        {"period": "TIME_PERIOD_WEEK", "price": "19200"},
        {"period": "TIME_PERIOD_MONTH", "price": "48000"},
        {"period": "TIME_PERIOD_YEAR", "price": "288000"}
    ]
}');
