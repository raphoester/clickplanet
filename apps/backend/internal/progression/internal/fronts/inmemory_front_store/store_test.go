package inmemory_front_store_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/inmemory_front_store"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	fronts.StoreContractSuite
}

func (s *testSuite) SetupSuite() {
	s.NewStore = func() fronts.Store { return inmemory_front_store.New() }
}
