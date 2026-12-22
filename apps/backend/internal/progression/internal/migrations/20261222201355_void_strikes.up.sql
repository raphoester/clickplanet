ALTER TABLE stats
    ADD COLUMN void_strikes bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT nonnegative_void_strikes CHECK (void_strikes >= 0) NOT VALID;
