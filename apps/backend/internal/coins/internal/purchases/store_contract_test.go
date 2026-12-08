package purchases_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &purchases.StoreContractSuite{NewStore: func() purchases.Store { return purchases.NewMemoryStore() }})
}
