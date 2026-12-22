-- A complimentary credit has no payment or order. The operator holds the
-- wallet buyer lock and reuses the same gift key for every retry.
CREATE TABLE wallet_gifts (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id  uuid NOT NULL,
    livemode    boolean NOT NULL,
    gift_key    text NOT NULL CHECK (btrim(gift_key) <> ''),
    delta       integer NOT NULL CHECK (delta > 0),
    reason      text NOT NULL CHECK (btrim(reason) <> ''),
    recorded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (account_id, gift_key)
);
CREATE TRIGGER wallet_gifts_append_only BEFORE UPDATE OR DELETE ON wallet_gifts
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();
