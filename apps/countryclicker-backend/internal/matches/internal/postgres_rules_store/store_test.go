package postgres_rules_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/postgres_rules_store"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg/cppgtest"
)

var server = &cppgtest.Server{}

func TestMain(m *testing.M) {
	server.Run(m)
}

func TestTheMigrationSetsTheSliceDefaults(t *testing.T) {
	store := postgres_rules_store.New(server.CreateDatabase(t).OpenSchema(t, "matches", migrations.FS))

	r, err := store.InForce(t.Context())

	require.NoError(t, err)
	assert.Equal(t, rules.Rules{
		Seats: 12, SeatsPerNation: 3, Length: 10 * time.Minute, Countdown: time.Minute, RematchCountdown: 20 * time.Second,
		ClicksPerSec: 2, ClickBurst: 45, EnemyClickCost: 2, Bots: rules.Normal, NearKm: 1500, Loot: rules.TheLoot(),
		Size: rules.Medium, KnockOut: rules.Blank,
	}, r)
}

func TestAnEditByHandIsReadByTheNextRoom(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "matches", migrations.FS)
	_, err := db.On(t.Context()).ExecContext(t.Context(),
		`UPDATE rules SET seats = 8, seats_per_nation = 2, countdown = interval '30 seconds', bot_difficulty = 'hard'`)
	require.NoError(t, err)

	r, err := postgres_rules_store.New(db).InForce(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 4, r.Nations())
	assert.Equal(t, 30*time.Second, r.Countdown)
	assert.Equal(t, rules.Hard, r.Bots)
}
