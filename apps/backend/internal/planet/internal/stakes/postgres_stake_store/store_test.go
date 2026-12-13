package postgres_stake_store_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes/postgres_stake_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "planet", migrations.FS)

	suite.Run(t, &stakes.StoreContractSuite{
		NewStore: func() stakes.Store {
			require.NoError(t, db.Purge(t.Context()))
			return postgres_stake_store.New(db)
		},
	})
}
