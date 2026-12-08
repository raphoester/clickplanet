UPDATE rules SET rules = rules #- '{flagMissions,mostGoal}';

ALTER TABLE flag_days DROP COLUMN takes_from_flags;
