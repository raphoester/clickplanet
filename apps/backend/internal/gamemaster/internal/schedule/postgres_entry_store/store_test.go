package postgres_entry_store_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/postgres_entry_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "gamemaster", migrations.FS)

	suite.Run(t, &schedule.StoreContractSuite{
		NewStore: func() schedule.Store {
			require.NoError(t, db.Purge(t.Context()))
			return postgres_entry_store.New(db, &sync.Mutex{})
		},
	})
}
