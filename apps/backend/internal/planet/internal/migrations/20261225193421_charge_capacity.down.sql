UPDATE rule_sets SET rules = rules #- '{charges,shield,storage}' #- '{charges,spread,storage}';
ALTER TABLE charges DROP COLUMN shield_storage_level, DROP COLUMN spread_storage_level;
