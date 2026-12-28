-- Double every possible spread reward, including custom battle draws. A set
-- without its own maximum still inherits both settings from the default.
UPDATE rule_sets
SET rules = jsonb_set(rules, '{spread}', (rules->'spread') || jsonb_build_object(
    'step', 2, 'maxPerBox', (rules #>> '{spread,maxPerBox}')::bigint * 2))
WHERE rules #> '{spread,maxPerBox}' IS NOT NULL;
