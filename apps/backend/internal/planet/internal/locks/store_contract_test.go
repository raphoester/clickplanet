package locks_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &locks.StoreContractSuite{NewStore: func() locks.Store { return locks.NewMemoryStore() }})
}
