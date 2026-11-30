-- A text's word and how sure its reading is, from 0 to 1; a swastika's are '' and 0.
ALTER TYPE graffiti_kind ADD VALUE IF NOT EXISTS 'text';
ALTER TABLE graffiti ADD COLUMN word text NOT NULL DEFAULT '' CHECK (length(word) <= 64);
ALTER TABLE graffiti ADD COLUMN confidence double precision NOT NULL DEFAULT 0 CHECK (confidence >= 0 AND confidence <= 1);
