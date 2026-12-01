package scenarios_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &scenarios.StoreContractSuite{NewStore: func() scenarios.Store { return scenarios.NewMemoryStore() }})
}
