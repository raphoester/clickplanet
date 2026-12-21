-- A chat decision is now how bad the message is (5 act, 12 offence, 13 severe), no longer the penalty (6 to 9).
-- The penalty does not say the severity, so what was kept becomes "act". Chat cases are read again at once, which
-- gives each live decision its severity.
UPDATE eval_cases SET
    original = CASE WHEN original BETWEEN 6 AND 9 THEN 5 ELSE original END,
    resolved = CASE WHEN resolved BETWEEN 6 AND 9 THEN 5 ELSE resolved END,
    reference = CASE WHEN reference BETWEEN 6 AND 9 THEN 5 ELSE reference END,
    observed_at = CASE WHEN observed_at IS NULL THEN NULL ELSE timestamptz 'epoch' END
WHERE task = 2;

UPDATE eval_attempts SET
    expected = CASE WHEN expected BETWEEN 6 AND 9 THEN 5 ELSE expected END,
    decision = CASE WHEN decision BETWEEN 6 AND 9 THEN 5 ELSE decision END
WHERE expected BETWEEN 6 AND 9 OR decision BETWEEN 6 AND 9;

ALTER TABLE eval_attempts DROP COLUMN exact_step;
