package postgres_flag_store_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var server cppgtest.Server

func TestMain(m *testing.M) { server.Run(m) }

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "flags", migrations.FS)
	suite.Run(t, &catalog.StoreContractSuite{
		NewStore: func() catalog.Store {
			require.NoError(t, db.Purge(t.Context()))
			return postgres_flag_store.New(db)
		},
	})
}

// Two approvals of one name at once each lock it first: the second reads the names once the first committed.
func TestTwoChangesThatLockOneNameRunOneAfterTheOther(t *testing.T) {
	db := server.CreateDatabase(t).OpenSchema(t, "flags", migrations.FS)
	store := postgres_flag_store.New(db)
	locked, commit := make(chan struct{}), make(chan struct{})
	first := make(chan error, 1)
	go func() {
		first <- db.InTx(t.Context(), func(ctx context.Context) error {
			if err := store.LockName(ctx, "Kurdistan"); err != nil {
				return fmt.Errorf("the first lock: %w", err)
			}
			close(locked)
			select {
			case <-commit:
			case <-ctx.Done():
			}
			return nil
		})
	}()
	<-locked
	second := make(chan error, 1)
	go func() {
		second <- db.InTx(t.Context(), func(ctx context.Context) error { return store.LockName(ctx, "KURDISTAN") })
	}()

	require.NoError(t, db.InTx(t.Context(), func(ctx context.Context) error {
		return store.LockName(ctx, catalog.Name("Sarawak"))
	}), "another name does not wait")
	select {
	case err := <-second:
		t.Fatalf("the same name in another case did not wait: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(commit)
	require.NoError(t, <-first)
	require.NoError(t, <-second, "it locks once the first committed")
}
