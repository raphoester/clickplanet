package account_takes_query_test

import (
	"slices"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_account_takes_handler/account_takes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var server cppgtest.Server

func TestMain(m *testing.M) { server.Run(m) }

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db    *cppg.Postgres
	store *postgres_ledger_store.Store
}

const (
	ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	bob = "5a0c2f1e-7d3b-4c8a-9e6f-1b2d3c4e5f60"
)

var at = time.Date(2026, 10, 8, 12, 0, 0, 0, time.UTC)

func (s *testSuite) SetupSuite() {
	s.db = server.CreateDatabase(s.T()).OpenSchema(s.T(), "planet", migrations.FS)
	s.store = postgres_ledger_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.Require().NoError(eras.Reseed(s.T().Context(), s.db))
}

func (s *testSuite) record(events ...ledger.Event) {
	stored := make([]inmemory_ledger_storage.Stored, 0, len(events))
	for i, event := range events {
		entry, err := event.Entry()
		s.Require().NoError(err)
		entry.Stage = ledger.StageOf(event)
		stored = append(stored, inmemory_ledger_storage.Stored{Position: ledger.Position(i), Entry: entry}) //nolint:gosec // a few events.
	}
	s.Require().NoError(s.store.Save(s.T().Context(), inmemory_ledger_storage.Changes{Entries: slices.Values(stored)}))
}

func (s *testSuite) forget(positions ...int64) {
	_, err := s.db.On(s.T().Context()).ExecContext(s.T().Context(),
		`UPDATE ledger_events SET forgotten = true WHERE position = ANY($1::bigint[])`, pq.Array(positions))
	s.Require().NoError(err)
}

func (s *testSuite) id(account string) ledger.AccountID {
	id, err := ledger.AccountIDOf(account)
	s.Require().NoError(err)
	return id
}

func (s *testSuite) takes(before map[ledger.AccountID]ledger.Position, accounts ...string) *planetv1.GetAccountTakesResponse {
	ids := make([]ledger.AccountID, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, s.id(account))
	}
	answer, err := account_takes_query.NewPostgresQuery(s.db).TakesBefore(s.T().Context(), ids, before)
	s.Require().NoError(err)
	return answer
}

func everyKind() []ledger.Event {
	return []ledger.Event{
		ledger.Taking{Tile: 1, Scope: "203.0.113.7", Account: ada, Country: "fr", Previous: "de", At: at},
		ledger.Taking{Tile: 2, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at},
		ledger.Spreading{Tile: 3, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at, Impacts: []clicks.Impact{
			{Tile: 3, Owner: "es", Outcome: clicks.Taken},
			{Tile: 4, Owner: "de", Outcome: clicks.Taken},
			{Tile: 5, Owner: "it", Outcome: clicks.Shielded, Shields: 2},
			{Tile: 6, Outcome: clicks.Taken},
		}},
		ledger.Enclosing{Tile: 7, Scope: "203.0.113.7", Account: ada, Country: "it", At: at, Impacts: []clicks.Impact{
			{Tile: 7, Owner: "fr", Outcome: clicks.Taken},
			{Tile: 8, Owner: "fr", Outcome: clicks.Taken},
		}},
		ledger.Infecting{Tile: 15, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at, Impacts: []clicks.Impact{
			{Tile: 15, Owner: "de", Outcome: clicks.Taken},
			{Tile: 16, Owner: "de", Outcome: clicks.Shielded, Shields: 1},
		}},
		ledger.Mining{Tile: 17, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at, Impacts: []clicks.Impact{
			{Tile: 17, Owner: "pl", Outcome: clicks.Taken},
			{Tile: 18, Outcome: clicks.Taken},
		}},
		ledger.Bombing{Scope: "203.0.113.7", Account: ada, At: at, Blast: clicks.Blast{
			Tile: 9, CountryID: "fr", Cleared: []uint32{9, 10}, Owners: []string{"de", "de"},
		}},
		ledger.Striking{Tile: 11, Scope: "203.0.113.7", Account: ada, Country: "fr", Owner: "de", Shields: 1, At: at},
		ledger.Shielding{Tile: 12, Scope: "203.0.113.7", Account: ada, Country: "fr", Shields: 3, At: at},
		ledger.Fortifying{
			Tile: 12, Landmass: 4, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at,
			Raised: []clicks.TileShields{{Tile: 12, Shields: 4}},
		},
		ledger.Taking{Tile: 13, Scope: "198.51.100.4", Account: bob, Country: "de", Previous: "fr", At: at},
		ledger.Taking{Tile: 14, Scope: "198.51.100.4", Country: "fr", Previous: "de", At: at},
	}
}

func from(previous ...any) []*planetv1.PreviousTiles {
	tiles := make([]*planetv1.PreviousTiles, 0, len(previous)/2)
	for i := 0; i < len(previous); i += 2 {
		tiles = append(tiles, &planetv1.PreviousTiles{Previous: previous[i].(string), Tiles: uint32(previous[i+1].(int))}) //nolint:forcetypeassert,gosec // a test's pairs.
	}
	return tiles
}

func (s *testSuite) TestEachAccountTookTilesForEachFlagFromEachFlagThatHeldThem() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.GetAccountTakesResponse{End: 12, Accounts: []*planetv1.AccountTakes{
		{AccountId: ada, Taken: []*planetv1.FlagTakes{
			{Country: "fr", From: from("", 3, "de", 3, "es", 1, "pl", 1)},
			{Country: "it", From: from("fr", 2)},
		}},
		{AccountId: bob, Taken: []*planetv1.FlagTakes{{Country: "de", From: from("fr", 1)}}},
	}}, s.takes(map[ledger.AccountID]ledger.Position{}, ada, bob)), "%v", s.takes(map[ledger.AccountID]ledger.Position{}, ada, bob))
}

func (s *testSuite) TestTheQueryCountsExactlyTheTakesTheLedgerTellsForTheAccount() {
	events := everyKind()
	s.record(events...)

	tiles := map[string]map[string]int{}
	for _, event := range events {
		event.Replay(func(taking ledger.Taking) {
			if taking.Account != ada || !taking.Credited() {
				return
			}
			if tiles[taking.Country] == nil {
				tiles[taking.Country] = map[string]int{}
			}
			tiles[taking.Country][taking.Previous]++
		})
	}

	answer := s.takes(map[ledger.AccountID]ledger.Position{}, ada)
	s.Require().Len(answer.GetAccounts(), 1)
	read := map[string]map[string]int{}
	for _, taken := range answer.GetAccounts()[0].GetTaken() {
		read[taken.GetCountry()] = map[string]int{}
		for _, previous := range taken.GetFrom() {
			read[taken.GetCountry()][previous.GetPrevious()] = int(previous.GetTiles())
		}
	}
	s.Equal(tiles, read)
}

func (s *testSuite) TestOnlyTheTakesBeforeAnAccountsBoundAreRead() {
	s.record(everyKind()...)

	answer := s.takes(map[ledger.AccountID]ledger.Position{s.id(ada): 2, s.id(bob): 10}, ada, bob)

	s.True(proto.Equal(&planetv1.GetAccountTakesResponse{End: 12, Accounts: []*planetv1.AccountTakes{
		{AccountId: ada, Taken: []*planetv1.FlagTakes{{Country: "fr", From: from("", 1, "de", 1)}}},
	}}, answer), "%v", answer)
}

func (s *testSuite) TestAForgottenEventIsReadAsATakeAndAsTheEventItWas() {
	s.record(everyKind()...)
	s.forget(0, 2, 6)

	answer := s.takes(map[ledger.AccountID]ledger.Position{}, ada)

	s.True(proto.Equal(&planetv1.GetAccountTakesResponse{End: 12, Accounts: []*planetv1.AccountTakes{{
		AccountId: ada,
		Taken: []*planetv1.FlagTakes{
			{Country: "fr", From: from("", 3, "de", 3, "es", 1, "pl", 1)},
			{Country: "it", From: from("fr", 2)},
		},
		Forgotten: []*planetv1.TakesForgotten{
			{AccountId: ada, Position: 0, TakenAt: timestamppb.New(at), Taken: &planetv1.FlagTakes{Country: "fr", From: from("de", 1)}},
			{AccountId: ada, Position: 2, TakenAt: timestamppb.New(at), Taken: &planetv1.FlagTakes{Country: "fr", From: from("", 1, "de", 1, "es", 1)}},
		},
	}}}, answer), "a bomb takes nothing to forget: %v", answer)
}

func (s *testSuite) TestAnAccountThatTookNothingIsLeftOutAndTheEndIsStillRead() {
	s.record(everyKind()[9:]...)

	s.True(proto.Equal(&planetv1.GetAccountTakesResponse{End: 3}, s.takes(map[ledger.AccountID]ledger.Position{}, ada)))
	s.True(proto.Equal(&planetv1.GetAccountTakesResponse{End: 3}, s.takes(map[ledger.AccountID]ledger.Position{})))
}

func (s *testSuite) TestADeletedAccountsTakesAreNobodysAnyMore() {
	s.record(everyKind()...)

	s.Require().NoError(s.store.AnonymizeTakes(s.T().Context(), s.id(ada)))

	s.Empty(s.takes(map[ledger.AccountID]ledger.Position{}, ada).GetAccounts())
}
