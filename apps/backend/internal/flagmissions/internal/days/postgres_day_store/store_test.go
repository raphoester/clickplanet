package postgres_day_store_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/days"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/days/postgres_day_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "missions", migrations.FS)

	suite.Run(t, &days.StoreContractSuite{
		NewStore: func() days.Store {
			require.NoError(t, db.Purge(t.Context()))
			return postgres_day_store.New(db)
		},
	})
}
