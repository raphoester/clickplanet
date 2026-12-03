package credits_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &credits.StoreContractSuite{NewStore: func() credits.Store { return credits.NewMemoryStore() }})
}
