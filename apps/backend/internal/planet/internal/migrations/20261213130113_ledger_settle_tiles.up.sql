CREATE INDEX IF NOT EXISTS ledger_events_tile_settle ON ledger_events USING gin (payload jsonb_path_ops)
    WHERE kind = 'settle';
