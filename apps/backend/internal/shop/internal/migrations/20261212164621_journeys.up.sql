-- Short-lived, pseudonymous observations. No receipt, URL, IP, user agent or account id.
CREATE TABLE journey_events (
    account_hash bytea NOT NULL,
    event_id uuid NOT NULL,
    journey_id uuid NOT NULL,
    received_at timestamptz NOT NULL,
    day date GENERATED ALWAYS AS ((received_at AT TIME ZONE 'UTC')::date) STORED,
    event text NOT NULL,
    product text NOT NULL,
    entry text NOT NULL,
    device text NOT NULL,
    source text NOT NULL,
    experiment text NOT NULL,
    promo boolean,
    tenure text NOT NULL,
    account_type text NOT NULL,
    PRIMARY KEY (account_hash, event_id)
);
CREATE UNIQUE INDEX journey_active ON journey_events (day, account_hash) WHERE event = 'eligible';
CREATE INDEX journey_window ON journey_events (received_at);
CREATE INDEX journey_returns ON journey_events (journey_id, received_at) WHERE event = 'auth_return';

-- Charge both quotas in the insert's transaction. The empty key is the whole site's budget.
CREATE TABLE journey_budgets (
    day date NOT NULL,
    account_hash bytea NOT NULL,
    reports integer NOT NULL,
    PRIMARY KEY (day, account_hash),
    CONSTRAINT journey_daily_limit CHECK (reports <= CASE WHEN account_hash = ''::bytea THEN 50000 ELSE 200 END)
);

CREATE INDEX journey_checkout_window ON checkouts (opened_at);
CREATE INDEX journey_cosmetic_window ON cosmetic_orders (opened_at) WHERE session_id IS NOT NULL;
