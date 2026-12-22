package postgres_ledger_store_test

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite
	db    *cppg.Postgres
	store *postgres_ledger_store.Store
}

func (s *testSuite) SetupSuite() {
	s.db = server.OpenNewSchema(s.T(), "planet", migrations.FS)
	s.store = postgres_ledger_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.Require().NoError(eras.Reseed(s.T().Context(), s.db))
}

var start = time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)

const guest = "0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"

func stored(position ledger.Position, tile uint32, scope, country, previous string, at time.Time) inmemory_ledger_storage.Stored {
	return inmemory_ledger_storage.Stored{
		Position: position,
		Entry:    ledger.Entry{Stage: clicks.WorldStage, Kind: "take", Tile: tile, Scope: scope, Country: country, Previous: previous, At: at},
	}
}

func changes(from, head ledger.Position, forgotten map[ledger.Caller]ledger.Span, takes ...inmemory_ledger_storage.Stored) inmemory_ledger_storage.Changes {
	return inmemory_ledger_storage.Changes{
		From:    from,
		Entries: slices.Values(takes),
		Marks:   inmemory_ledger_storage.Marks{Head: head, Forgotten: forgotten},
	}
}

func (s *testSuite) load() ([]inmemory_ledger_storage.Stored, inmemory_ledger_storage.Marks) {
	var takes []inmemory_ledger_storage.Stored
	marks, err := s.store.Load(context.Background(), func(take inmemory_ledger_storage.Stored) {
		takes = append(takes, take)
	})
	s.Require().NoError(err)
	return takes, marks
}

func (s *testSuite) TestAnEmptyStoreLoadsNothing() {
	takes, marks := s.load()

	s.Empty(takes)
	s.Equal(inmemory_ledger_storage.Marks{Forgotten: map[ledger.Caller]ledger.Span{}}, marks)
}

func (s *testSuite) TestSaveThenLoadInPositionOrder() {
	ctx := context.Background()
	first := []inmemory_ledger_storage.Stored{
		stored(0, 7, "1.2.3.4", "fr", "de", start),
		stored(1, 257_948, "2001:db8::/64", "ps", "", start.Add(time.Second)),
	}
	second := stored(5, 8, "1.2.3.4", "fr", "", start.Add(time.Minute))

	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, first...)))
	s.Require().NoError(s.store.Save(ctx, changes(5, 0, map[ledger.Caller]ledger.Span{{Scope: "bot"}: {Before: 2}}, second)))

	takes, marks := s.load()
	s.Equal(slices.Concat(first, []inmemory_ledger_storage.Stored{second}), takes)
	s.Equal(inmemory_ledger_storage.Marks{Forgotten: map[ledger.Caller]ledger.Span{{Scope: "bot"}: {Before: 2}}}, marks)
}

func (s *testSuite) TestATimeComesBackInUTC() {
	paris := time.FixedZone("CEST", 2*60*60)
	s.Require().NoError(s.store.Save(context.Background(), changes(0, 0, map[ledger.Caller]ledger.Span{}, stored(0, 1, "a", "fr", "", start.In(paris)))))

	takes, _ := s.load()
	s.Require().Len(takes, 1)
	s.Equal(start, takes[0].Entry.At)
}

func (s *testSuite) TestASaveWhoseCommitWasLostIsWrittenAgainWithoutConflict() {
	ctx := context.Background()
	take := stored(3, 1, "a", "fr", "", start)

	s.Require().NoError(s.store.Save(ctx, changes(3, 0, map[ledger.Caller]ledger.Span{}, take)))
	s.Require().NoError(s.store.Save(ctx, changes(3, 0, map[ledger.Caller]ledger.Span{}, take)))

	takes, _ := s.load()
	s.Equal([]inmemory_ledger_storage.Stored{take}, takes)
}

type row struct {
	position int64
	tile     int64
	scope    sql.NullString
	account  sql.NullString
	country  string
	previous string
	takenAt  time.Time
}

func (s *testSuite) rows() []row {
	rows, err := s.db.On(context.Background()).QueryContext(context.Background(),
		`SELECT position, tile, scope, account::text, country, previous, taken_at FROM ledger_events ORDER BY position`)
	s.Require().NoError(err)
	defer func() { s.Require().NoError(rows.Close()) }()

	var out []row
	for rows.Next() {
		var r row
		s.Require().NoError(rows.Scan(&r.position, &r.tile, &r.scope, &r.account, &r.country, &r.previous, &r.takenAt))
		r.takenAt = r.takenAt.UTC()
		out = append(out, r)
	}
	s.Require().NoError(rows.Err())
	return out
}

func null() sql.NullString { return sql.NullString{} }

func text(value string) sql.NullString { return sql.NullString{String: value, Valid: true} }

func (s *testSuite) TestTheHeadKeepsTheTakesItLeftBehindWithoutTheirScope() {
	ctx := context.Background()
	first := stored(0, 1, "1.2.3.4", "fr", "de", start)
	first.Entry.Account = guest
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{},
		first,
		stored(1, 2, "2001:db8::/64", "ps", "", start.Add(time.Second)),
	)))

	s.Require().NoError(s.store.Save(ctx, changes(2, 1, map[ledger.Caller]ledger.Span{},
		stored(2, 3, "1.2.3.4", "fr", "", start.Add(time.Minute)),
	)))
	s.Equal(text("2001:db8::/64"), s.rows()[1].scope, "a take from the head on keeps its scope")

	s.Require().NoError(s.store.Save(ctx, changes(3, 2, map[ledger.Caller]ledger.Span{})))

	s.Equal([]row{
		{position: 0, tile: 1, scope: null(), account: text(guest), country: "fr", previous: "de", takenAt: start},
		{position: 1, tile: 2, scope: null(), account: null(), country: "ps", previous: "", takenAt: start.Add(time.Second)},
		{position: 2, tile: 3, scope: text("1.2.3.4"), account: null(), country: "fr", previous: "", takenAt: start.Add(time.Minute)},
	}, s.rows())
}

func (s *testSuite) TestABootLoadsOnlyTheTakesAndMarksFromTheHead() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{{Scope: "old"}: {Before: 1}, {Scope: "new"}: {Before: 3}},
		stored(0, 1, "old", "fr", "", start),
		stored(1, 2, "new", "fr", "", start),
		stored(2, 3, "new", "fr", "", start),
	)))

	s.Require().NoError(s.store.Save(ctx, changes(3, 2, map[ledger.Caller]ledger.Span{})))

	takes, marks := s.load()
	kept := stored(2, 3, "new", "fr", "", start)
	kept.Entry.Forgotten = true
	s.Equal([]inmemory_ledger_storage.Stored{kept}, takes)
	s.Equal(inmemory_ledger_storage.Marks{Head: 2, Forgotten: map[ledger.Caller]ledger.Span{{Scope: "new"}: {Before: 3}}}, marks)
	s.Len(s.rows(), 3)
}

func (s *testSuite) TestAnAnonymizedAccountsTakesKeepTheirTileFlagAndTime() {
	ctx := context.Background()
	gone, err := ledger.AccountIDOf(guest)
	s.Require().NoError(err)
	const other = "7c1d2e3f-4a5b-4c6d-8e7f-9a0b1c2d3e4f"

	takes := []inmemory_ledger_storage.Stored{
		stored(0, 1, "1.2.3.4", "fr", "", start),
		stored(1, 2, "1.2.3.4", "fr", "", start),
		stored(2, 3, "1.2.3.4", "de", "fr", start.Add(time.Hour)),
	}
	takes[0].Entry.Account, takes[1].Entry.Account, takes[2].Entry.Account = guest, other, guest
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, takes...)))
	s.Require().NoError(s.store.Save(ctx, changes(3, 1, map[ledger.Caller]ledger.Span{})))

	s.Require().NoError(s.store.AnonymizeTakes(ctx, gone))

	s.Equal([]row{
		{position: 0, tile: 1, scope: null(), account: null(), country: "fr", previous: "", takenAt: start},
		{position: 1, tile: 2, scope: text("1.2.3.4"), account: text(other), country: "fr", previous: "", takenAt: start},
		{position: 2, tile: 3, scope: text("1.2.3.4"), account: null(), country: "de", previous: "fr", takenAt: start.Add(time.Hour)},
	}, s.rows())
}

func (s *testSuite) TestAMarkOnlyMovesForward() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{{Scope: "bot"}: {Before: 5}})))
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{{Scope: "bot"}: {Before: 4}})))

	_, marks := s.load()
	s.Equal(map[ledger.Caller]ledger.Span{{Scope: "bot"}: {Before: 5}}, marks.Forgotten)
}

func (s *testSuite) TestSaveCopiesManyTakes() {
	const count = 100_000
	takes := make([]inmemory_ledger_storage.Stored, count)
	for i := range takes {
		takes[i] = stored(ledger.Position(i), uint32(i), "1.2.3.4", "fr", "", start)
	}

	s.Require().NoError(s.store.Save(context.Background(), changes(0, 0, map[ledger.Caller]ledger.Span{}, takes...)))

	loaded, _ := s.load()
	s.Len(loaded, count)
}

func (s *testSuite) TestAFailedSaveWritesNothing() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, stored(0, 1, "a", "fr", "", start))))

	err := s.store.Save(ctx, changes(1, 1, map[ledger.Caller]ledger.Span{{Scope: "bot"}: {Before: 2}},
		stored(1, 2, "a", "fr", "", start),
		stored(2, 1<<31, "a", "fr", "", start),
	))
	s.Require().Error(err)

	takes, marks := s.load()
	s.Equal([]inmemory_ledger_storage.Stored{stored(0, 1, "a", "fr", "", start)}, takes)
	s.Equal(inmemory_ledger_storage.Marks{Forgotten: map[ledger.Caller]ledger.Span{}}, marks)
}

func (s *testSuite) TestATakesAccountComesBackAndNoneIsNull() {
	ctx := context.Background()
	withAccount := stored(0, 1, "1.2.3.4", "fr", "", start)
	withAccount.Entry.Account = guest
	without := stored(1, 2, "1.2.3.4", "fr", "", start)

	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, withAccount, without)))

	var nulls int
	s.Require().NoError(s.db.On(ctx).QueryRowContext(ctx, `SELECT count(*) FROM ledger_events WHERE account IS NULL`).Scan(&nulls))
	s.Equal(1, nulls)

	takes, _ := s.load()
	s.Equal([]inmemory_ledger_storage.Stored{withAccount, without}, takes)
}

func (s *testSuite) TestAccountMarksAreKeptApartFromScopeMarks() {
	ctx := context.Background()
	marks := map[ledger.Caller]ledger.Span{{Scope: "bot"}: {Before: 2}, {Account: guest}: {Before: 4}}

	s.Require().NoError(s.store.Save(ctx, changes(0, 0, marks)))
	_, loaded := s.load()
	s.Equal(marks, loaded.Forgotten)

	s.Require().NoError(s.store.Save(ctx, changes(0, 3, map[ledger.Caller]ledger.Span{})))
	_, loaded = s.load()
	s.Equal(map[ledger.Caller]ledger.Span{{Account: guest}: {Before: 4}}, loaded.Forgotten, "the head drops account marks too")
}

func (s *testSuite) forgottenPositions() []int64 {
	rows, err := s.db.On(s.T().Context()).QueryContext(s.T().Context(),
		`SELECT position FROM ledger_events WHERE forgotten ORDER BY position`)
	s.Require().NoError(err)
	defer func() { s.Require().NoError(rows.Close()) }()

	var positions []int64
	for rows.Next() {
		var position int64
		s.Require().NoError(rows.Scan(&position))
		positions = append(positions, position)
	}
	s.Require().NoError(rows.Err())
	return positions
}

func (s *testSuite) TestAMarkForgetsTheEventsOfItsCallerBeforeItForGood() {
	ctx := s.T().Context()
	takes := []inmemory_ledger_storage.Stored{
		stored(0, 1, "1.2.3.4", "fr", "", start),
		stored(1, 2, "5.6.7.8", "fr", "", start),
		stored(2, 3, "1.2.3.4", "fr", "", start),
		stored(3, 4, "9.9.9.9", "fr", "", start),
		stored(4, 5, "9.9.9.9", "fr", "", start),
	}
	takes[0].Entry.Account, takes[3].Entry.Account, takes[4].Entry.Account = guest, guest, guest
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, takes...)))

	s.Require().NoError(s.store.Save(ctx, changes(5, 0, map[ledger.Caller]ledger.Span{{Scope: "1.2.3.4"}: {Before: 2}, {Account: guest}: {Before: 4}})))
	s.Equal([]int64{0, 3}, s.forgottenPositions(), "the scope's take before its mark, and the account's")

	s.Require().NoError(s.store.Save(ctx, changes(5, 5, map[ledger.Caller]ledger.Span{})))
	_, marks := s.load()
	s.Empty(marks.Forgotten)
	s.Equal([]int64{0, 3}, s.forgottenPositions(), "the events stay forgotten once the head drops the marks")
}

func (s *testSuite) TestAMarkForgetsNothingBeforeTheSeasonItWasReadFrom() {
	ctx := s.T().Context()
	takes := []inmemory_ledger_storage.Stored{
		stored(0, 1, "1.2.3.4", "fr", "", start),
		stored(1, 2, "1.2.3.4", "fr", "", start),
		stored(2, 3, "1.2.3.4", "fr", "", start),
		stored(3, 4, "5.6.7.8", "fr", "", start),
	}
	takes[0].Entry.Account, takes[2].Entry.Account, takes[3].Entry.Account = guest, guest, guest
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, takes...)))

	season := ledger.Span{From: 2, Before: 4}
	s.Require().NoError(s.store.Save(ctx, changes(4, 0, map[ledger.Caller]ledger.Span{
		{Scope: "1.2.3.4"}: season, {Account: guest}: season,
	})))

	s.Equal([]int64{2, 3}, s.forgottenPositions(), "an ended season never changes")
	s.Equal([]inmemory_ledger_storage.Stored{takes[2], takes[3]}, s.untold(), "nor is an ended season's take told")
	_, marks := s.load()
	s.Equal(map[ledger.Caller]ledger.Span{{Scope: "1.2.3.4"}: season, {Account: guest}: season}, marks.Forgotten)
}

func (s *testSuite) untold() []inmemory_ledger_storage.Stored {
	var untold []inmemory_ledger_storage.Stored
	s.Require().NoError(s.store.Untold(s.T().Context(), 10, func(position ledger.Position, entry ledger.Entry) {
		untold = append(untold, inmemory_ledger_storage.Stored{Position: position, Entry: entry})
	}))
	return untold
}

func (s *testSuite) TestEachEventAMarkForgetsWaitsToBeToldOnceInOrder() {
	ctx := s.T().Context()
	takes := []inmemory_ledger_storage.Stored{
		stored(0, 1, "1.2.3.4", "fr", "de", start),
		stored(1, 2, "5.6.7.8", "fr", "", start),
		stored(2, 3, "1.2.3.4", "fr", "", start),
		stored(3, 4, "9.9.9.9", "fr", "", start),
	}
	takes[3].Entry.Account = guest
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, takes...)))
	s.Empty(s.untold())

	s.Require().NoError(s.store.Save(ctx, changes(4, 0, map[ledger.Caller]ledger.Span{{Account: guest}: {Before: 4}})))
	s.Require().NoError(s.store.Save(ctx, changes(4, 0, map[ledger.Caller]ledger.Span{{Scope: "1.2.3.4"}: {Before: 3}, {Account: guest}: {Before: 4}})))

	untold := s.untold()
	s.Require().Len(untold, 3)
	s.Equal([]ledger.Position{0, 2, 3}, []ledger.Position{untold[0].Position, untold[1].Position, untold[2].Position})
	s.Equal(takes[0].Entry, untold[0].Entry)

	s.Require().NoError(s.store.Told(ctx, []ledger.Position{0, 3}))
	s.Require().NoError(s.store.Save(ctx, changes(4, 0, map[ledger.Caller]ledger.Span{{Scope: "1.2.3.4"}: {Before: 4}})))
	s.Equal([]inmemory_ledger_storage.Stored{takes[2]}, s.untold(), "an event forgotten already is not told again")
}

func (s *testSuite) TestForgottenEventsOutliveTheirScopes() {
	ctx := s.T().Context()
	old := stored(1, 1, "1.2.3.4", "fr", "de", start)
	waiting := stored(2, 2, "5.6.7.8", "es", "it", start.Add(time.Hour))
	recent := stored(3, 3, "9.9.9.9", "fr", "es", start.Add(4*24*time.Hour))
	old.Entry.Account, recent.Entry.Account = guest, guest
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, nil, old, waiting, recent)))

	// One scope expires before the account revert, another while its event waits for delivery.
	s.Require().NoError(s.store.Save(ctx, changes(4, 2, map[ledger.Caller]ledger.Span{{Scope: waiting.Entry.Scope}: {Before: 3}})))
	s.Require().NoError(s.store.Save(ctx, changes(4, 3, map[ledger.Caller]ledger.Span{{Account: guest}: {Before: 4}})))

	old.Entry.Scope, waiting.Entry.Scope = "", ""
	s.Equal([]inmemory_ledger_storage.Stored{old, waiting, recent}, s.untold())
	s.Require().NoError(s.store.Told(ctx, []ledger.Position{old.Position, waiting.Position}))
	s.Equal([]inmemory_ledger_storage.Stored{recent}, s.untold())
}

func (s *testSuite) TestLoadingALiveEventStillRequiresItsScope() {
	ctx := s.T().Context()
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, nil, stored(1, 1, "1.2.3.4", "fr", "de", start))))
	_, err := s.db.On(ctx).ExecContext(ctx, `UPDATE ledger_events SET scope = NULL WHERE position = 1`)
	s.Require().NoError(err)

	_, err = s.store.Load(ctx, func(inmemory_ledger_storage.Stored) { s.Fail("loaded a live event without its scope") })
	s.Require().ErrorContains(err, "scope")
}

func (s *testSuite) TestEachEventComesBackWithItsMapAndItsBoard() {
	ctx := context.Background()
	inArena := stored(1, 4, "1.2.3.4", "de", "", start)
	inArena.Entry.Stage = clicks.MapID("battle").On(clicks.TestBoard)
	onEarth2 := stored(2, 4, "1.2.3.4", "pl", "", start)
	onEarth2.Entry.Stage = clicks.World.On(eras.Earth2.ID)

	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{},
		stored(0, 3, "1.2.3.4", "fr", "", start), inArena, onEarth2)))

	takes, _ := s.load()
	s.Equal([]inmemory_ledger_storage.Stored{stored(0, 3, "1.2.3.4", "fr", "", start), inArena, onEarth2}, takes)
}

func withPayload(position ledger.Position, kind, payload string) inmemory_ledger_storage.Stored {
	entry := stored(position, 7, "1.2.3.4", "", "il", start)
	entry.Entry.Kind, entry.Entry.Payload = kind, []byte(payload)
	return entry
}

func (s *testSuite) TestAnEntryOfAnyKindComesBackWithItsPayload() {
	ctx := context.Background()
	_, err := s.db.On(ctx).ExecContext(ctx, `ALTER TYPE ledger_event_kind ADD VALUE IF NOT EXISTS 'quake'`)
	s.Require().NoError(err)
	quake := withPayload(1, "quake", `{"magnitude": 7}`)
	quake.Entry.Account = guest

	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{},
		stored(0, 3, "1.2.3.4", "fr", "", start), quake)))

	takes, _ := s.load()
	s.Require().Len(takes, 2)
	s.Equal(stored(0, 3, "1.2.3.4", "fr", "", start), takes[0], "an entry with no payload comes back with none")
	s.JSONEq(`{"magnitude": 7}`, string(takes[1].Entry.Payload))
	takes[1].Entry.Payload = quake.Entry.Payload
	s.Equal(quake, takes[1], "the store reads no kind")
}

func (s *testSuite) TestTheTypeHoldsEveryKindTheLedgerWrites() {
	kinds := ledger.Kinds()
	entries := make([]inmemory_ledger_storage.Stored, 0, len(kinds))
	for _, kind := range kinds {
		entries = append(entries, withPayload(ledger.Position(len(entries)), kind, `{}`))
	}

	s.Require().NoError(s.store.Save(context.Background(), changes(0, 0, map[ledger.Caller]ledger.Span{}, entries...)),
		"a kind the type does not hold stops every flush: add it in a migration")
}

func (s *testSuite) TestAKindTheTypeDoesNotHoldWritesNothing() {
	ctx := context.Background()

	s.Require().Error(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{},
		stored(0, 3, "1.2.3.4", "fr", "", start), withPayload(1, "meteor", `{}`))))

	s.Empty(s.rows())
}

func (s *testSuite) TestAPayloadIsKeptAsJSONBesideTheTileItIsAbout() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{},
		withPayload(0, "bomb", `{"cleared": [{"tile": 7, "owner": "il"}]}`))))

	s.Equal([]row{{position: 0, tile: 7, scope: text("1.2.3.4"), account: null(), country: "", previous: "il", takenAt: start}},
		s.rows())

	var kind, payload string
	s.Require().NoError(s.db.On(ctx).QueryRowContext(ctx, `SELECT kind, payload->'cleared'->0->>'owner' FROM ledger_events`).Scan(&kind, &payload))
	s.Equal("bomb", kind)
	s.Equal("il", payload)
}

func (s *testSuite) TestATakeIsARowOfItsKindWithNoPayload() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, stored(0, 1, "a", "fr", "", start))))

	var (
		kind    string
		payload sql.NullString
	)
	s.Require().NoError(s.db.On(ctx).QueryRowContext(ctx, `SELECT kind, payload::text FROM ledger_events`).Scan(&kind, &payload))
	s.Equal("take", kind)
	s.False(payload.Valid)
}

func (s *testSuite) TestTheHeadBlanksTheScopeOfAnEntryWithAPayloadToo() {
	ctx := context.Background()
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{}, withPayload(0, "bomb", `{}`))))
	s.Require().NoError(s.store.Save(ctx, changes(1, 1, map[ledger.Caller]ledger.Span{})))

	s.Equal(null(), s.rows()[0].scope)
}

func (s *testSuite) TestABombingReadsBackAsTheBombingItWas() {
	ctx := context.Background()
	bombing := ledger.Bombing{Scope: "1.2.3.4", Account: guest, At: start, Blast: clicks.Blast{
		Tile: 7, CountryID: "de", Point: clicks.Vec3{X: 0.6, Z: 0.8}, Radius: 0.032,
		Cleared: []uint32{3, 7, 9}, Owners: []string{"fr", "il", "fr"}, Struck: []uint32{8}, Left: []int{0}, StruckOwners: []string{"de"},
	}}
	entry, err := bombing.Entry()
	s.Require().NoError(err)
	entry.Stage = clicks.WorldStage
	s.Require().NoError(s.store.Save(ctx, changes(0, 0, map[ledger.Caller]ledger.Span{},
		inmemory_ledger_storage.Stored{Entry: entry})))

	takes, _ := s.load()
	s.Require().Len(takes, 1)
	read, err := ledger.EventOf(takes[0].Entry)
	s.Require().NoError(err)
	s.Equal(bombing, read, "postgres reorders the keys of its JSON, and the bombing does not mind")
}

func (s *testSuite) TestHowFarTheLedgerWasToldIsKept() {
	ctx := s.T().Context()

	s.Require().NoError(s.store.SaveRelayed(ctx, 41))
	s.Require().NoError(s.store.SaveRelayed(ctx, 42))

	relayed, err := s.store.Relayed(ctx)
	s.Require().NoError(err)
	s.Equal(ledger.Position(42), relayed)
}
