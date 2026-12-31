UPDATE rule_sets SET rules = rules #- '{charges,rally,storage}' WHERE rules #> '{charges,rally,storage}' IS NOT NULL;

ALTER TABLE charges DROP COLUMN rally_storage_level;
