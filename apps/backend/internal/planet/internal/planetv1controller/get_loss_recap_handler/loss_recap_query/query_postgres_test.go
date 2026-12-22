package loss_recap_query_test

import (
	"context"
	"database/sql"
	"encoding/binary"
	"iter"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/postgres_era_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_loss_recap_handler/loss_recap_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets/postgres_reset_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var server cppgtest.Server

func TestMain(m *testing.M) { server.Run(m) }

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db     *cppg.Postgres
	ledger *postgres_ledger_store.Store
	clock  *cptime.FixedClock
	tiles  *stubTiles
	events []ledger.Event
}

const (
	ada allegiances.Account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	bob allegiances.Account = "5c0ffee0-1d2e-4f3a-8b4c-5d6e7f8a9b0c"
)

var (
	now  = time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	left = now.Add(-8 * time.Hour)
)

type stubTiles struct {
	playing clicks.Stage
	now     clicks.DenseBatch
}

func (s *stubTiles) Stage() clicks.Stage { return s.playing }

func (s *stubTiles) StateBatchDense(uint32, uint32) (clicks.DenseBatch, error) { return s.now, nil }

type line struct{}

func (line) Neighbours(id uint32) []uint32 { return []uint32{id - 1, id + 1} }

func (line) Position(id uint32) (clicks.Vec3, bool) { return clicks.Vec3{X: float64(id)}, true }

func mapOf(owners ...string) clicks.DenseBatch {
	batch := clicks.DenseBatch{Start: 1, Codes: []string{""}}
	codes := map[string]uint16{"": 0}
	for _, owner := range owners {
		code, known := codes[owner]
		if !known {
			code = uint16(len(batch.Codes)) //nolint:gosec // a few flags.
			codes[owner] = code
			batch.Codes = append(batch.Codes, owner)
		}
		batch.Tiles = binary.LittleEndian.AppendUint16(batch.Tiles, code)
	}
	return batch
}

func repeated(owner string, n int) []string {
	return slices.Repeat([]string{owner}, n)
}

func (s *testSuite) SetupSuite() {
	s.db = server.OpenNewSchema(s.T(), "planet", migrations.FS)
	s.ledger = postgres_ledger_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.Require().NoError(eras.Reseed(s.T().Context(), s.db))
	s.clock = cptime.NewFixedClock(now)
	s.tiles = &stubTiles{playing: clicks.WorldStage}
	s.events = nil
	s.pledge(ada, "fr", now.Add(-200*time.Hour))
}

func (s *testSuite) query() *loss_recap_query.PostgresQuery {
	kept := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, s.ledger, nil)
	s.Require().NoError(kept.Load(s.T().Context()))
	return s.queryWith(kept)
}

func (s *testSuite) queryWith(kept loss_recap_query.Ledger) *loss_recap_query.PostgresQuery {
	return loss_recap_query.NewPostgresQuery(s.db, s.tiles, kept, line{}, postgres_era_store.New(s.db),
		postgres_reset_store.New(s.db), s.clock)
}

func (s *testSuite) pledge(account allegiances.Account, flag string, at time.Time) {
	_, err := s.db.On(s.T().Context()).ExecContext(s.T().Context(), `
		INSERT INTO allegiances (account, flag, changed_at) VALUES ($1, $2, $3)
		ON CONFLICT (account) DO UPDATE SET flag = EXCLUDED.flag, changed_at = EXCLUDED.changed_at`,
		string(account), flag, at)
	s.Require().NoError(err)
}

func (s *testSuite) record(events ...ledger.Event) {
	s.events = append(s.events, events...)
	stored := make([]inmemory_ledger_storage.Stored, 0, len(s.events))
	for i, event := range s.events {
		entry, err := event.Entry()
		s.Require().NoError(err)
		entry.Stage = ledger.StageOf(event)
		stored = append(stored, inmemory_ledger_storage.Stored{Position: ledger.Position(i + 1), Entry: entry}) //nolint:gosec // a few events.
	}
	s.Require().NoError(s.ledger.Save(s.T().Context(), inmemory_ledger_storage.Changes{
		Entries: slices.Values(stored), Marks: inmemory_ledger_storage.Marks{Forgotten: map[ledger.Caller]ledger.Span{}},
	}))
}

func take(tile uint32, previous, country string, at time.Time) ledger.Taking {
	return ledger.Taking{Tile: tile, Scope: "203.0.113.7", Account: string(bob), Country: country, Previous: previous, At: at}
}

func takes(from, to uint32, previous, country string, at time.Time) []ledger.Event {
	var taken []ledger.Event
	for tile := from; tile <= to; tile++ {
		taken = append(taken, take(tile, previous, country, at))
	}
	return taken
}

func (s *testSuite) recap(since time.Time) *planetv1.LossRecap {
	answer, err := s.query().Recap(s.T().Context(), ada, "fr", since)
	s.Require().NoError(err)
	return answer.GetRecap()
}

func (s *testSuite) TestEachTakerIsCountedTheMostFirstAndAimedAtTheMiddleOfItsLargestGroup() {
	s.tiles.now = mapOf(slices.Concat(
		repeated("de", 8), repeated("fr", 1), repeated("it", 6), []string{"fr", "", "ru", "fr"},
		repeated("de", 2), repeated("fr", 3), []string{"es", "fr", "pl", "fr", "fr", "fr", "de"},
	)...)
	s.record(take(18, "fr", "ru", left.Add(-time.Hour)))
	s.record(takes(1, 8, "fr", "de", left.Add(time.Hour))...)
	s.record(takes(10, 15, "fr", "it", left.Add(2*time.Hour))...)
	s.record(takes(20, 21, "fr", "de", left.Add(3*time.Hour))...)
	s.record(
		take(16, "fr", "de", left.Add(time.Hour)),
		take(16, "de", "fr", left.Add(2*time.Hour)),
		ledger.Bombing{Scope: "203.0.113.8", Account: string(bob), At: left.Add(time.Hour), Blast: clicks.Blast{
			Tile: 17, CountryID: "de", Cleared: []uint32{17}, Owners: []string{"fr"},
		}},
		take(25, "fr", "es", left.Add(4*time.Hour)),
		take(27, "fr", "pl", left.Add(4*time.Hour)),
		take(31, "jp", "fr", left.Add(time.Hour)),
		take(31, "fr", "de", left.Add(5*time.Hour)),
	)

	s.True(proto.Equal(&planetv1.LossRecap{
		Tiles: 18,
		Takers: []*planetv1.LossTaker{
			{CountryId: "de", Tiles: 10, TileId: 4},
			{CountryId: "it", Tiles: 6, TileId: 12},
			{CountryId: "es", Tiles: 1, TileId: 25},
		},
		Board: "earth-1",
	}, s.recap(left)), "taken back, cleared, lost before or won since are no loss; pl ties es and comes after it")
}

func (s *testSuite) TestATileMovedByItsHolderIsNoLoss() {
	s.tiles.now = mapOf(slices.Concat(repeated("r-moved", 12), repeated("de", 10))...)
	s.record(takes(13, 22, "fr", "de", left.Add(time.Hour))...)
	moved := make([]clicks.Recolored, 0, 12)
	for tile := uint32(1); tile <= 12; tile++ {
		moved = append(moved, clicks.Recolored{Tile: tile, Previous: "fr"})
	}
	s.record(ledger.Moving{Scope: "203.0.113.9", Account: string(bob), Country: "r-moved", At: left.Add(time.Hour), Moved: moved})

	s.Equal(uint32(10), s.recap(left).GetTiles())
}

func (s *testSuite) TestTilesAClashGaveAwayAreNoLoss() {
	s.tiles.now = mapOf(repeated("de", 22)...)
	s.record(takes(13, 22, "fr", "de", left.Add(time.Hour))...)
	moved := make([]clicks.Recolored, 0, 12)
	for tile := uint32(1); tile <= 12; tile++ {
		moved = append(moved, clicks.Recolored{Tile: tile, Previous: "fr"})
	}
	s.record(ledger.Transferring{
		Transfer: clicks.TransferID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e07")), From: string(ada),
		Account: string(bob), Country: "de", At: left.Add(2 * time.Hour), Moved: moved,
	})

	s.Equal(uint32(10), s.recap(left).GetTiles(), "a clash is a fight the player chose: its bet is no take")
}

func (s *testSuite) TestTooFewTilesLostShowNothing() {
	s.tiles.now = mapOf(slices.Concat(repeated("de", 9), repeated("fr", 20))...)
	s.record(takes(1, 9, "fr", "de", left.Add(time.Hour))...)

	s.Nil(s.recap(left), "9 tiles on earth-1")

	s.tiles.now = mapOf(slices.Concat(repeated("de", 10), repeated("fr", 20))...)
	s.record(take(10, "fr", "de", left.Add(2*time.Hour)))

	s.Equal(uint32(10), s.recap(left).GetTiles())
}

func (s *testSuite) TestASmallShareOfALargeFlagShowsNothing() {
	s.tiles.now = mapOf(slices.Concat(repeated("de", 15), repeated("fr", 985))...)
	s.record(takes(1, 15, "fr", "de", left.Add(time.Hour))...)

	s.Nil(s.recap(left), "15 of 1,000 tiles is under 2%")

	s.tiles.now = mapOf(slices.Concat(repeated("de", 20), repeated("fr", 980))...)
	s.record(takes(16, 20, "fr", "de", left.Add(2*time.Hour))...)

	s.Equal(uint32(20), s.recap(left).GetTiles())
}

func (s *testSuite) TestNoMoreThanTheLast72HoursAreRead() {
	s.tiles.now = mapOf(slices.Concat(repeated("de", 12), repeated("it", 12))...)
	s.record(takes(1, 12, "fr", "de", now.Add(-80*time.Hour))...)
	s.record(takes(13, 24, "fr", "it", now.Add(-time.Hour))...)

	s.True(proto.Equal(&planetv1.LossRecap{
		Tiles:  12,
		Takers: []*planetv1.LossTaker{{CountryId: "it", Tiles: 12, TileId: 18}},
		Board:  "earth-1",
	}, s.recap(now.Add(-100*time.Hour))))
}

// Count streamed ledger reads separately from the point lookups that locate the window.
type watchedDB struct {
	cppg.Conn
	ranges [][]any
}

func (db *watchedDB) On(ctx context.Context) cppg.Querier {
	return watchedQuery{Querier: db.Conn.On(ctx), db: db}
}

type watchedQuery struct {
	cppg.Querier
	db *watchedDB
}

func (q watchedQuery) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	q.db.ranges = append(q.db.ranges, args)
	return q.Querier.QueryContext(ctx, query, args...) //nolint:wrapcheck // observe the real query.
}

func (s *testSuite) TestReplayStreamsOnlyEvictedRowsAndCarriesTheirErasureIntoMemory() {
	ctx := s.T().Context()
	s.tiles.now = mapOf(repeated("de", 10)...)
	s.record(take(1, "", "fr", left.Add(-time.Hour)))
	// A revert right before since is inside the ledger search's minute of slack.
	s.record(takes(1, 10, "fr", "it", left.Add(-30*time.Second))...)
	s.record(takes(1, 10, "it", "de", left)...)
	s.Require().NoError(s.ledger.Save(ctx, inmemory_ledger_storage.Changes{
		From: 22, Entries: slices.Values([]inmemory_ledger_storage.Stored{}),
		Marks: inmemory_ledger_storage.Marks{Forgotten: map[ledger.Caller]ledger.Span{
			{Account: string(bob)}: {From: 2, Before: 12},
		}},
	}))
	account, err := ledger.AccountIDOf(string(bob))
	s.Require().NoError(err)
	s.Require().NoError(s.ledger.AnonymizeTakes(ctx, account))

	for _, test := range []struct {
		cap    int
		ranges [][]any
	}{
		{0, nil},
		{15, [][]any{{int64(2), int64(7)}}},
		{10, [][]any{{int64(2), int64(12)}}},
		{4, [][]any{{int64(2), int64(18)}}},
	} {
		kept := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{MaxTakes: test.cap}, s.ledger, nil)
		s.Require().NoError(kept.Load(ctx))
		db := &watchedDB{Conn: s.db}
		query := loss_recap_query.NewPostgresQuery(db, s.tiles, kept, line{}, postgres_era_store.New(s.db),
			postgres_reset_store.New(s.db), s.clock)
		answer, err := query.Recap(ctx, ada, "fr", left)
		s.Require().NoError(err)
		s.Equal(test.ranges, db.ranges, "cap %d", test.cap)
		s.True(proto.Equal(&planetv1.LossRecap{
			Tiles: 10, Board: "earth-1", Takers: []*planetv1.LossTaker{{CountryId: "de", Tiles: 10, TileId: 5}},
		}, answer.GetRecap()), "cap %d, got %v", test.cap, answer.GetRecap())
	}
}

type interrupted struct {
	cancel context.CancelFunc
	read   int
}

func (l *interrupted) SavedEntries(ledger.Position) (ledger.Position, iter.Seq[ledger.Entry]) {
	return 0, func(yield func(ledger.Entry) bool) {
		l.cancel()
		for range 10 {
			l.read++
			if !yield(ledger.Entry{Stage: clicks.WorldStage, Kind: "take", At: left}) {
				break
			}
		}
	}
}

func (s *testSuite) TestCancellationStopsTheInMemoryReplay() {
	ctx, cancel := context.WithCancel(s.T().Context())
	defer cancel()
	kept := &interrupted{cancel: cancel}
	_, err := s.queryWith(kept).Recap(ctx, ada, "fr", left)
	s.Require().ErrorIs(err, context.Canceled)
	s.Equal(1, kept.read)
}

func (s *testSuite) TestATransferAtThePlayersDepartureKeepsItsDatabaseTimestamp() {
	ctx := s.T().Context()
	kept := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, s.ledger, nil)
	s.Require().NoError(kept.Load(ctx))
	// A normal append flushes at whole seconds; a transfer is saved directly by its transaction.
	kept.Append(clicks.WorldStage, take(11, "de", "fr", left.Add(123*time.Millisecond)))
	offsets := []time.Duration{500, 1500, 123_456_789, 499_999_499, 499_999_500, 499_999_501, 999_999_500}
	events := make([]ledger.Event, 0, len(offsets))
	for i, ns := range offsets {
		events = append(events, ledger.Transferring{
			Transfer: clicks.TransferID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e07")), From: string(ada),
			Account: string(bob), Country: "fr", At: left.Add(ns),
			Moved: []clicks.Recolored{{Tile: uint32(i + 1), Previous: "it"}},
		})
	}
	s.Require().NoError(kept.AppendWith(ctx, clicks.WorldStage, s.db, func(context.Context) ([]ledger.Event, error) {
		return events, nil
	}))
	s.tiles.now = mapOf(repeated("de", 12)...)
	for _, event := range takes(1, 12, "fr", "de", left.Add(time.Minute)) {
		kept.Append(clicks.WorldStage, event)
	}
	s.Require().NoError(kept.Flush(ctx))
	var saved []time.Time
	_, err := s.ledger.Load(ctx, func(row inmemory_ledger_storage.Stored) {
		saved = append(saved, row.Entry.At)
	})
	s.Require().NoError(err)
	s.Require().Equal(left, saved[0])

	restarted := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, s.ledger, nil)
	s.Require().NoError(restarted.Load(ctx))
	for _, store := range []*inmemory_ledger_storage.Storage{kept, restarted} {
		_, entries := store.SavedEntries(0)
		var got []time.Time
		for entry := range entries {
			got = append(got, entry.At)
		}
		s.Equal(saved, got)
		// Three tiles were acquired at or after departure, so nine of the twelve losses count.
		answer, err := s.queryWith(store).Recap(ctx, ada, "fr", left.Add(500*time.Millisecond))
		s.Require().NoError(err)
		s.Nil(answer.GetRecap())
	}
}

func (s *testSuite) TestNothingIsLostBeforeTheReturn() {
	s.tiles.now = mapOf(repeated("de", 12)...)
	s.record(takes(1, 12, "fr", "de", left.Add(time.Hour))...)

	s.Nil(s.recap(now.Add(time.Minute)))
	s.NotNil(s.recap(left))
}

func (s *testSuite) TestOnlyTheFlagPlayedThenAndStillIsRecapped() {
	s.tiles.now = mapOf(repeated("de", 12)...)
	s.record(takes(1, 12, "fr", "de", left.Add(time.Hour))...)

	nobody, err := s.query().Recap(s.T().Context(), allegiances.NoAccount, "fr", left)
	s.Require().NoError(err)
	s.Nil(nobody.GetRecap(), "a caller with no account")

	stranger, err := s.query().Recap(s.T().Context(), bob, "fr", left)
	s.Require().NoError(err)
	s.Nil(stranger.GetRecap(), "an account that plays no flag")

	other, err := s.query().Recap(s.T().Context(), ada, "de", left)
	s.Require().NoError(err)
	s.Nil(other.GetRecap(), "a flag the caller does not play")

	s.pledge(ada, "fr", left.Add(time.Minute))
	s.Nil(s.recap(left), "a flag changed back since")
}

func (s *testSuite) TestAResetSinceShowsNothing() {
	s.tiles.now = mapOf(repeated("de", 12)...)
	s.record(takes(1, 12, "fr", "de", left.Add(time.Hour))...)
	_, err := postgres_reset_store.New(s.db).Keep(s.T().Context(), resets.Reset{ID: "season-2", At: left.Add(30 * time.Minute)})
	s.Require().NoError(err)

	s.Nil(s.recap(left))
	s.NotNil(s.recap(left.Add(time.Hour)), "a reset before the player left")
}

func (s *testSuite) TestASwitchOfTheWorldsBoardSinceShowsNothing() {
	ctx := s.T().Context()
	s.tiles.now = mapOf(repeated("de", 12)...)
	s.record(takes(1, 12, "fr", "de", left.Add(time.Hour))...)
	s.Require().NoError(eras.KeepFixture(ctx, s.db))
	s.Require().NoError(postgres_era_store.New(s.db).Start(ctx, clicks.World.On(eras.Fixture.ID), left.Add(30*time.Minute)))

	s.Nil(s.recap(left))
}

func (s *testSuite) TestAnArenaSinceOrNowShowsNothing() {
	ctx := s.T().Context()
	s.tiles.now = mapOf(repeated("de", 12)...)
	s.record(takes(1, 12, "fr", "de", left.Add(time.Hour))...)

	s.tiles.playing = clicks.MapID("battle-1").On(eras.Earth1.ID)
	s.Nil(s.recap(left), "an arena plays")
	s.tiles.playing = clicks.WorldStage

	_, err := s.db.On(ctx).ExecContext(ctx, `INSERT INTO closed_arenas (id, closed_at) VALUES ('battle-1', $1)`,
		left.Add(30*time.Minute))
	s.Require().NoError(err)
	s.Nil(s.recap(left), "an arena closed since")

	_, err = s.db.On(ctx).ExecContext(ctx, `INSERT INTO arenas (id, ends_at, opened_at, freeze_ms) VALUES ('battle-2', $1, $2, 0)`,
		now.Add(time.Hour), left.Add(-time.Hour))
	s.Require().NoError(err)
	s.NotNil(s.recap(left.Add(time.Hour)), "an arena opened and closed before the player left")
	_, err = s.db.On(ctx).ExecContext(ctx, `UPDATE arenas SET opened_at = $1`, left.Add(2*time.Hour))
	s.Require().NoError(err)
	s.Nil(s.recap(left.Add(time.Hour)), "an arena opened since")
}
