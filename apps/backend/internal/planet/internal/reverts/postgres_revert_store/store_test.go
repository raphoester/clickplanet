package postgres_revert_store_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/postgres_revert_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "planet", migrations.FS)

	suite.Run(t, &reverts.StoreContractSuite{
		NewStore: func() reverts.InspectableStore {
			require.NoError(t, db.Purge(t.Context()))
			return postgres_revert_store.New(db)
		},
		Account: func(n int) reverts.AccountID { return reverts.AccountID{0: 2, 15: byte(n)} },
	})
}
