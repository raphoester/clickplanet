package postgres_move_store_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/postgres_move_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "planet", migrations.FS)

	suite.Run(t, &moves.StoreContractSuite{
		NewStore: func() moves.Store {
			require.NoError(t, db.Purge(t.Context()))
			return postgres_move_store.New(db)
		},
		Account: func(n int) moves.AccountID { return moves.AccountID{0: 1, 15: byte(n)} },
	})
}
