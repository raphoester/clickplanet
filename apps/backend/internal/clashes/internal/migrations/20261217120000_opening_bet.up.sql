ALTER TABLE clashes ADD COLUMN opening_bet integer NOT NULL DEFAULT 0 CHECK (opening_bet BETWEEN 0 AND 1000);

-- Older rooms only recorded the organiser's latest bet.
UPDATE clashes c SET opening_bet = p.count
FROM players p
WHERE c.clash_id = p.clash_id AND c.organiser_id = p.account_id AND c.phase IN ('open', 'locking', 'reopening');
