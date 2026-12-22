package takes_by_country_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada   = accounts.AccountID{15: 1}
	grace = accounts.AccountID{15: 2}
	at    = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
)

type tiles struct {
	For     int64
	Against int64
}

func took(flag takes_by_country.Country, from map[takes_by_country.Country]uint32) takes_by_country.Takes {
	return takes_by_country.Takes{Flag: flag, From: from}
}

func take(position takes_by_country.Position, first uint32, when time.Time, takes takes_by_country.Takes) takes_by_country.Take {
	return takes_by_country.Take{Position: position, FirstIndex: first, At: when, Takes: takes}
}

var frFromDe = took("fr", map[takes_by_country.Country]uint32{"de": 2, takes_by_country.Nobody: 1})

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite
	db         *cppg.Postgres
	projection *takes_by_country.PostgresProjection
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "progression", migrations.FS)
	s.projection = takes_by_country.NewPostgresProjection(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) count(account accounts.AccountID, takes ...takes_by_country.Take) {
	s.Require().NoError(s.projection.Count(s.T().Context(), account, takes))
}

func (s *testSuite) takeOff(account accounts.AccountID, forgotten ...takes_by_country.Forgotten) {
	s.Require().NoError(s.projection.TakeOff(s.T().Context(), account, forgotten))
}

func (s *testSuite) tiles(account accounts.AccountID) map[takes_by_country.Country]tiles {
	rows, err := s.db.On(s.T().Context()).QueryContext(s.T().Context(), `
		SELECT country, taken_for, taken_against FROM takes_by_country WHERE account_id = $1 AND (taken_for, taken_against) <> (0, 0)
	`, uuid.UUID(account))
	s.Require().NoError(err)
	defer func() { s.Require().NoError(rows.Close()) }()

	read := map[takes_by_country.Country]tiles{}
	for rows.Next() {
		var (
			country string
			kept    tiles
		)
		s.Require().NoError(rows.Scan(&country, &kept.For, &kept.Against))
		read[takes_by_country.Country(country)] = kept
	}
	s.Require().NoError(rows.Err())
	return read
}

func (s *testSuite) bounds(asked ...accounts.AccountID) map[accounts.AccountID]takes_by_country.Bound {
	bounds, err := s.projection.UnfilledBounds(s.T().Context(), asked)
	s.Require().NoError(err)
	return bounds
}

func (s *testSuite) TestEachTakeCountsForItsFlagAndAgainstTheFlagItWasTakenFrom() {
	s.count(ada, take(1, 0, at, frFromDe), take(3, 0, at, took("fr", map[takes_by_country.Country]uint32{"fr": 1, "es": 1})))
	s.count(grace, take(2, 0, at, took("it", map[takes_by_country.Country]uint32{"fr": 4})))

	s.Equal(map[takes_by_country.Country]tiles{"fr": {For: 5}, "de": {Against: 2}, "es": {Against: 1}}, s.tiles(ada))
	s.Equal(map[takes_by_country.Country]tiles{"it": {For: 4}, "fr": {Against: 4}}, s.tiles(grace))
}

func (s *testSuite) TestATakeToldTwiceInAnyOrderCountsOnce() {
	enclosure := []takes_by_country.Take{take(9, 0, at, frFromDe), take(9, 3, at, frFromDe), take(12, 0, at, frFromDe)}

	s.count(ada, enclosure[2], enclosure[0])
	s.count(ada, enclosure...)
	s.count(ada, enclosure[1], enclosure[1])

	s.Equal(map[takes_by_country.Country]tiles{"fr": {For: 9}, "de": {Against: 6}}, s.tiles(ada))
}

func (s *testSuite) TestARevertTakesItsTakesOffOnceWhetherToldBeforeOrAfterThem() {
	revert := takes_by_country.Forgotten{Position: 9, Takes: frFromDe}

	s.count(ada, take(9, 0, at, frFromDe), take(11, 0, at, frFromDe))
	s.takeOff(ada, revert, revert)
	s.takeOff(ada, revert)
	s.takeOff(grace, revert)
	s.count(grace, take(9, 0, at, frFromDe), take(11, 0, at, frFromDe))

	want := map[takes_by_country.Country]tiles{"fr": {For: 3}, "de": {Against: 2}}
	s.Equal(want, s.tiles(ada))
	s.Equal(want, s.tiles(grace))
}

func (s *testSuite) TestATakeOlderThanTheWindowBeforeTheNewestIsNotCountedAndLeavesTheTable() {
	s.count(ada, take(1, 0, at, frFromDe), take(2, 0, at.Add(time.Hour), frFromDe))
	s.count(ada, take(3, 0, at.Add(49*time.Hour), frFromDe))
	s.count(ada, take(1, 0, at, frFromDe), take(4, 0, at.Add(30*time.Minute), frFromDe))

	s.Equal(map[takes_by_country.Country]tiles{"fr": {For: 9}, "de": {Against: 6}}, s.tiles(ada))
	var kept []int64
	rows, err := s.db.On(s.T().Context()).QueryContext(s.T().Context(), `SELECT position FROM takes_by_country_takes ORDER BY position`)
	s.Require().NoError(err)
	defer func() { s.Require().NoError(rows.Close()) }()
	for rows.Next() {
		var position int64
		s.Require().NoError(rows.Scan(&position))
		kept = append(kept, position)
	}
	s.Require().NoError(rows.Err())
	s.Equal([]int64{2, 3}, kept)
}

func (s *testSuite) TestCountingOneTakeDoesNotReadTheWholeWindowOrRewriteTheFirstPosition() {
	ctx := s.T().Context()
	// Ada has 4,000 takes in the window. Only the oldest expires on her next take.
	// Other accounts still have older windows, so the cutoff alone is not selective.
	s.count(ada, take(0, 0, at, frFromDe))
	_, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO takes_by_country_takes (account_id, position, first_index, taken_at)
		SELECT CASE WHEN n % 20 = 0 THEN $1::uuid ELSE md5((n % 20)::text)::uuid END, n, 0,
			$2::timestamptz + n * interval '1 second' - (n % 20) * interval '3 days'
		FROM generate_series(1, 79999) n`, uuid.UUID(ada), at)
	s.Require().NoError(err)
	_, err = s.db.On(ctx).ExecContext(ctx, "ANALYZE takes_by_country_takes")
	s.Require().NoError(err)

	err = s.db.InTx(ctx, func(ctx context.Context) error {
		// The connection can still have unflushed counters from earlier transactions.
		stats := func() (reads, updates int64) {
			s.Require().NoError(s.db.On(ctx).QueryRowContext(ctx, `
				SELECT takes.seq_tup_read + takes.idx_tup_fetch, bounds.n_tup_upd
				FROM pg_stat_xact_user_tables takes, pg_stat_xact_user_tables bounds
				WHERE takes.relid = 'takes_by_country_takes'::regclass
				  AND bounds.relid = 'takes_by_country_bounds'::regclass`).Scan(&reads, &updates))
			return reads, updates
		}
		beforeReads, beforeUpdates := stats()
		next := take(80000, 0, at.Add(48*time.Hour+20*time.Second), frFromDe)
		s.Require().NoError(s.projection.Count(ctx, ada, []takes_by_country.Take{next}))
		reads, updates := stats()
		s.Less(reads-beforeReads, int64(10))
		s.Equal(beforeUpdates, updates)
		return nil
	})
	s.Require().NoError(err)
	var oldest, kept int64
	s.Require().NoError(s.db.On(ctx).QueryRowContext(ctx, `
		SELECT min(position), count(*) FROM takes_by_country_takes WHERE account_id = $1`,
		uuid.UUID(ada)).Scan(&oldest, &kept))
	s.Equal(int64(20), oldest)
	s.Equal(int64(4000), kept)
}

func (s *testSuite) TestTheLedgerFillsTheTakesBelowTheFirstHeardOnce() {
	s.count(ada, take(40, 0, at, frFromDe))
	s.Equal(map[accounts.AccountID]takes_by_country.Bound{ada: {Before: 40}, grace: {End: true}}, s.bounds(ada, grace))

	ledger := takes_by_country.LedgerTakes{
		Takes:     []takes_by_country.Takes{frFromDe, took("fr", map[takes_by_country.Country]uint32{"it": 5})},
		Forgotten: []takes_by_country.Forgotten{{Position: 7, Takes: frFromDe}},
	}
	s.Require().NoError(s.projection.Fill(s.T().Context(), ada, 40, ledger))
	s.Require().NoError(s.projection.Fill(s.T().Context(), ada, 40, ledger))
	s.count(ada, take(12, 0, at, frFromDe))

	s.Equal(map[takes_by_country.Country]tiles{"fr": {For: 8}, "de": {Against: 2}, "it": {Against: 5}}, s.tiles(ada))
	s.Equal(map[accounts.AccountID]takes_by_country.Bound{grace: {End: true}}, s.bounds(ada, grace))
}

func (s *testSuite) TestAFillBelowATakeCountedWhileTheLedgerWasReadChangesNothing() {
	s.count(ada, take(40, 0, at, frFromDe))
	s.count(ada, take(30, 0, at, frFromDe))

	s.Require().ErrorIs(s.projection.Fill(s.T().Context(), ada, 40, takes_by_country.LedgerTakes{
		Takes: []takes_by_country.Takes{frFromDe, frFromDe}, Forgotten: []takes_by_country.Forgotten{},
	}), takes_by_country.ErrHeardBelow)

	s.Equal(map[takes_by_country.Country]tiles{"fr": {For: 6}, "de": {Against: 4}}, s.tiles(ada))
	s.Equal(map[accounts.AccountID]takes_by_country.Bound{ada: {Before: 30}}, s.bounds(ada))
}

func (s *testSuite) TestAFillTakesOffOnlyTheForgottenEventsNotTakenOffYet() {
	s.takeOff(ada, takes_by_country.Forgotten{Position: 7, Takes: frFromDe})

	s.Require().NoError(s.projection.Fill(s.T().Context(), ada, 40, takes_by_country.LedgerTakes{
		Takes:     []takes_by_country.Takes{frFromDe, frFromDe, frFromDe},
		Forgotten: []takes_by_country.Forgotten{{Position: 7, Takes: frFromDe}, {Position: 8, Takes: frFromDe}},
	}))

	s.Equal(map[takes_by_country.Country]tiles{"fr": {For: 3}, "de": {Against: 2}}, s.tiles(ada))
}

func (s *testSuite) TestAForgottenAccountKeepsNothing() {
	s.count(ada, take(40, 0, at, frFromDe))
	s.takeOff(ada, takes_by_country.Forgotten{Position: 40, Takes: frFromDe})
	s.Require().NoError(s.projection.Fill(s.T().Context(), ada, 40, takes_by_country.LedgerTakes{
		Takes: []takes_by_country.Takes{frFromDe}, Forgotten: []takes_by_country.Forgotten{},
	}))

	s.Require().NoError(s.projection.Forget(s.T().Context(), ada))

	s.Empty(s.tiles(ada))
	s.Equal(map[accounts.AccountID]takes_by_country.Bound{ada: {End: true}}, s.bounds(ada))
	s.count(ada, take(40, 0, at, frFromDe))
	s.Equal(map[takes_by_country.Country]tiles{"fr": {For: 3}, "de": {Against: 2}}, s.tiles(ada))
}
