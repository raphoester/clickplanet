package reverts_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &reverts.StoreContractSuite{
		NewStore: func() reverts.InspectableStore { return reverts.NewMemoryStore() },
		Account:  func(n int) reverts.AccountID { return reverts.AccountID{0: 2, 15: byte(n)} },
	})
}
