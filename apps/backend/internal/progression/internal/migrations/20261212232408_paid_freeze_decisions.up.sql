-- A decision may outlive the account, or precede the first stats row. The grant
-- names a single paid freeze globally and carries no player identity.
CREATE TABLE paid_freeze_decisions (
    grant_id text PRIMARY KEY,
    outcome  text NOT NULL CHECK (outcome IN ('granted', 'full', 'no_stats'))
);
