CREATE INDEX clashes_opened_at ON clashes (opened_at) WHERE phase = 'open' AND kind = 'real';
