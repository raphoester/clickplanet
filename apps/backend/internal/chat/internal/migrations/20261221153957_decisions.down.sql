DROP INDEX moderation_removal_key;
ALTER TABLE judgements DROP COLUMN decision_id;
ALTER TABLE judgements DROP COLUMN mute_id, DROP COLUMN reversed;
ALTER TABLE removals DROP COLUMN decision_id;
ALTER TABLE moderation DROP COLUMN corrected_step;
ALTER TABLE moderation DROP COLUMN decision_id, DROP COLUMN reversed;
CREATE UNIQUE INDEX moderation_removal_key ON moderation (message_id) WHERE action='removal';
