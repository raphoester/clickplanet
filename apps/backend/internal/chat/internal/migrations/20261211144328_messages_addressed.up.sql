CREATE INDEX messages_addressed_sent_at ON messages (sent_at) WHERE ip <> '';
