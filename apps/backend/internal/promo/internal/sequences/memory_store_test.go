package sequences_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &sequences.StoreContractSuite{NewStore: func() sequences.Store { return sequences.NewMemoryStore() }})
}
