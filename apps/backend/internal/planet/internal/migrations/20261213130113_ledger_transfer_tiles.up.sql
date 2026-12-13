CREATE INDEX IF NOT EXISTS ledger_events_tile_transfer ON ledger_events USING gin (payload jsonb_path_ops)
    WHERE kind = 'transfer';
