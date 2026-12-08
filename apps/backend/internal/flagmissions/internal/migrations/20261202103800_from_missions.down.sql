DROP TABLE days;

DO $$
DECLARE
    moved text;
BEGIN
    IF to_regnamespace('missions') IS NOT NULL THEN
        UPDATE rules SET rules = jsonb_build_object('flagMissions', rules);
        FOREACH moved IN ARRAY ARRAY['flag_days', 'flag_missions', 'rules'] LOOP
            EXECUTE format('ALTER TABLE %I SET SCHEMA missions', moved);
        END LOOP;
        ALTER TYPE flag_mission_kind SET SCHEMA missions;
    ELSE
        DROP TABLE rules;
        DROP TABLE flag_missions;
        DROP TABLE flag_days;
        DROP TYPE flag_mission_kind;
    END IF;
END $$;
