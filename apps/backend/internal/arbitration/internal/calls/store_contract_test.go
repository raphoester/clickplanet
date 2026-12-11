package calls_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &calls.StoreContractSuite{NewStore: func() calls.Storage { return calls.NewMemoryStore() }})
}
