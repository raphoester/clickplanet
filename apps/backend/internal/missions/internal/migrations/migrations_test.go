package migrations_test

import (
	"context"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var server cppgtest.Server

func TestMain(m *testing.M) { server.Run(m) }

func TestTheOutboxKeepsEveryMessageMissionsSends(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "missions", migrations.FS)

	require.NoError(t, db.InTx(t.Context(), func(ctx context.Context) error {
		return cpoutbox.New(db).Record(ctx, &missionsv1.MissionsPaid{}, &missionsv1.MissionsDone{})
	}))
}

// The migrations before the missions came one after another.
func withTheDays(t *testing.T) fs.FS {
	t.Helper()

	before := fstest.MapFS{}
	require.NoError(t, fs.WalkDir(migrations.FS, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path >= "20261202104500" {
			return err
		}
		data, err := fs.ReadFile(migrations.FS, path)
		before[path] = &fstest.MapFile{Data: data}
		return err //nolint:wrapcheck // the test reads it.
	}))
	return before
}

func TestTheDaysBriefsBecomeMissionsOneAfterAnotherWithNothingLost(t *testing.T) {
	database := server.CreateDatabase(t)
	db := database.OpenSchema(t, "missions", withTheDays(t))
	ctx := t.Context()
	_, err := db.On(ctx).ExecContext(ctx, `
		INSERT INTO mission_days (day_id, book_id, season, number, starts_at, ends_at) VALUES
			('season-2/day-3', 'season-2', 2, 3, '2026-11-30 21:00Z', '2026-12-01 21:00Z'),
			('season-2/day-4', 'season-2', 2, 4, '2026-12-01 21:00Z', '2026-12-02 21:00Z');
		INSERT INTO mission_briefs (day, account_id, missions) VALUES
			('season-2/day-3', '00000000-0000-0000-0000-0000000000a1', '[
				{"id": "00000000-0000-0000-0000-000000000031", "kind": "catch_boxes", "payload": {"goal": 3}}]'),
			('season-2/day-4', '00000000-0000-0000-0000-0000000000a1', '[
				{"id": "00000000-0000-0000-0000-000000000041", "kind": "take_for", "payload": {"flag": "fr", "goal": 120}},
				{"id": "00000000-0000-0000-0000-000000000042", "kind": "fortify_tiles", "payload": {"goal": 20}}]');
		INSERT INTO mission_sheets (day, account_id, counted_takes_below, counted_takes_below_index, counted_bombs_below,
			counted_shields_below, counted_fortifies_below) VALUES
			('season-2/day-3', '00000000-0000-0000-0000-0000000000a1', 50, 2, 7, 0, 0),
			('season-2/day-4', '00000000-0000-0000-0000-0000000000a1', 90, 1, 3, 4, 5);
		INSERT INTO mission_progress (day, account_id, mission_id, progress) VALUES
			('season-2/day-3', '00000000-0000-0000-0000-0000000000a1', '00000000-0000-0000-0000-000000000031', 3),
			('season-2/day-4', '00000000-0000-0000-0000-0000000000a1', '00000000-0000-0000-0000-000000000041', 120),
			('season-2/day-4', '00000000-0000-0000-0000-0000000000a1', '00000000-0000-0000-0000-000000000042', 8);
		INSERT INTO mission_payments (day, account_id, mission_id) VALUES
			('season-2/day-3', '00000000-0000-0000-0000-0000000000a1', '00000000-0000-0000-0000-000000000031');
	`)
	require.NoError(t, err)

	db = database.OpenSchema(t, "missions", migrations.FS)

	type row struct {
		id       string
		number   int
		kind     string
		drawnAt  time.Time
		progress int
		doneAt   *time.Time
		paid     bool
	}
	rows, err := db.On(ctx).QueryContext(ctx, `
		SELECT mission_id::text, number, kind::text, drawn_at, progress, done_at, paid FROM drawn_missions ORDER BY number`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var kept []row
	for rows.Next() {
		var each row
		require.NoError(t, rows.Scan(&each.id, &each.number, &each.kind, &each.drawnAt, &each.progress, &each.doneAt, &each.paid))
		kept = append(kept, each)
	}
	require.NoError(t, rows.Err())
	day3, day4 := time.Date(2026, 11, 30, 21, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 21, 0, 0, 0, time.UTC)
	require.Len(t, kept, 3)
	assert.Equal(t, []string{"catch_boxes", "take_for", "fortify_tiles"}, []string{kept[0].kind, kept[1].kind, kept[2].kind},
		"numbered by day, then by place in the brief")
	assert.True(t, kept[0].paid)
	assert.Equal(t, day3, kept[0].doneAt.UTC())
	assert.Equal(t, day4, kept[1].drawnAt.UTC())
	assert.Equal(t, day4, kept[1].doneAt.UTC(), "done as its day started: it counts against the cap until about its end")
	assert.False(t, kept[1].paid, "a guest's, paid at its sign-in")
	assert.Equal(t, 8, kept[2].progress)
	assert.Nil(t, kept[2].doneAt)

	var takes, index, bombs, shields int
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, `
		SELECT counted_takes_below, counted_takes_below_index, counted_bombs_below, counted_shields_below FROM mission_marks`).
		Scan(&takes, &index, &bombs, &shields))
	assert.Equal(t, []int{90, 1, 7, 4}, []int{takes, index, bombs, shields}, "the furthest of each mark")
}

func TestEverySetPlanetKeepsIsKeptAndTheBattlesTurnTheMissionsOff(t *testing.T) {
	database := server.CreateDatabase(t)
	others := database.OpenSchema(t, "public", fstest.MapFS{
		"1_others.up.sql": &fstest.MapFile{Data: []byte(`
			CREATE SCHEMA planet;
			CREATE TABLE planet.rule_sets (name text PRIMARY KEY);
			INSERT INTO planet.rule_sets VALUES ('default'), ('quiet'), ('siege'), ('finale');
			CREATE SCHEMA gamemaster;
			CREATE TABLE gamemaster.schedule_entries (rule_set text, kind text);
			INSERT INTO gamemaster.schedule_entries VALUES ('quiet', 'plain'), ('siege', 'battle');
			CREATE TABLE gamemaster.season_finales (rule_set text);
			INSERT INTO gamemaster.season_finales VALUES ('finale');
		`)},
		"1_others.down.sql": &fstest.MapFile{Data: []byte(``)},
	})
	require.NotNil(t, others)

	db := database.OpenSchema(t, "missions", migrations.FS)

	kept := map[string]string{}
	rows, err := db.On(t.Context()).QueryContext(t.Context(), `SELECT name, rules::text FROM rule_sets`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var name, rules string
		require.NoError(t, rows.Scan(&name, &rules))
		kept[name] = rules
	}
	require.NoError(t, rows.Err())
	assert.JSONEq(t, `{"off": false, "maxDonePerDay": 5, "open": 3}`, kept["default"])
	assert.JSONEq(t, `{}`, kept["quiet"], "a plain entry plays default's")
	assert.JSONEq(t, `{"off": true}`, kept["siege"])
	assert.JSONEq(t, `{"off": true}`, kept["finale"])
}
