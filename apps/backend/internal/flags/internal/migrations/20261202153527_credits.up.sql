CREATE TYPE credit_source AS ENUM ('coins', 'operator');

-- Flag time an account holds until it uses it on a flag: its grant is then the payment credit:<id> in time_grants.
CREATE TABLE credits (
    id         text          PRIMARY KEY,
    account_id uuid          NOT NULL,
    period     time_period   NOT NULL,
    source     credit_source NOT NULL,
    granted_at timestamptz   NOT NULL,
    used_at    timestamptz
);

CREATE INDEX credits_account ON credits (account_id, granted_at);
