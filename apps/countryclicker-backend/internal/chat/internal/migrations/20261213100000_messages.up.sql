-- A room's chat, ClickPlanet's chat.messages trimmed to one room channel. Personal data: the sender's address and
-- browser next to its text, so the prune deletes every row past the retention (30 days).
CREATE TABLE messages (
    seq        bigserial   NOT NULL,
    id         uuid        PRIMARY KEY,
    room       uuid        NOT NULL,
    guest      uuid        NOT NULL,
    -- The sender's name when it sent it.
    name       text        NOT NULL,
    text       text        NOT NULL,
    ip         text        NOT NULL,
    user_agent text        NOT NULL,
    sent_at    timestamptz NOT NULL
);

CREATE INDEX messages_room_sent_at ON messages (room, sent_at DESC);
CREATE INDEX messages_sent_at ON messages (sent_at);

-- A guest's notice that a message breaks the rules (the DSA's notice and action). The owner reads them with SQL
-- (docs/chat.md). One per message and guest, gone with the message.
CREATE TABLE reports (
    message     uuid        NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    reporter    uuid        NOT NULL,
    reported_at timestamptz NOT NULL,
    PRIMARY KEY (message, reporter)
);
