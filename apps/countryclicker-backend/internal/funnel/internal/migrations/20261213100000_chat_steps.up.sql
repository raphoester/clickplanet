-- chat_message: a guest's first chat message in a match, in its lobby, while it plays or under its result.
ALTER TYPE step ADD VALUE IF NOT EXISTS 'chat_message';
