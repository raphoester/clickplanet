ALTER TABLE charges
    ADD COLUMN enclose_storage_level smallint NOT NULL DEFAULT 0,
    ADD COLUMN refill_storage_level smallint NOT NULL DEFAULT 0,
    ADD COLUMN virus_storage_level smallint NOT NULL DEFAULT 0,
    ADD COLUMN trap_storage_level smallint NOT NULL DEFAULT 0,
    ADD COLUMN bomb_storage_level smallint NOT NULL DEFAULT 0,
    ADD COLUMN mine_storage_level smallint NOT NULL DEFAULT 0,
    ADD CONSTRAINT charges_storage_levels_check CHECK (
        enclose_storage_level BETWEEN 0 AND 3 AND refill_storage_level BETWEEN 0 AND 3 AND
        virus_storage_level BETWEEN 0 AND 3 AND trap_storage_level BETWEEN 0 AND 3 AND
        bomb_storage_level BETWEEN 0 AND 3 AND mine_storage_level BETWEEN 0 AND 3
    ) NOT VALID;

-- Preserve explicit battle limits and any larger operator value.
UPDATE rule_sets SET rules = jsonb_set(rules, '{charges,spread,clicks}', '16')
WHERE name = 'default' AND (rules #>> '{charges,spread,clicks}')::bigint < 16;

-- Seed each percentage from the operator's actual stack. Rounding up in basis
-- points offsets the wallet's whole-slot rounding down. Only level 1 goes on sale.
WITH sizes AS (
    SELECT kind, (rules->'charges'->kind->>'held')::numeric AS base
    FROM rule_sets, unnest(ARRAY['enclose','refill','virus','trap','bomb','mine']) AS kinds(kind)
    WHERE name = 'default'
)
UPDATE rule_sets
SET rules = jsonb_set(rules, '{charges}', COALESCE(rules->'charges', '{}'::jsonb) || (
    SELECT jsonb_object_agg(kind, COALESCE(rules->'charges'->kind, '{}'::jsonb)
        || jsonb_build_object('storage', jsonb_build_object(
            'levelOneBps', CASE WHEN name = 'urf' THEN 0 ELSE least(10000, ceil(10000 / base)) END,
            'levelTwoBps', CASE WHEN name = 'urf' THEN 0 ELSE least(10000, ceil(20000 / base)) END,
            'levelThreeBps', CASE WHEN name = 'urf' THEN 0 ELSE least(10000, ceil(30000 / base)) END
        )))
    FROM sizes
))
WHERE name IN ('default', 'urf');
