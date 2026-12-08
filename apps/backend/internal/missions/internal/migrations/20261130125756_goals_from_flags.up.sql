-- NULL: a day counted before this column, which counted no takes from flags.
ALTER TABLE flag_days ADD COLUMN takes_from_flags bigint CHECK (takes_from_flags >= 0);

UPDATE rules SET rules = jsonb_set(rules, '{flagMissions,mostGoal}', '5000');
