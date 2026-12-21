package postgres_decision_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/postgres_decision_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)

	suite.Run(t, &decisions.StoreContractSuite{NewStore: func() decisions.Storage {
		require.NoError(t, db.Purge(t.Context()))
		return postgres_decision_store.New(db)
	}})
}

func TestTheHourlyAllowanceSurvivesRestartAndDoesNotRefillEarly(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)
	at := time.Now().UTC().Truncate(time.Microsecond)
	for i := range 2 {
		store := postgres_decision_store.New(db)
		require.NoError(t, store.Reserve(t.Context(), "example.one", 2, at.Add(time.Duration(i)*time.Minute)))
	}
	store := postgres_decision_store.New(db)
	require.ErrorIs(t, store.Reserve(t.Context(), "example.one", 2, at.Add(31*time.Minute)), decisions.ErrCapped)
	require.NoError(t, store.Reserve(t.Context(), "example.two", 2, at.Add(32*time.Minute)))
	require.NoError(t, store.Reserve(t.Context(), "example.one", 2, at.Add(time.Hour)))
	require.ErrorIs(t, store.Reserve(t.Context(), "example.one", 2, at.Add(time.Hour)), decisions.ErrCapped)
}
