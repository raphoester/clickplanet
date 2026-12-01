package moves_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &moves.StoreContractSuite{
		NewStore: func() moves.Store { return moves.NewMemoryStore() },
		Account:  func(n int) moves.AccountID { return moves.AccountID{15: byte(n)} },
	})
}
