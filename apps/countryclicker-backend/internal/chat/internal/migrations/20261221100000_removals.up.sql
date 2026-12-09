-- A message the operator took out of the chat, ClickPlanet's chat.removals. The message's row stays, as evidence: a
-- removal only takes it out of what anybody is shown. The operator inserts it by hand (docs/chat.md); seq is the order
-- the server tells the open pages in. Gone with its message at the retention.
CREATE TABLE removals (
    seq        bigserial   NOT NULL UNIQUE,
    message    uuid        PRIMARY KEY REFERENCES messages (id) ON DELETE CASCADE,
    removed_at timestamptz NOT NULL DEFAULT now()
);
