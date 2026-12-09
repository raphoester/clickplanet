-- Every attack told gets an id: the push alerts sent for it name it.
ALTER TABLE attack_pings ADD COLUMN id uuid NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE attack_pings ALTER COLUMN id DROP DEFAULT;
ALTER TABLE attack_pings ADD CONSTRAINT attack_pings_id_key UNIQUE (id);

CREATE TYPE device AS ENUM ('android', 'iphone', 'desktop', 'other');

-- A browser subscribed to its account's flag's attacks. flag NULL: the account never pledged one, or plays for a sold
-- flag the alerts never heard, which no attack names.
CREATE TABLE push_subscriptions (
    id         uuid        PRIMARY KEY,
    account_id uuid        NOT NULL,
    endpoint   text        NOT NULL UNIQUE,
    p256dh     text        NOT NULL,
    auth       text        NOT NULL,
    device     device      NOT NULL,
    flag       text,
    language   text        NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE INDEX push_subscriptions_account_id ON push_subscriptions (account_id);
CREATE INDEX push_subscriptions_flag ON push_subscriptions (flag);

-- An alert the push service took for one browser, and the first tap on it. account_id NULL: the account was deleted.
-- ping_id names the attack_pings row, with no foreign key: a send is a measure, never lost to a ping kept once.
CREATE TABLE push_sends (
    id         uuid        PRIMARY KEY,
    account_id uuid,
    device     device      NOT NULL,
    ping_id    uuid        NOT NULL,
    sent_at    timestamptz NOT NULL,
    opened_at  timestamptz
);

CREATE INDEX push_sends_account_id ON push_sends (account_id);
CREATE INDEX push_sends_sent_at ON push_sends (sent_at);
