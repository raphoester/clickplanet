//go:build testing

package inmemory_tile_storage_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/occupation_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/throttle_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/get_budget_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	world "github.com/raphoester/clickplanet.lol-backend/internal/void/testkit"
)

const supporterID = "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f"

func supportSurface(t *testing.T, rows *storage.MemoryPersistence) (*storage.Storage, clicks.MapVersion) {
	t.Helper()
	return supportFlag(t, rows, "fixture")
}

func supportFlag(t *testing.T, rows *storage.MemoryPersistence, flag string) (*storage.Storage, clicks.MapVersion) {
	t.Helper()
	s, _ := testSurface(t, rows, 100)
	v := s.ReadOccupation(0, "", 0, true)
	p := proposal(v, 1)
	p.Patch.Kind = flag
	p.OrderRevision = v.Revision
	p.Patch.Anchors = 1
	p.Patch.AdvanceCost, p.Patch.AdvancesLeft, p.Patch.AdvanceGeneration = 4, 3, 10
	p.Patch.Cells = []clicks.OccupiedTile{{ID: 1, Anchor: true, HP: 4}}
	p.Approaches = []clicks.Approach{{Tile: 1, Expected: v.Terrain[1]}}
	res, err := s.ApplyOccupation(t.Context(), p)
	require.NoError(t, err)
	require.True(t, res.Accepted)
	return s, res.Opening
}

func TestOccupationWithdrawalOnAccountDeletionAlsoRevokesTheRoom(t *testing.T) {
	s, opening := supportFlag(t, storage.NewMemoryPersistence(nil), "void")
	require.NoError(t, s.SetSupport(holder.String(), "fr", opening, true, time.Time{}))
	require.Equal(t, "void", s.TemporaryFlags()[holder.String()])
	var changes [][3]string
	s.SupportChanged = func(account, flag, previous string) {
		changes = append(changes, [3]string{account, flag, previous})
	}
	for range 2 {
		_, err := s.ForgetHolder(t.Context(), holder)
		require.NoError(t, err)
	}
	require.Equal(t, [][3]string{{holder.String(), "", "void"}}, changes)
	require.Empty(t, s.TemporaryFlags())
}

func TestOccupationWithoutStakesAndTileLocksAreMutuallyExclusive(t *testing.T) {
	rows := heldBy(holder, "fr", 7, 8)
	rows.Hold(8, other)
	s, opening := supportFlag(t, rows, "void")
	lock := func() error { return s.Lock(held, holder, testBoard, []uint32{7}) }
	join := func() error { return s.SetSupport(holder.String(), "fr", opening, true, time.Time{}) }
	require.NoError(t, lock())
	require.ErrorIs(t, join(), clicks.ErrOccupationTarget)
	require.False(t, s.SupportOf(holder.String()).Supporting)
	_, err := s.Unlock(held)
	require.NoError(t, err)
	require.NoError(t, s.Lock(otherHeld, other, testBoard, []uint32{8}))
	require.NoError(t, join())
	require.ErrorIs(t, lock(), clicks.ErrNotHeld)
	book, payer := allegiances.Book{}.WithOccupation(s, nil), clicks.Payer{Account: holder.String()}
	ok, err := book.BonusesAllowed(t.Context(), payer)
	require.NoError(t, err)
	require.False(t, ok)
	require.NoError(t, s.SetSupport(holder.String(), "fr", opening, false, time.Time{}))
	ok, err = book.BonusesAllowed(t.Context(), payer)
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, lock())
}

func TestOccupationAdvanceChecksTheEdgeAndSharesTheRealBank(t *testing.T) {
	rows := storage.NewMemoryPersistence(map[uint32]string{7: "fr", 8: "fr"})
	rows.Shield(7, 1)
	s, opening := supportSurface(t, rows)
	ctx := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "127.0.0.1"), supporterID)
	clock := cptime.NewFixedClock(time.Unix(100, 0))
	bank := cpratelimit.New("test", cpratelimit.Config{Burst: 12, PerSecond: .4}, clock)
	buckets := clicks.NewBuckets(func() clicks.Throttle {
		return clicks.Throttle{ScopeMultiplier: 10, GuestScopeMultiplier: 1, LinkedMultiplier: 1}
	}, clock)
	read := get_budget_usecase.New(bank, nil, buckets, func() clicks.Freeze { return false })
	read.Support = s
	// No underlying flag writer, toll or rally is needed for an advance.
	advance := occupation_click.New(nil, s, catalog.NewOpenCatalog())
	s.RecordOccupationDays = func(context.Context, []clicks.DayPlayed) error { return nil }
	play := occupation_click.Guard{Board: s, Next: throttle_click.New(advance, bank, nil, nil, buckets)}
	click := click_usecase.In{TileID: 7, CountryID: "fr", Advance: &opening}
	refuse := func(in click_usecase.In) {
		t.Helper()
		out, err := play.Execute(ctx, in)
		require.ErrorIs(t, err, clicks.ErrOccupationTarget)
		require.Zero(t, out.Budget.Spent)
	}
	refuse(click)
	stop := s.BeginPlay(supporterID)
	require.ErrorIs(t, s.SetSupport(supporterID, "fr", opening, true, clock.Now().Add(time.Hour)), clicks.ErrOccupationTarget)
	stop()
	require.NoError(t, s.SetSupport(supporterID, "fr", opening, true, clock.Now().Add(time.Hour)))
	for _, id := range []uint32{0, 1, 8, 9, 10, 11} {
		refuse(click_usecase.In{TileID: id, Advance: &opening})
	}
	refuse(click_usecase.In{TileID: 7})
	refuse(click_usecase.In{TileID: 7, Advance: &opening, Spread: true})
	refuse(click_usecase.In{TileID: 7, Advance: &opening, Enclose: true})
	refuse(click_usecase.In{TileID: 7, Advance: &opening, Occupation: &clicks.OccupationTarget{Tile: 7}})
	refuse(click_usecase.In{TileID: 7, Advance: &clicks.MapVersion{Epoch: opening.Epoch}})
	budget, ok := read.Execute(ctx, "fr")
	require.True(t, ok)
	require.Equal(t, 3, budget.Capacity)
	require.InDelta(t, 3, budget.Tokens, 1e-8)
	require.InDelta(t, .1, budget.PerSecond, 1e-8)
	click.TileID = 8
	detached, err := play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrOccupationTarget)
	require.NotNil(t, detached.Advance)
	require.Equal(t, clicks.AdvanceDetached, detached.Advance.Result)
	require.Equal(t, opening, detached.Advance.Patch.Opening)
	require.ElementsMatch(t, []uint32{7, 8, 9}, detached.Advance.Patch.Freed)
	require.Empty(t, detached.Advance.Patch.Cells)
	require.Zero(t, detached.Budget.Spent)
	click.TileID = 10
	protected, err := play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrOccupationTarget)
	require.Equal(t, clicks.AdvanceBlocked, protected.Advance.Result)
	require.Nil(t, protected.Advance.Patch)
	require.Zero(t, protected.Budget.Spent)
	for i, id := range []uint32{7, 7, 8} {
		click.TileID = id
		out, err := play.Execute(ctx, click)
		require.NoError(t, err)
		require.InDelta(t, 1, out.Budget.Spent, 1e-8)
		require.InDelta(t, 2-i, out.Budget.Tokens, 1e-8)
		require.Equal(t, i > 0, s.Covered(id))
		require.NotNil(t, out.Advance)
		if i == 0 {
			require.Equal(t, clicks.AdvanceShield, out.Advance.Result)
			require.Nil(t, out.Advance.Patch)
			continue
		}
		require.Equal(t, clicks.AdvancePlaced, out.Advance.Result)
		require.Equal(t, s.ReadOccupation(0, "", 0, false).Version, out.Advance.Version)
		require.Equal(t, opening, out.Advance.Patch.Opening)
		require.Equal(t, id, out.Advance.Patch.Cells[0].ID)
		require.Equal(t, 3-i, out.Advance.Patch.AdvancesLeft)
	}
	duplicate, err := play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrOccupationTarget)
	require.Zero(t, duplicate.Budget.Spent)
	require.Equal(t, clicks.AdvanceCovered, duplicate.Advance.Result)
	require.Len(t, duplicate.Advance.Patch.Cells, 2)
	require.Equal(t, []uint32{9}, duplicate.Advance.Patch.Freed)
	click.TileID = 9
	empty, err := play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrThrottled)
	require.Equal(t, 3, empty.Budget.Capacity)
	require.False(t, s.Covered(9))
	view := s.ReadOccupation(0, "", 0, false)
	require.Zero(t, view.Paid, "support never feeds world activity")
	require.Len(t, view.Impacts, 2)
	failed := errors.New("no outbox")
	s.RecordOccupationDays = func(context.Context, []clicks.DayPlayed) error { return failed }
	require.ErrorIs(t, s.Flush(ctx), failed)
	var played []clicks.DayPlayed
	s.RecordOccupationDays = func(_ context.Context, days []clicks.DayPlayed) error {
		played = append(played, days...)
		return nil
	}
	require.NoError(t, s.Flush(ctx))
	require.Len(t, played, 1, "three paid advances are one day played, told again after the failed flush")
	require.Equal(t, supporterID, played[0].Account.String())
	restart, _ := testSurface(t, rows, 102)
	side := restart.SupportOf(supporterID)
	require.True(t, side.Supporting)
	require.NotEqual(t, opening, side.Opening)
	require.ErrorIs(t, restart.SetSupport(supporterID, "fr", side.Opening, false, time.Time{}), clicks.ErrOccupationTarget)
	require.True(t, restart.StrikeOccupation(clicks.OccupationTarget{Opening: side.Opening, Tile: 8, Born: 10}, cpsession.NoAccount, func() bool { return true }))
	require.False(t, restart.Covered(8))
	cleared, accepted := restart.AdvanceOccupation(8, side.Opening, clicks.Payer{Account: supporterID}, 4, func() bool { t.Fatal("same beat reoccupation charged"); return true }, nil)
	require.False(t, accepted)
	require.Equal(t, clicks.AdvanceCleared, cleared.Result)
	require.Contains(t, cleared.Patch.Freed, uint32(8))
	owner, _ := restart.Visible().Owner(8)
	require.Equal(t, "fr", owner)
	require.NoError(t, restart.Flush(ctx))
	again, _ := testSurface(t, rows, 103)
	current := again.SupportOf(supporterID)
	_, accepted = again.AdvanceOccupation(8, current.Opening, clicks.Payer{Account: supporterID}, 4,
		func() bool { t.Fatal("a restart erased the liberation cooldown"); return true }, nil)
	require.False(t, accepted)
}

func TestOccupationSupportWaitsAcrossReloadsWithoutChangingCountry(t *testing.T) {
	ctx := t.Context()
	rows := storage.NewMemoryPersistence(nil)
	s, opening := supportSurface(t, rows)
	payer := clicks.Payer{Account: supporterID}
	store := allegiances.NewMemoryStore()
	at := func(seconds int64) allegiances.Book {
		clock := cptime.NewFixedClock(time.Unix(seconds, 0))
		return allegiances.NewBook(store, catalog.NewOpenCatalog(), func() allegiances.Lock { return false }, s, clock, allegiances.Tellers{}).WithOccupation(s, nil)
	}
	require.NoError(t, at(100).Pledge(ctx, payer, "fr"))
	require.NoError(t, at(100).PledgeSupport(ctx, payer, opening, true))
	require.NoError(t, s.Flush(ctx))
	s, _ = testSurface(t, rows, 3699)
	side := s.SupportOf(supporterID)
	require.Equal(t, time.Unix(3700, 0).Unix(), side.ChangeableAt.Unix())
	require.Equal(t, map[string]string{supporterID: "fixture"}, s.TemporaryFlags())
	require.ErrorIs(t, at(3699).PledgeSupport(ctx, payer, side.Opening, false), clicks.ErrOccupationTarget)
	s, _ = testSurface(t, rows, 3700)
	var left [][3]string
	s.SupportChanged = func(account, flag, previous string) {
		left = append(left, [3]string{account, flag, previous})
	}
	require.NoError(t, at(3700).PledgeSupport(ctx, payer, s.SupportOf(supporterID).Opening, false))
	require.Empty(t, s.TemporaryFlags())
	require.Equal(t, [][3]string{{supporterID, "fr", "fixture"}}, left)
	require.NoError(t, s.Flush(ctx))
	s, _ = testSurface(t, rows, 7299)
	side = s.SupportOf(supporterID)
	require.False(t, side.Supporting)
	require.ErrorIs(t, at(7299).PledgeSupport(ctx, payer, side.Opening, true), clicks.ErrOccupationTarget)
	s, _ = testSurface(t, rows, 7300)
	require.NoError(t, at(7300).PledgeSupport(ctx, payer, s.SupportOf(supporterID).Opening, true))
	require.Equal(t, "fr", store.Kept(allegiances.Account(supporterID)).Flag)
}

func TestOccupationConcurrentAdvanceAndPledgeExpiry(t *testing.T) {
	ctx := t.Context()
	rows := storage.NewMemoryPersistence(nil)
	s, opening := supportSurface(t, rows)
	var switches [][3]string
	s.SupportChanged = func(account, flag, previous string) {
		switches = append(switches, [3]string{account, flag, previous})
	}
	clock := cptime.NewFixedClock(time.Unix(100, 0))
	store := allegiances.NewMemoryStore()
	book := allegiances.NewBook(store, catalog.NewOpenCatalog(), func() allegiances.Lock { return false }, s, clock, allegiances.Tellers{}).WithOccupation(s, nil)
	payer := clicks.Payer{Account: supporterID}
	require.ErrorIs(t, book.PledgeSupport(ctx, payer, opening, true), allegiances.ErrNoFlag)
	require.NoError(t, book.Pledge(ctx, payer, "fr"))
	require.NoError(t, book.PledgeSupport(ctx, payer, opening, true))
	require.NoError(t, book.PledgeSupport(ctx, payer, opening, true))
	effective, err := book.Played(ctx, payer, "fr")
	require.NoError(t, err)
	require.Equal(t, "fixture", effective)
	require.Equal(t, [][3]string{{supporterID, "fixture", "fr"}}, switches)
	require.ErrorIs(t, book.Pledge(ctx, payer, "de"), clicks.ErrOccupationTarget)
	require.ErrorIs(t, book.PledgeSupport(ctx, payer, opening, false), clicks.ErrOccupationTarget)
	var paid atomic.Int32
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			s.AdvanceOccupation(2, opening, payer, 4, func() bool { paid.Add(1); return true }, nil)
		})
	}
	wg.Wait()
	require.EqualValues(t, 1, paid.Load())
	v := s.ReadOccupation(0, "", 0, false)
	p := proposal(v, 0)
	p.OrderRevision = v.Revision
	res, err := s.ApplyOccupation(ctx, p)
	require.NoError(t, err)
	require.True(t, res.Accepted)
	require.Zero(t, s.SupportOf(supporterID))
	require.Equal(t, [][3]string{{supporterID, "fixture", "fr"}, {supporterID, "", "fixture"}}, switches)
	effective, err = book.Played(ctx, payer, "fixture")
	require.NoError(t, err)
	require.Equal(t, "fr", effective)
	require.Equal(t, "fr", store.Kept(allegiances.Account(supporterID)).Flag)
	require.ErrorIs(t, book.PledgeSupport(ctx, payer, opening, true), clicks.ErrOccupationTarget)
}

func TestOccupationAdvanceHonoursTrapsWindowPauseAndSameAccountWait(t *testing.T) {
	ctx := t.Context()
	s, opening := supportSurface(t, storage.NewMemoryPersistence(map[uint32]string{2: "fr"}))
	_, err := clicks.NewTrapline(s).Lay(ctx, clicks.NewTrap(setter, "fr", 2))
	require.NoError(t, err)
	payer := clicks.Payer{Account: supporterID}
	until := time.Unix(3700, 0)
	require.NoError(t, s.SetSupport(supporterID, "fr", opening, true, until))
	snare := clicks.NewSnareLog()
	var paid int
	var last clicks.AdvanceResult
	advance := func(id uint32) bool {
		a, ok := s.AdvanceOccupation(id, opening, payer, 4, func() bool { paid++; return true }, snare)
		last = a.Result
		return ok
	}
	stale := proposal(s.ReadOccupation(0, "", 0, false), 1)
	stale.Patch.Anchors = 1
	require.True(t, advance(2))
	require.Equal(t, clicks.AdvanceDefence, last)
	require.False(t, s.Covered(2))
	require.Empty(t, s.ReadOccupation(0, "", 0, false).Impacts)
	require.Equal(t, []clicks.Spring{{Payer: payer, Trap: trapOn(2, "fr")}}, snare.Springs())
	require.True(t, advance(2))
	res, err := s.ApplyOccupation(ctx, stale)
	require.NoError(t, err)
	require.False(t, res.Accepted, "late purchases invalidate stale proposals")
	require.True(t, advance(3))
	require.True(t, advance(4))
	require.False(t, advance(5), "the common window was exhausted")
	require.Equal(t, clicks.AdvanceLimit, last)
	require.Equal(t, 4, paid)
	read := s.ReadOccupation(0, "", 0, false)
	paused := proposal(read, 4)
	paused.OrderRevision = read.Revision
	paused.Patch.Anchors = 1
	paused.Patch.Paused = true
	paused.Patch.AdvanceCost = 4
	paused.Patch.AdvanceGeneration = 10
	result, err := s.ApplyOccupation(ctx, paused)
	require.NoError(t, err)
	require.True(t, result.Accepted)
	require.False(t, advance(5))
	require.Equal(t, clicks.AdvanceWait, last)
	require.NoError(t, s.SetSupport(supporterID, "fr", opening, false, until))
	require.False(t, s.SupportOf(supporterID).Supporting)
	require.ErrorIs(t, s.SetSupport(supporterID, "fr", opening, true, until), clicks.ErrOccupationTarget)
	require.Equal(t, 4, paid)
}

func TestOccupationGrowthRestoresIntoLiveOrganismAndReplaysOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	ctx := t.Context()
	g, err := embedded.Shipped("earth-2")
	require.NoError(t, err)
	seed, data := world.Erupted(t, g, outbreak, nil, world.DefaultSettings())
	rows := storage.NewMemoryPersistence(nil)
	require.NoError(t, rows.SaveOccupation(ctx, clicks.WorldStage, data))
	s := together(t, loadFront(t, g, rows, 100), g)
	for range world.CounterBeats {
		s.PulseVoid()
	}
	snapshot, err := s.StateBatchDense(1, g.Tiles())
	require.NoError(t, err)
	d := snapshot.Occupation
	require.Positive(t, d.AdvancesLeft)
	require.NoError(t, s.SetSupport(supporterID, "fr", d.Opening, true, time.Unix(3700, 0)))
	payer := clicks.Payer{Account: supporterID}
	var places []uint32
	for _, cell := range seed.Snapshot().Cells {
		for _, n := range g.Geography().Neighbours(cell.ID) {
			if _, ok := s.AdvanceOccupation(n, d.Opening, payer, d.AdvanceCost, func() bool { return true }, nil); ok {
				places = append(places, n)
			}
			if len(places) == 2 {
				break
			}
		}
		if len(places) == 2 {
			break
		}
	}
	require.Len(t, places, 2)
	require.True(t, s.StrikeOccupation(clicks.OccupationTarget{Opening: d.Opening, Tile: places[1], Born: d.AdvanceGeneration}, cpsession.NoAccount, func() bool { return true }))
	require.NoError(t, s.Flush(ctx))
	s = together(t, loadFront(t, g, rows, 200), g)
	for range 2 {
		status, readErr := s.WorldVoid(ctx, nil)
		require.NoError(t, readErr)
		require.Equal(t, d.Area+1, status.Area)
		require.EqualValues(t, 1, status.Strikes)
	}
	s.PulseVoid()
	status, err := s.WorldVoid(ctx, nil)
	require.NoError(t, err)
	require.Less(t, status.Regulatory.Effective, 100)
	require.Equal(t, 100, status.Regulatory.Strength)
	require.True(t, s.Covered(places[0]))
	require.False(t, s.Covered(places[1]))
	require.Empty(t, s.ReadOccupation(0, "", 0, false).Impacts)
	require.NoError(t, s.Flush(ctx))
	s = together(t, loadFront(t, g, rows, 300), g)
	restored, err := s.WorldVoid(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, status.Regulatory.Effective, restored.Regulatory.Effective)
	require.Equal(t, status.Area, restored.Area)
}
