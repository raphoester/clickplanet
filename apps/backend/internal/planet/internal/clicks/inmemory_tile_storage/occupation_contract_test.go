//go:build testing

package inmemory_tile_storage_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_territories_handler/territories_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// This occupant has no biology, timer, account or country. Its opaque
// checkpoint is deliberately not the encoding of any real controller.
func testSurface(t testing.TB, rows *storage.MemoryPersistence, epoch int64) (*storage.Storage, *clicks.Played) {
	t.Helper()
	g := clicks.LinkedGround(clicks.BordersOf(10, []uint32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}), clicks.NewCapitals(map[string]uint32{"fr": 10}), []clicks.Edge{
		{From: 1, To: 2}, {From: 1, To: 3}, {From: 1, To: 4}, {From: 1, To: 5}, {From: 1, To: 6}, {From: 1, To: 7}, {From: 7, To: 8}, {From: 8, To: 9},
	})
	played := clicks.NewPlayed()
	s := storage.New(clicks.OneGround{Ground: g}, played, clicks.NoCapitals(), storage.Config{}, rows, cpatomic.FakeTransactioner{}, &storage.RecordedPlacements{}, cptime.NewFixedClock(time.Unix(epoch, 0)), nil)
	require.NoError(t, s.Load(t.Context(), clicks.WorldStage))
	return s, played
}

func proposal(v clicks.OccupationView, area int) clicks.OccupationBatch {
	return clicks.OccupationBatch{
		Epoch: v.Version.Epoch, Base: v.Batch, Batch: uuid.NewString(), Checkpoint: []byte("opaque"), Persist: true,
		Impacts: len(v.Impacts), ConsumePaid: v.Paid, ConsumePaidStrikes: v.PaidStrikes, Patch: clicks.OccupationChange{Kind: "fixture", Area: area},
	}
}

func cover(t testing.TB, s *storage.Storage, cells ...clicks.OccupiedTile) clicks.MapVersion {
	t.Helper()
	v := s.ReadOccupation(0, "", 0, true)
	p := proposal(v, len(cells))
	p.OrderRevision = v.Revision
	for _, c := range cells {
		if c.Anchor {
			p.Patch.Anchors++
		}
		p.Approaches = append(p.Approaches, clicks.Approach{Tile: c.ID, Expected: v.Terrain[c.ID]})
	}
	p.Patch.Cells = cells
	a, err := s.ApplyOccupation(t.Context(), p)
	require.NoError(t, err)
	require.True(t, a.Accepted)
	return a.Opening
}

func TestOccupationSamplesOnlyPendingClicksAcrossAConcurrentCommit(t *testing.T) {
	s, _ := testSurface(t, storage.NewMemoryPersistence(nil), 100)
	read := func() clicks.OccupationView { return s.ReadOccupation(0, "", 0, false) }
	s.PaidWorldClick(8)
	require.Empty(t, read().PaidTiles)
	opening := cover(t, s, clicks.OccupiedTile{ID: 1, Born: 4, HP: 3, MaxNeighbours: 5})
	for range 32 {
		s.PaidWorldClick(2)
	}
	v := read()
	require.EqualValues(t, 32, v.Paid)
	require.Len(t, v.PaidTiles, 16)
	v.PaidTiles[0] = 9
	require.EqualValues(t, 2, read().PaidTiles[0], "the controller must receive a copy")

	s.PaidWorldClick(3)
	s.PaidWorldClick(7)
	p := proposal(v, 1)
	for range 2 {
		r, err := s.ApplyOccupation(t.Context(), p)
		require.NoError(t, err)
		require.True(t, r.Accepted)
	}
	require.Equal(t, []uint32{3, 7}, read().PaidTiles)
	aim := clicks.OccupationTarget{Opening: opening, Tile: 1, Born: 4}
	require.False(t, s.StrikeOccupation(aim, cpsession.NoAccount, func() bool { return false }))
	require.True(t, s.StrikeOccupation(aim, cpsession.NoAccount, func() bool { return true }))
	require.Equal(t, []uint32{3, 7, 1}, read().PaidTiles)
	require.EqualValues(t, 3, read().Paid)
	require.EqualValues(t, 1, read().PaidStrikes)
	// Committing a mismatched subset would either count the hit twice
	// or leave more pending strikes than paid clicks.
	for _, invalid := range []uint64{0, 2, 4} {
		batch := proposal(read(), 1)
		batch.ConsumePaidStrikes = invalid
		result, err := s.ApplyOccupation(t.Context(), batch)
		require.NoError(t, err)
		require.False(t, result.Accepted)
		require.EqualValues(t, 1, read().PaidStrikes)
	}
}

func TestOccupationLastHitIsOneDebitOneReleaseAndOneCredit(t *testing.T) {
	ctx := t.Context()
	rows := storage.NewMemoryPersistence(map[uint32]string{1: "fr", 2: "fr"})
	s, played := testSurface(t, rows, 100)
	q := territories_query.NewMemoryQuery(s, s, s, played)
	initial := q.Territories()
	var credit clicks.OccupationStrikes
	s.RecordOccupationStrikes = func(_ context.Context, b clicks.OccupationStrikes) error {
		require.Empty(t, credit.Hits)
		credit = b
		return nil
	}
	opening := cover(t, s, clicks.OccupiedTile{ID: 1, Born: 4, HP: 1, MaxNeighbours: 5})
	held := q.Territories().GetTerritories()
	require.Len(t, held, 1)
	require.EqualValues(t, 1, held[0].GetTiles())
	require.EqualValues(t, 1, held[0].GetGrounds()[0].GetTiles())
	_, tally := s.Tally()
	require.EqualValues(t, 1, tally.Provinces[0].Flags[0].Tiles)
	events, _, err := s.Subscribe(ctx)
	require.NoError(t, err)
	aim := clicks.OccupationTarget{Opening: opening, Tile: 1, Born: 4}
	var wg sync.WaitGroup
	var paid, won atomic.Int64
	for range 32 {
		wg.Go(func() {
			if s.StrikeOccupation(aim, cpsession.AccountID(uuid.New()), func() bool { paid.Add(1); return true }) {
				won.Add(1)
			}
		})
	}
	wg.Wait()
	require.EqualValues(t, 1, paid.Load())
	require.EqualValues(t, 1, won.Load())
	require.Equal(t, initial, q.Territories())
	_, tally = s.Tally()
	require.EqualValues(t, 2, tally.Provinces[0].Flags[0].Tiles)
	require.Len(t, events, 1)
	require.Equal(t, []uint32{1}, (<-events).Occupation.Freed)
	require.NoError(t, s.Flush(ctx))
	require.Len(t, credit.Hits, 1)
	for _, hits := range credit.Hits {
		require.EqualValues(t, 1, hits)
	}
	s, _ = testSurface(t, rows, 200)
	require.False(t, s.Covered(1))
	view := s.ReadOccupation(0, "", 0, true)
	require.Equal(t, []byte("opaque"), view.Checkpoint)
	require.Equal(t, []uint32{1}, view.Impacts)
	require.EqualValues(t, 1, view.Paid)
	require.EqualValues(t, 1, view.PaidStrikes)
	require.False(t, s.StrikeOccupation(aim, cpsession.NoAccount, func() bool { t.Fatal("charged a stale target"); return true }))
}

func TestOccupationProtectsAnAnchorAndRejectsAnObsoleteRepair(t *testing.T) {
	s, _ := testSurface(t, storage.NewMemoryPersistence(nil), 100)
	anchor := clicks.OccupiedTile{ID: 1, Anchor: true, HP: 2}
	opening := cover(t, s, anchor, clicks.OccupiedTile{ID: 2, HP: 1, MaxNeighbours: 5})
	strike := func(tile uint32) bool {
		return s.StrikeOccupation(clicks.OccupationTarget{Tile: tile, Opening: opening}, cpsession.NoAccount, func() bool { return true })
	}
	require.False(t, strike(1))
	require.True(t, strike(2))
	require.True(t, strike(1), "the last neighbour was just removed")
	v := s.ReadOccupation(0, "", 0, true)
	repair := proposal(v, 2)
	repair.Patch.Anchors = 1
	repair.Patch.Cells = []clicks.OccupiedTile{anchor, {ID: 3, HP: 1}}
	repair.Approaches = []clicks.Approach{{Tile: 3, Expected: v.Terrain[3]}}
	require.True(t, strike(1))
	res, err := s.ApplyOccupation(t.Context(), repair)
	require.NoError(t, err)
	require.False(t, res.Accepted)
	require.False(t, s.Covered(1))
	require.False(t, s.Covered(3))
	after := s.ReadOccupation(v.Version.Epoch, v.Batch, v.Cursor, true)
	require.NotEqual(t, v.Revision, after.Revision)
	require.Equal(t, []uint32{2, 1, 1}, after.Impacts)
	require.EqualValues(t, 3, after.Paid)
	require.EqualValues(t, 3, after.PaidStrikes)
	require.Empty(t, after.Checkpoint)
}

func TestOccupationKeepsConcurrentHitsWithoutRewindingUnrelatedWork(t *testing.T) {
	rows := storage.NewMemoryPersistence(nil)
	s, _ := testSurface(t, rows, 100)
	opening := cover(t, s, clicks.OccupiedTile{ID: 2, HP: 2}, clicks.OccupiedTile{ID: 9, HP: 3})
	hit := func() {
		require.True(t, s.StrikeOccupation(clicks.OccupationTarget{Tile: 2, Opening: opening}, cpsession.NoAccount, func() bool { return true }))
	}
	hit()
	v := s.ReadOccupation(0, "", 0, true)
	independent := proposal(v, 3)
	independent.Checkpoint = []byte("next")
	independent.Patch.Cells = []clicks.OccupiedTile{{ID: 8, HP: 1, MaxNeighbours: 5}}
	independent.Approaches = []clicks.Approach{{Tile: 8, Expected: v.Terrain[8]}}
	hit()
	conflict := proposal(v, 2)
	conflict.Patch.Cells = []clicks.OccupiedTile{{ID: 2, HP: 3}}
	r, err := s.ApplyOccupation(t.Context(), conflict)
	require.NoError(t, err)
	require.False(t, r.Accepted)
	require.NoError(t, s.Set(t.Context(), 4, "fr"))
	r, err = s.ApplyOccupation(t.Context(), independent)
	require.NoError(t, err)
	require.True(t, r.Accepted)
	require.False(t, s.Covered(2))
	require.True(t, s.Covered(8))
	after := s.ReadOccupation(v.Version.Epoch, v.Batch, v.Cursor, true)
	require.False(t, after.Full)
	require.Equal(t, []uint32{4}, after.Changed)
	require.Equal(t, []byte("next"), after.Checkpoint)
	require.Equal(t, []uint32{2}, after.Impacts)
	require.EqualValues(t, 1, after.Paid)
	require.EqualValues(t, 1, after.PaidStrikes)
	require.NoError(t, s.Flush(t.Context()))
	s, _ = testSurface(t, rows, 200)
	reboot := s.ReadOccupation(0, "", 0, true)
	require.Equal(t, after.Impacts, reboot.Impacts)
	require.Equal(t, after.Paid, reboot.Paid)
	require.Equal(t, after.PaidStrikes, reboot.PaidStrikes)
	require.Equal(t, after.Checkpoint, reboot.Checkpoint)
	lostCursor := s.ReadOccupation(reboot.Version.Epoch, reboot.Batch, v.Cursor+20, true)
	require.True(t, lostCursor.Full)
	require.Equal(t, reboot.Terrain, lostCursor.Terrain)
}

func TestOccupationChecksTheWholeBatchBeforeSpendingDefences(t *testing.T) {
	ctx := t.Context()
	s, _ := testSurface(t, storage.NewMemoryPersistence(map[uint32]string{2: "fr", 3: "fr"}), 100)
	cover(t, s, clicks.OccupiedTile{ID: 1, HP: 2})
	shield := func(id uint32) {
		_, err := s.Shield(ctx, id, "fr", 5, clicks.PlacementID(uuid.New()))
		require.NoError(t, err)
	}
	shield(2)
	shield(2)
	v := s.ReadOccupation(0, "", 0, true)
	p := proposal(v, 2)
	p.Approaches = []clicks.Approach{{Tile: 2, Expected: v.Terrain[2], Intercepted: true}, {Tile: 3, Expected: v.Terrain[3]}}
	p.Patch.Cells = []clicks.OccupiedTile{{ID: 3, HP: 2}}
	shield(3)
	res, err := s.ApplyOccupation(ctx, p)
	require.NoError(t, err)
	require.False(t, res.Accepted)
	require.Equal(t, 2, s.Shields(2))
	require.False(t, s.Covered(3))
	p = proposal(v, 1)
	p.Approaches = []clicks.Approach{{Tile: 2, Expected: v.Terrain[2], Intercepted: true}}
	res, err = s.ApplyOccupation(ctx, p)
	require.NoError(t, err)
	require.True(t, res.Accepted)
	again, err := s.ApplyOccupation(ctx, p)
	require.NoError(t, err)
	require.Equal(t, res, again)
	require.Equal(t, 1, s.Shields(2), "a lost response cannot consume the second shield")
	v = s.ReadOccupation(0, "", 0, true)
	p = proposal(v, 2)
	p.Approaches = []clicks.Approach{{Tile: 10, Expected: v.Terrain[10]}}
	p.Patch.Cells = []clicks.OccupiedTile{{ID: 10, HP: 2}}
	res, err = s.ApplyOccupation(ctx, p)
	require.NoError(t, err)
	require.False(t, res.Accepted, "even a current terrain version cannot cover a capital")
}

func TestEnclosureEligibilityIsIndependentOfDirectAccess(t *testing.T) {
	s, _ := testSurface(t, storage.NewMemoryPersistence(nil), 100)
	opening := cover(t, s, clicks.OccupiedTile{ID: 1, HP: 1, Enclosable: true}, clicks.OccupiedTile{ID: 2, HP: 1, MaxNeighbours: 5})
	land, targets := s.Visible().PocketTargets([]uint32{1, 2, 3})
	require.Equal(t, []uint32{3}, land)
	require.Equal(t, []clicks.OccupationTarget{{Opening: opening, Tile: 1}}, targets)
	require.False(t, s.StrikeOccupation(targets[0], cpsession.NoAccount, func() bool { t.Fatal("charged a protected target"); return true }))
	require.True(t, s.StrikeOccupation(clicks.OccupationTarget{Opening: opening, Tile: 2}, cpsession.NoAccount, func() bool { return true }))
}
