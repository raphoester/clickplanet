package mailings_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

func TestTheMemoryStoreKeepsTheContract(t *testing.T) {
	suite.Run(t, &mailings.StoreContractSuite{
		NewStore: func() mailings.Store { return mailings.NewMemoryStore() },
		Keep:     func(sequences.Sequence) {},
	})
}
