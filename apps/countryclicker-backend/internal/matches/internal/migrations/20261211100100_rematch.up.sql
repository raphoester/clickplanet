-- A rematch's lobby counts down this long, from its first press.
ALTER TABLE rules ADD COLUMN rematch_countdown interval NOT NULL DEFAULT interval '20 seconds'
    CHECK (rematch_countdown >= interval '0');
ALTER TABLE rules ALTER COLUMN rematch_countdown DROP DEFAULT;

-- A row of rooms is a match: a room plays one, then each rematch, under its first match's id. An ended match stays
-- while its result shows.
ALTER TABLE rooms ADD COLUMN room uuid;
UPDATE rooms SET room = id;
ALTER TABLE rooms ALTER COLUMN room SET NOT NULL;
ALTER TABLE rooms ADD COLUMN rematch_countdown interval NOT NULL DEFAULT interval '20 seconds';
ALTER TABLE rooms ALTER COLUMN rematch_countdown DROP DEFAULT;
