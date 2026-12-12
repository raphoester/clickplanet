package postgres_totals_store_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/postgres_season_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/totals/postgres_totals_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestASeasonsTotalsAreKeptOnceAndTheFirstStay(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "gamemaster", migrations.FS)
	store := postgres_totals_store.New(db)
	require.NoError(t, postgres_season_store.New(db, &sync.Mutex{}).Save(t.Context(),
		season.Snapshot{Number: 1, Break: 16 * time.Hour, Length: 28 * 24 * time.Hour}.Restore()))

	require.NoError(t, store.Keep(t.Context(), 1, &planetv1.LedgerTotals{Takes: 3711260}))
	require.NoError(t, store.Keep(t.Context(), 0, &planetv1.LedgerTotals{Takes: 2061565}))
	require.NoError(t, store.Keep(t.Context(), 1, &planetv1.LedgerTotals{Takes: 1}))
	kept, err := store.Kept(t.Context())
	require.NoError(t, err)

	assert.Equal(t, []season.Number{0, 1}, kept)
	var takes string
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(),
		`SELECT totals ->> 'takes' FROM season_totals WHERE season = 1`).Scan(&takes))
	assert.Equal(t, "3711260", takes, "the first kept stay, readable in psql")
}
