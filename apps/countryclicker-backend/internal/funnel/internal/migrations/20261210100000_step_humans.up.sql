-- The guests in the step's match: 1 for a match against bots alone. The steps kept before rooms were shared were all
-- solo.
ALTER TABLE steps ADD COLUMN humans smallint NOT NULL DEFAULT 1 CHECK (humans >= 1);
ALTER TABLE steps ALTER COLUMN humans DROP DEFAULT;
