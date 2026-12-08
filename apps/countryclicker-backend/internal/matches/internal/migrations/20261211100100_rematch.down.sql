DELETE FROM rooms WHERE id <> room;
ALTER TABLE rooms DROP COLUMN rematch_countdown;
ALTER TABLE rooms DROP COLUMN room;
ALTER TABLE rules DROP COLUMN rematch_countdown;
