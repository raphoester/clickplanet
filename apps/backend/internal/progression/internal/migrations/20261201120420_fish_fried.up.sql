ALTER TABLE stats ADD COLUMN IF NOT EXISTS fish_fried bigint NOT NULL DEFAULT 0 CHECK (fish_fried >= 0);
