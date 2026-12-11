CREATE TYPE guide AS ENUM (
    'leaderboard', 'fortify', 'bonus_won', 'bonus_used', 'recruiter_welcome', 'mission', 'battle', 'battle_teaser',
    'round', 'streak', 'streak_freeze', 'world_grew', 'clip', 'flag_played', 'video_loss', 'flag_submission', 'flag_row'
);

CREATE TABLE marks (
    account_id uuid        NOT NULL,
    guide      guide       NOT NULL,
    key        text        NOT NULL,
    marked_at  timestamptz NOT NULL,
    PRIMARY KEY (account_id, guide, key)
);
