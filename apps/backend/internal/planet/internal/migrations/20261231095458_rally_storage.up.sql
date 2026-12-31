ALTER TABLE charges
    ADD COLUMN rally_storage_level smallint NOT NULL DEFAULT 0,
    ADD CONSTRAINT charges_rally_storage_level_check CHECK (rally_storage_level BETWEEN 0 AND 3) NOT VALID;

-- Round up to grant one whole slot per level at the operator's current base, up to double the base.
WITH rally AS (
    SELECT (rules #>> '{charges,rally,held}')::numeric AS base FROM rule_sets WHERE name = 'default'
)
UPDATE rule_sets SET rules = jsonb_set(rules, '{charges,rally,storage}', jsonb_build_object(
    'levelOneBps', least(10000, ceil(10000 / base)),
    'levelTwoBps', least(10000, ceil(20000 / base)),
    'levelThreeBps', least(10000, ceil(30000 / base))
))
FROM rally WHERE name = 'default';

-- URF suspends every storage upgrade, even when it inherits all other rally settings.
UPDATE rule_sets SET rules = jsonb_set(rules, '{charges}', COALESCE(rules->'charges', '{}'::jsonb) ||
    jsonb_build_object('rally', COALESCE(rules #> '{charges,rally}', '{}'::jsonb)
        || '{"storage":{"levelOneBps":0,"levelTwoBps":0,"levelThreeBps":0}}'::jsonb))
WHERE name = 'urf';
