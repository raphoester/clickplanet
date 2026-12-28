UPDATE rule_sets SET rules = rules
    #- '{charges,enclose,storage}' #- '{charges,refill,storage}' #- '{charges,virus,storage}'
    #- '{charges,trap,storage}' #- '{charges,bomb,storage}' #- '{charges,mine,storage}';

UPDATE rule_sets SET rules = jsonb_set(rules, '{charges,spread,clicks}', '8')
WHERE name = 'default' AND rules #> '{charges,spread,clicks}' = '16'::jsonb;

ALTER TABLE charges
    DROP COLUMN enclose_storage_level, DROP COLUMN refill_storage_level,
    DROP COLUMN virus_storage_level, DROP COLUMN trap_storage_level,
    DROP COLUMN bomb_storage_level, DROP COLUMN mine_storage_level;
