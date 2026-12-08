CREATE TABLE ledger_forgotten_untold (
    position bigint PRIMARY KEY CHECK (position >= 0)
);
