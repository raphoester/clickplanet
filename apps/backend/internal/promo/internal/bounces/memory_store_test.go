package bounces_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &bounces.StoreContractSuite{NewStore: func() bounces.Store { return bounces.NewMemoryStore() }})
}
