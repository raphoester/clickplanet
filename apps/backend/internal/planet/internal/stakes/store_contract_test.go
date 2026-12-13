package stakes_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &stakes.StoreContractSuite{NewStore: func() stakes.Store { return stakes.NewMemoryStore() }})
}
