package decisions_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &decisions.StoreContractSuite{NewStore: func() decisions.Storage { return decisions.NewMemoryStore() }})
}
