CREATE TABLE ledger_forgetting (
    singleton  boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    forgetting bigint  NOT NULL CHECK (forgetting > 0)
);
