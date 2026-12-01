//go:build testing

package languages

import (
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store

	store Store
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

var contractStart = time.Date(2026, 11, 30, 16, 0, 0, 123_000_000, time.UTC)

func (s *StoreContractSuite) tell(account byte, told Snapshot) {
	language, err := told.Restore()
	s.Require().NoError(err)
	s.Require().NoError(s.store.Change(s.T().Context(), players.AccountID{15: account}, func(kept Language) Language {
		return kept.Told(language)
	}))
}

func (s *StoreContractSuite) language(account byte) Snapshot {
	var kept Language
	s.Require().NoError(s.store.Change(s.T().Context(), players.AccountID{15: account}, func(l Language) Language {
		kept = l
		return l
	}))
	return kept.TakeSnapshot()
}

func (s *StoreContractSuite) TestEveryLanguageIsKeptForItsAccountOnly() {
	for i, tag := range Tags() {
		told := Snapshot{Tag: tag, Picked: i%2 == 0, ToldAt: contractStart.Add(time.Duration(i) * time.Minute)}
		s.tell(byte(i+1), told)

		s.Equal(told, s.language(byte(i+1)), tag)
	}
	s.Equal(Snapshot{}, s.language(byte(len(Tags())+1)))
}

func (s *StoreContractSuite) TestTheBrowsersLanguageLeavesAPickAsItWas() {
	pick := Snapshot{Tag: "fr", Picked: true, ToldAt: contractStart}
	s.tell(1, pick)

	s.tell(1, Snapshot{Tag: "en", ToldAt: contractStart.Add(time.Hour)})

	s.Equal(pick, s.language(1))
}

func (s *StoreContractSuite) TestAForgottenAccountKeepsNoneAgain() {
	s.tell(1, Snapshot{Tag: "fr", Picked: true, ToldAt: contractStart})
	s.tell(2, Snapshot{Tag: "de", ToldAt: contractStart})

	s.Require().NoError(s.store.Forget(s.T().Context(), players.AccountID{15: 1}))
	s.Require().NoError(s.store.Forget(s.T().Context(), players.AccountID{15: 1}), "twice is not an error")

	s.Equal(Snapshot{}, s.language(1))
	s.Equal(Tag("de"), s.language(2).Tag)
}
