-- The browser's own prompt, shown after a yes once the alerts are sent: allowed or blocked.
ALTER TYPE push_ask_step ADD VALUE 'granted';
ALTER TYPE push_ask_step ADD VALUE 'denied';

-- A step of the one ask again of an account whose yes no browser answer followed (the fake door's yes, or a prompt
-- closed): counted apart.
ALTER TABLE push_asks ADD COLUMN reask boolean NOT NULL DEFAULT false;
