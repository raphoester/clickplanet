package inmemory_ask_store_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/inmemory_ask_store"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, &pushasks.StoreContractSuite{
		NewStore: func() pushasks.Store { return inmemory_ask_store.New() },
		Kept:     func(store pushasks.Store) []pushasks.Snapshot { return store.(*inmemory_ask_store.Store).Kept() },
	})
}
