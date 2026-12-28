UPDATE rule_sets
SET rules = jsonb_set(rules #- '{spread,step}', '{spread,maxPerBox}',
    to_jsonb(greatest(1, (rules #>> '{spread,maxPerBox}')::bigint / 2)))
WHERE rules #> '{spread,maxPerBox}' IS NOT NULL;

UPDATE rule_sets SET rules = rules #- '{spread,step}' WHERE rules #> '{spread,step}' IS NOT NULL;
