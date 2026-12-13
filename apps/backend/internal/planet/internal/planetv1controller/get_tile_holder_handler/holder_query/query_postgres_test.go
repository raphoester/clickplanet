package holder_query_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_tile_holder_handler/holder_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db      *cppg.Postgres
	store   *postgres_ledger_store.Store
	playing clicks.Stage
}

// stage is the map that plays, on its board.
type stage clicks.Stage

func (s stage) Stage() clicks.Stage { return clicks.Stage(s) }

const (
	ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	bob = "5a0c2f1e-7d3b-4c8a-9e6f-1b2d3c4e5f60"
)

var at = time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC)

func (s *testSuite) SetupSuite() {
	s.db = server.OpenNewSchema(s.T(), "planet", migrations.FS)
	s.store = postgres_ledger_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.Require().NoError(eras.Reseed(s.T().Context(), s.db))
	s.playing = clicks.WorldStage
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

func (s *testSuite) flush(events int, head ledger.Position, forgotten map[ledger.Caller]ledger.Span) {
	s.Require().NoError(s.store.Save(s.T().Context(), inmemory_ledger_storage.Changes{
		From:    ledger.Position(events), //nolint:gosec // a few events.
		Entries: slices.Values([]inmemory_ledger_storage.Stored{}),
		Marks:   inmemory_ledger_storage.Marks{Head: head, Forgotten: forgotten},
	}))
}

func (s *testSuite) forget(caller ledger.Caller, events int) {
	s.flush(events, 0, map[ledger.Caller]ledger.Span{caller: {Before: ledger.Position(events)}}) //nolint:gosec // a few events.
}

func (s *testSuite) holder(tile uint32) *planetv1.TileHolder {
	answer, err := holder_query.NewPostgresQuery(s.db, stage(s.playing)).TileHolder(s.T().Context(), tile)
	s.Require().NoError(err)
	return answer.GetHolder()
}

func minute(n int) time.Time {
	return at.Add(time.Duration(n) * time.Minute)
}

func everyKind() []ledger.Event {
	return []ledger.Event{
		ledger.Taking{Tile: 1, Scope: "203.0.113.7", Account: ada, Country: "fr", Previous: "de", At: minute(0)},
		ledger.Taking{Tile: 1, Scope: "198.51.100.4", Account: bob, Country: "de", Previous: "fr", At: minute(1)},
		ledger.Taking{Tile: 2, Scope: "203.0.113.7", Account: ada, Country: "fr", At: minute(2)},
		ledger.Spreading{Tile: 2, Scope: "198.51.100.4", Account: bob, Country: "de", At: minute(3), Impacts: []clicks.Impact{
			{Tile: 2, Owner: "fr", Outcome: clicks.Taken},
			{Tile: 3, Owner: "es", Outcome: clicks.Taken},
			{Tile: 4, Owner: "it", Outcome: clicks.Shielded, Shields: 2},
		}},
		ledger.Taking{Tile: 4, Scope: "203.0.113.7", Account: ada, Country: "it", At: minute(4)},
		ledger.Enclosing{Tile: 5, Scope: "203.0.113.7", Account: ada, Country: "it", At: minute(5), Impacts: []clicks.Impact{
			{Tile: 5, Owner: "fr", Outcome: clicks.Taken},
			{Tile: 6, Owner: "fr", Outcome: clicks.Taken},
		}},
		ledger.Taking{Tile: 7, Scope: "198.51.100.4", Account: bob, Country: "de", At: minute(6)},
		ledger.Bombing{Scope: "203.0.113.7", Account: ada, At: minute(7), Blast: clicks.Blast{
			Tile: 7, CountryID: "fr", Cleared: []uint32{7, 6}, Owners: []string{"de", "it"},
		}},
		ledger.Taking{Tile: 8, Scope: "203.0.113.7", Account: ada, Country: "fr", At: minute(8)},
		ledger.Striking{Tile: 8, Scope: "198.51.100.4", Account: bob, Country: "de", Owner: "fr", Shields: 1, At: minute(9)},
		ledger.Shielding{Tile: 8, Scope: "198.51.100.4", Account: bob, Country: "fr", Shields: 3, At: minute(10)},
		ledger.Fortifying{
			Tile: 8, Landmass: 4, Scope: "198.51.100.4", Account: bob, Country: "fr", At: minute(11),
			Raised: []clicks.TileShields{{Tile: 8, Shields: 4}},
		},
		ledger.Taking{Tile: 9, Scope: "198.51.100.4", Country: "fr", Previous: "de", At: minute(12)},
		ledger.Taking{Tile: 10, Scope: "203.0.113.7", Account: ada, At: minute(13)},
		ledger.Infecting{Tile: 12, Scope: "203.0.113.7", Account: ada, Country: "fr", At: minute(14), Impacts: []clicks.Impact{
			{Tile: 8, Owner: "fr", Outcome: clicks.Shielded, Shields: 3},
			{Tile: 12, Owner: "de", Outcome: clicks.Taken},
			{Tile: 13, Owner: "de", Outcome: clicks.Taken},
		}},
		ledger.Mining{Tile: 14, Scope: "198.51.100.4", Account: bob, Country: "de", At: minute(15), Impacts: []clicks.Impact{
			{Tile: 14, Owner: "fr", Outcome: clicks.Taken},
			{Tile: 15, Outcome: clicks.Taken},
		}},
		ledger.Taking{Tile: 16, Scope: "203.0.113.7", Account: ada, Country: "fr", At: minute(16)},
		ledger.Moving{Scope: "203.0.113.7", Account: ada, Country: "xb", At: minute(17), Moved: []clicks.Recolored{
			{Tile: 16, Previous: "fr", Shields: 1},
		}},
		ledger.Transferring{
			Transfer: clicks.TransferID{15: 1}, From: bob, Account: ada, Country: "it", At: minute(18),
			Moved: []clicks.Recolored{{Tile: 14, Previous: "de"}},
		},
	}
}

func (s *testSuite) TestATileGivenByATransferIsHeldByItsReceiver() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "it", TakenAtUnixMs: minute(18).UnixMilli()}, s.holder(14)))
}

func (s *testSuite) TestATileItsHolderMovedIsHeldByItUnderItsNewFlag() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "xb", TakenAtUnixMs: minute(17).UnixMilli()}, s.holder(16)))
}

func (s *testSuite) TestTheLastTakeOfATileHoldsIt() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.TileHolder{
		AccountId: bob, CountryId: "de", TakenAtUnixMs: minute(1).UnixMilli(),
	}, s.holder(1)), "%v", s.holder(1))
}

func (s *testSuite) TestATileASpreadOrAnEncloseTookIsHeldByItsPlayer() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: bob, CountryId: "de", TakenAtUnixMs: minute(3).UnixMilli()}, s.holder(3)))
	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "it", TakenAtUnixMs: minute(5).UnixMilli()}, s.holder(5)))
}

func (s *testSuite) TestATileAVirusTookIsHeldByItsPlayer() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "fr", TakenAtUnixMs: minute(14).UnixMilli()}, s.holder(13)))
	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "fr", TakenAtUnixMs: minute(8).UnixMilli()}, s.holder(8)),
		"a shield a virus struck leaves the tile with its taker")
}

func (s *testSuite) TestATileAMinesBlastTookIsHeldByItsPlayer() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: bob, CountryId: "de", TakenAtUnixMs: minute(15).UnixMilli()}, s.holder(15)))
}

func (s *testSuite) TestATileABombClearedLastIsHeldByNobody() {
	s.record(everyKind()...)

	s.Nil(s.holder(7))
	s.Nil(s.holder(6))
}

func (s *testSuite) TestAStrikeAShieldOrAFortifyLeavesTheTileWithItsTaker() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "fr", TakenAtUnixMs: minute(8).UnixMilli()}, s.holder(8)))
}

func (s *testSuite) TestATakeThatNamesNoAccountIsHeldWithNoAccount() {
	s.record(everyKind()...)

	s.True(proto.Equal(&planetv1.TileHolder{CountryId: "fr", TakenAtUnixMs: minute(12).UnixMilli()}, s.holder(9)))
}

func (s *testSuite) TestADeletedAccountsTakeStillHoldsTheTile() {
	s.record(everyKind()...)
	account, err := ledger.AccountIDOf(bob)
	s.Require().NoError(err)
	s.Require().NoError(s.store.AnonymizeTakes(s.T().Context(), account))

	s.True(proto.Equal(&planetv1.TileHolder{CountryId: "de", TakenAtUnixMs: minute(1).UnixMilli()}, s.holder(1)))
	s.True(proto.Equal(&planetv1.TileHolder{CountryId: "de", TakenAtUnixMs: minute(3).UnixMilli()}, s.holder(3)))
}

func (s *testSuite) TestATileARevertGaveBackIsHeldByTheTakeBeforeTheRevertedOnes() {
	events := everyKind()
	s.record(events...)

	s.forget(ledger.Caller{Account: bob}, len(events))

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "fr", TakenAtUnixMs: minute(0).UnixMilli()}, s.holder(1)))
	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "fr", TakenAtUnixMs: minute(2).UnixMilli()}, s.holder(2)),
		"the tile a forgotten spread took")
	s.Nil(s.holder(3), "a tile only a forgotten spread took")
}

func (s *testSuite) TestATakeARevertOfItsScopeForgotHoldsNothing() {
	events := everyKind()
	s.record(events...)

	s.forget(ledger.Caller{Scope: "198.51.100.4"}, len(events))

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "fr", TakenAtUnixMs: minute(0).UnixMilli()}, s.holder(1)))
	s.Nil(s.holder(9), "a take with no account, from the forgotten scope")
}

func (s *testSuite) TestAForgottenTakeStaysForgottenOnceItsMarkLeftWithTheHeadAndItsAccountIsDeleted() {
	events := everyKind()
	s.record(events...)
	s.forget(ledger.Caller{Account: bob}, len(events))
	s.flush(len(events), ledger.Position(len(events)), map[ledger.Caller]ledger.Span{})
	account, err := ledger.AccountIDOf(bob)
	s.Require().NoError(err)

	s.Require().NoError(s.store.AnonymizeTakes(s.T().Context(), account))

	s.True(proto.Equal(&planetv1.TileHolder{AccountId: ada, CountryId: "fr", TakenAtUnixMs: minute(0).UnixMilli()}, s.holder(1)))
}

func (s *testSuite) TestATileNobodyEverTookIsHeldByNobody() {
	s.record(everyKind()...)

	s.Nil(s.holder(11))
}

func (s *testSuite) TestTheHolderIsTheLastTakeTheLedgerReplaysForEachTile() {
	events := everyKind()
	s.record(events...)

	last := map[uint32]ledger.Taking{}
	for _, event := range events {
		event.Replay(func(taking ledger.Taking) { last[taking.Tile] = taking })
	}

	for tile := uint32(1); tile <= 11; tile++ {
		taking, changed := last[tile]
		if !changed || taking.Cleared() {
			s.Nil(s.holder(tile), "tile %d", tile)
			continue
		}
		s.True(proto.Equal(&planetv1.TileHolder{
			AccountId: taking.Account, CountryId: taking.Country, TakenAtUnixMs: taking.At.UnixMilli(),
		}, s.holder(tile)), "tile %d: %v", tile, s.holder(tile))
	}
}

var battle = clicks.MapID("battle").On(clicks.TestBoard)

func (s *testSuite) TestWhileAnArenaPlaysOnlyItsTakesHoldATile() {
	s.playing = battle
	s.record(
		ledger.Taking{Tile: 7, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at},
		ledger.Taking{Tile: 8, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at},
		ledger.Staged{On: battle, Event: ledger.Taking{Tile: 8, Scope: "198.51.100.4", Account: bob, Country: "fr", At: at.Add(2 * time.Hour)}},
	)

	s.Nil(s.holder(7), "a capital nobody took in the arena names nobody, whoever held it on the world's map")
	s.Equal(bob, s.holder(8).GetAccountId())
}

func (s *testSuite) TestAfterAnArenaItsTakesHoldNoTile() {
	s.record(
		ledger.Taking{Tile: 7, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at},
		ledger.Staged{On: battle, Event: ledger.Taking{Tile: 7, Scope: "198.51.100.4", Account: bob, Country: "fr", At: at.Add(90 * time.Minute)}},
		ledger.Taking{Tile: 8, Scope: "198.51.100.4", Account: bob, Country: "fr", At: at.Add(2 * time.Hour)},
	)

	s.Equal(ada, s.holder(7).GetAccountId(), "the world's take, not the arena's: each names its map")
	s.Equal(bob, s.holder(8).GetAccountId())
}

func (s *testSuite) TestATakeOnAnotherBoardHoldsNoTile() {
	s.record(
		ledger.Taking{Tile: 7, Scope: "203.0.113.7", Account: ada, Country: "fr", At: at},
		ledger.Staged{
			On:    clicks.World.On(eras.Earth2.ID),
			Event: ledger.Taking{Tile: 7, Scope: "198.51.100.4", Account: bob, Country: "de", At: at.Add(time.Hour)},
		},
	)

	s.Equal(ada, s.holder(7).GetAccountId(), "tile 7 of another board is another place")
}
