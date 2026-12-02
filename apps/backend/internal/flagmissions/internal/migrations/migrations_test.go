package migrations_test

import (
	"context"
	"database/sql"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	scoringv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheOutboxKeepsEveryMessageTheFlagMissionsSend(t *testing.T) {
	db := cppgtest.StartServer(t).CreateDatabase(t).OpenSchema(t, "flagmissions", migrations.FS)

	require.NoError(t, db.InTx(t.Context(), func(ctx context.Context) error {
		return cpoutbox.New(db).Record(ctx, &scoringv1.GrantPoints{}, &flagmissionsv1.FlagMissionDone{})
	}))
}

// The missions module's schema as it was on 2026-12-01, with what it kept of the flags' missions.
var missionsBefore = fstest.MapFS{
	"1_before.up.sql": &fstest.MapFile{Data: []byte(`
		CREATE TABLE mission_days (
			day_id text PRIMARY KEY, book_id text NOT NULL, season integer NOT NULL, number integer NOT NULL,
			starts_at timestamptz NOT NULL, ends_at timestamptz NOT NULL
		);
		INSERT INTO mission_days VALUES ('season-2/day-4', 'season-2', 2, 4, '2026-12-01 21:00Z', '2026-12-02 21:00Z');

		CREATE TABLE flag_days (
			day text NOT NULL, flag text NOT NULL, takes bigint NOT NULL, counted_takes_below bigint NOT NULL,
			counted_takes_below_index integer NOT NULL, strikes bigint NOT NULL, counted_strikes_below bigint NOT NULL,
			counted_strikes_below_index integer NOT NULL, takes_from_flags bigint, PRIMARY KEY (day, flag)
		);
		CREATE TYPE flag_mission_kind AS ENUM ('take_in', 'break_shields');
		CREATE TABLE flag_missions (
			day text NOT NULL, flag text NOT NULL, mission_id uuid NOT NULL UNIQUE, kind flag_mission_kind NOT NULL,
			payload jsonb NOT NULL, points integer NOT NULL, progress integer NOT NULL, done boolean NOT NULL,
			PRIMARY KEY (day, flag), FOREIGN KEY (day, flag) REFERENCES flag_days ON DELETE CASCADE
		);
		INSERT INTO flag_days VALUES ('season-2/day-4', 'fr', 120, 9, 0, 3, 4, 0, 80);
		INSERT INTO flag_missions VALUES ('season-2/day-4', 'fr', '00000000-0000-0000-0000-000000000007', 'take_in',
			'{"ground": "br", "goal": 250}', 6, 40, false);

		CREATE TABLE rules (singleton boolean PRIMARY KEY DEFAULT true, rules jsonb NOT NULL);
		INSERT INTO rules (rules) VALUES
			('{"flagMissions": {"goalPercent": 25, "leastGoal": 300, "mostGoal": 4000, "fewestPoints": 2, "mostPoints": 9}}');

		CREATE TYPE outbox_event AS ENUM ('missions.v1.MissionsPaid', 'scoring.v1.GrantPoints',
			'missions.v1.FlagMissionDone', 'missions.v1.MissionsDone');
		CREATE TABLE outbox (position bigserial PRIMARY KEY, event outbox_event NOT NULL, payload bytea NOT NULL);
		INSERT INTO outbox (event, payload) VALUES
			('scoring.v1.GrantPoints', '\x0a026631'),
			('missions.v1.MissionsPaid', '\x0a03616461'),
			('missions.v1.FlagMissionDone', '\x0a026672');
	`)},
	"1_before.down.sql": &fstest.MapFile{Data: []byte("")},
}

func TestTheFlagsMissionsMoveFromTheMissionsSchemaWithNothingLost(t *testing.T) {
	database := cppgtest.StartServer(t).CreateDatabase(t)
	before := database.OpenSchema(t, "missions", missionsBefore)

	db := database.OpenSchema(t, "flagmissions", migrations.FS)

	ctx := t.Context()
	var progress int
	require.NoError(t, db.On(ctx).QueryRowContext(ctx,
		`SELECT m.progress FROM flag_missions m JOIN flag_days d USING (day, flag) WHERE d.takes_from_flags = 80`).Scan(&progress))
	assert.Equal(t, 40, progress)

	var rules string
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, `SELECT rules::text FROM rules`).Scan(&rules))
	assert.JSONEq(t, `{"goalPercent": 25, "leastGoal": 300, "mostGoal": 4000, "fewestPoints": 2, "mostPoints": 9}`, rules)

	var book string
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, `SELECT book_id FROM days WHERE day_id = 'season-2/day-4'`).Scan(&book))
	assert.Equal(t, "season-2", book)

	type kept struct {
		event   string
		payload []byte
	}
	read := func(db interface {
		QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	},
	) []kept {
		rows, err := db.QueryContext(ctx, `SELECT event::text, payload FROM outbox ORDER BY position`)
		require.NoError(t, err)
		defer func() { _ = rows.Close() }()
		var all []kept
		for rows.Next() {
			var row kept
			require.NoError(t, rows.Scan(&row.event, &row.payload))
			all = append(all, row)
		}
		require.NoError(t, rows.Err())
		return all
	}

	moved := read(db.On(ctx))
	require.Len(t, moved, 2)
	assert.Equal(t, "scoring.v1.GrantPoints", moved[0].event, "in the order kept")
	assert.Equal(t, "flagmissions.v1.FlagMissionDone", moved[1].event)
	done := &flagmissionsv1.FlagMissionDone{}
	require.NoError(t, proto.Unmarshal(moved[1].payload, done), "the old event reads under its new name")
	assert.Equal(t, "fr", done.GetFlag())

	left := read(before.On(ctx))
	require.Len(t, left, 1)
	assert.Equal(t, "missions.v1.MissionsPaid", left[0].event, "the missions module's own events stay")
}
