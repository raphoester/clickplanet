package postgres_credit_store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/postgres_credit_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	suite.Run(t, &credits.StoreContractSuite{
		NewStore: func() credits.Store {
			require.NoError(t, db.Purge(t.Context()))
			return inTx{db: db, store: postgres_credit_store.New(db)}
		},
	})
}

// The lock is a transaction's: each call runs in one, as a use case's does.
type inTx struct {
	db interface {
		InTx(ctx context.Context, fn func(ctx context.Context) error) error
	}
	store *postgres_credit_store.Store
}

func (s inTx) Credit(ctx context.Context, id credits.CreditID) (credits.Credit, error) {
	var credit credits.Credit
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		var err error
		credit, err = s.store.Credit(ctx, id)
		return err //nolint:wrapcheck // the store names it.
	})
	return credit, err
}

func (s inTx) Save(ctx context.Context, credit credits.Credit) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { return s.store.Save(ctx, credit) })
}
