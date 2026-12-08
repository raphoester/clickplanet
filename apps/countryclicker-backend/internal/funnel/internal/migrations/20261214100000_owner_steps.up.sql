-- The room owner's controls: stopped_countdown, restarted_countdown, started_now, changed_settings.
ALTER TYPE step ADD VALUE IF NOT EXISTS 'stopped_countdown';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'restarted_countdown';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'started_now';
ALTER TYPE step ADD VALUE IF NOT EXISTS 'changed_settings';
