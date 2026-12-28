ALTER TABLE charges
    ADD COLUMN shield_storage_level smallint NOT NULL DEFAULT 0,
    ADD COLUMN spread_storage_level smallint NOT NULL DEFAULT 0,
    ADD CONSTRAINT charges_shield_storage_level_check CHECK (shield_storage_level BETWEEN 0 AND 3) NOT VALID,
    ADD CONSTRAINT charges_spread_storage_level_check CHECK (spread_storage_level BETWEEN 0 AND 3) NOT VALID;

-- Preserve each set's existing base limits. Other sets inherit the default percentages.
UPDATE rule_sets
SET rules = jsonb_set(jsonb_set(rules,
    '{charges,shield,storage}', '{"levelOneBps":500,"levelTwoBps":1000,"levelThreeBps":1500}'),
    '{charges,spread,storage}', '{"levelOneBps":1250,"levelTwoBps":2500,"levelThreeBps":3750}')
WHERE name = 'default';

-- Start URF with a shared limit even if its own document omits either kind.
UPDATE rule_sets
SET rules = jsonb_set(rules, '{charges}', COALESCE(rules->'charges', '{}'::jsonb) || (
    SELECT jsonb_object_agg(kind, COALESCE(rules->'charges'->kind, '{}'::jsonb)
        || '{"storage":{"levelOneBps":0,"levelTwoBps":0,"levelThreeBps":0}}'::jsonb)
    FROM unnest(ARRAY['shield', 'spread']) AS kinds(kind)
))
WHERE name = 'urf';
