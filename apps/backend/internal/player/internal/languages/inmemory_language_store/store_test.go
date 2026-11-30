package inmemory_language_store_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/inmemory_language_store"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	languages.StoreContractSuite
}

func (s *testSuite) SetupSuite() {
	s.NewStore = func() languages.Store { return inmemory_language_store.New() }
}
