-- A set is a missions.v1.Rules as protojson: rules.Snapshot.Restore is the check. "default" holds every value, another
-- set what it changes.
CREATE TABLE rule_sets (
    name  text  PRIMARY KEY CHECK (name <> ''),
    rules jsonb NOT NULL CHECK (jsonb_typeof(rules) = 'object')
);

-- The rule set the schedule told the missions to play last, which they play at boot. One row at most.
CREATE TABLE rule_set_choice (
    single     boolean     PRIMARY KEY DEFAULT true CHECK (single),
    rule_set   text        NOT NULL CHECK (rule_set <> ''),
    decided_at timestamptz NOT NULL
);

-- Missions on, five finished in a day, three open: a day had four or five, and a player finished all of them once.
INSERT INTO rule_sets (name, rules) VALUES ('default', '{"off": false, "maxDonePerDay": 5, "open": 3}');

-- The schedule plays a set by name in every module, so the missions keep a set of each name planet keeps. Until
-- 2026-12-02 no mission ran in a battle: a set a battle or a season's finale plays turns them off, and every other
-- plays default's.
DO $$
BEGIN
    IF to_regclass('planet.rule_sets') IS NOT NULL THEN
        INSERT INTO rule_sets (name, rules)
        SELECT name, '{}'::jsonb FROM planet.rule_sets WHERE name <> 'default'
        ON CONFLICT (name) DO NOTHING;
    END IF;
    IF to_regclass('gamemaster.schedule_entries') IS NOT NULL THEN
        UPDATE rule_sets SET rules = '{"off": true}'
        WHERE name <> 'default' AND name IN (SELECT rule_set FROM gamemaster.schedule_entries WHERE kind::text = 'battle');
    END IF;
    IF to_regclass('gamemaster.season_finales') IS NOT NULL THEN
        UPDATE rule_sets SET rules = '{"off": true}'
        WHERE name <> 'default' AND name IN (SELECT rule_set FROM gamemaster.season_finales);
    END IF;
END $$;
