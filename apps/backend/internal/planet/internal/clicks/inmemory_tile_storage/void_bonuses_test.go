//go:build testing

package inmemory_tile_storage_test

import (
	"context"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/enclose_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/occupation_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	world "github.com/raphoester/clickplanet.lol-backend/internal/void/testkit"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const outbreak = uint32(79722)

type battlefield struct {
	*storage.Storage
	*world.Pilot
	ground                 *clicks.Ground
	rows                   *storage.MemoryPersistence
	now                    time.Time
	flagHolder             cpsession.AccountID
	edge, neighbour, clear uint32
	opening                clicks.MapVersion
}

func (b *battlefield) boot(t *testing.T) {
	t.Helper()
	b.now = b.now.Add(time.Minute)
	b.Storage = storage.New(clicks.OneGround{Ground: b.ground}, clicks.NewPlayed(), clicks.NoCapitals(), storage.Config{}, b.rows,
		cpatomic.FakeTransactioner{}, &storage.RecordedPlacements{}, cptime.NewFixedClock(b.now), nil)
	require.NoError(t, b.Load(t.Context(), clicks.WorldStage))
	b.Pilot = together(t, b.Storage, b.ground).Pilot
	_, err := b.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	b.opening = b.view(t).Opening
}

func (b *battlefield) view(t *testing.T) *clicks.OccupationChange {
	t.Helper()
	batch, err := b.StateBatchDense(1, b.ground.Tiles())
	require.NoError(t, err)
	return batch.Occupation
}

func (b *battlefield) cell(t *testing.T, id uint32) clicks.OccupiedTile {
	t.Helper()
	batch, err := b.StateBatchDense(id, id)
	require.NoError(t, err)
	if batch.Occupation == nil || len(batch.Occupation.Cells) == 0 {
		return clicks.OccupiedTile{}
	}
	return batch.Occupation.Cells[0]
}

func (b *battlefield) target(t *testing.T, id uint32) clicks.OccupationTarget {
	t.Helper()
	return clicks.OccupationTarget{Opening: b.opening, Tile: id, Born: b.cell(t, id).Born}
}

func (b *battlefield) order(t *testing.T, action string, controls *world.Settings) {
	t.Helper()
	state, err := b.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	_, err = b.ControlWorldVoid(t.Context(), world.Order{Board: state.Board, Revision: state.Revision, Action: action, Controls: controls})
	require.NoError(t, err)
}

func TestVoidBonuses(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	boards := embedded_board.New(mapdata.FS(), mapdata.Carries(), func(string) bool { return true }, slog.New(slog.DiscardHandler))
	require.NoError(t, boards.Load())
	g, err := boards.Ground("earth-2")
	require.NoError(t, err)
	front, data := world.Seed(t, g, outbreak)
	board := battlefield{ground: g, now: time.Unix(1_800_000_000, 0), flagHolder: cpsession.AccountID(uuid.New())}
	var owned []storage.Tile
	for _, c := range front.Snapshot().Cells {
		owned = append(owned, storage.Tile{ID: c.ID, Owner: "fr", Holder: board.flagHolder})
		if !c.Open || board.edge != 0 {
			continue
		}
		var edge, clear uint32
		for _, id := range g.Geography().Neighbours(c.ID) {
			if _, ok := front.Target(id); ok {
				edge = id
			}
			if !front.Covered(id) {
				clear = id
			}
		}
		if edge != 0 && clear != 0 {
			board.edge, board.neighbour, board.clear = c.ID, edge, clear
		}
	}
	require.NotZero(t, board.edge)
	run := func(name string, play func(*testing.T, *battlefield)) {
		t.Run(name, func(t *testing.T) {
			b := board
			b.rows = storage.NewMemoryPersistence(nil)
			require.NoError(t, b.rows.Save(t.Context(), clicks.WorldStage, owned, nil, nil))
			require.NoError(t, b.rows.SaveOccupation(t.Context(), clicks.WorldStage, data))
			b.boot(t)
			play(t, &b)
		})
	}
	run("mixed disc and wave", testBlast)
	run("enclosure strikes a pocket of tissue without taking the flag", testPocket)
	run("a final liberation closes a flag ring around 19 Void tiles", testFullRing)
	run("a dose survives a restart and dies with the tissue", testVirus)
	run("land virus can strike the Void", testLandVirus)
	run("a blocked advance spends shields then triggers the ambush", testDefences)
	run("a severed mature heart spends its energy and dies", testIsolated)
	run("bonuses drain the same energy as clicks across a restart", testHeartBonuses)
}

func (b *battlefield) spread(tiles []uint32) []uint32 {
	// The test blasts need arbitrary shapes, including a full perimeter.
	return b.SpreadLand(tiles, b.AimSpread(outbreak, 18))
}

func testBlast(t *testing.T, b *battlefield) {
	ctx := t.Context()
	disc := []uint32{b.clear, b.edge, outbreak, b.neighbour}
	heart := b.cell(t, outbreak)
	require.Positive(t, world.Capacity(t, heart.Appearance))
	require.False(t, heart.Open)
	b.order(t, "pause", nil)
	require.Equal(t, []uint32{b.clear}, b.spread(disc))
	require.Equal(t, 3, b.cell(t, b.edge).HP)
	b.order(t, "resume", nil)
	require.Equal(t, []uint32{b.clear}, b.spread(disc))
	require.Len(t, disc, 4)
	require.Equal(t, 2, b.cell(t, b.edge).HP)
	require.Equal(t, 2, b.cell(t, b.neighbour).HP)
	require.Equal(t, heart.HP, b.cell(t, outbreak).HP)
	blast, err := b.Clear(ctx, clicks.Blast{Cleared: disc})
	require.NoError(t, err)
	require.Empty(t, blast.Cleared)
	require.Empty(t, blast.Struck)
	require.Equal(t, 1, b.cell(t, b.edge).HP)
	require.Equal(t, heart.HP, b.cell(t, outbreak).HP)
	pending := b.AimSpread(b.clear, 1)
	require.Contains(t, pending, b.edge)
	require.Equal(t, []uint32{b.clear}, b.spread(disc[:3]))
	require.Empty(t, b.SpreadLand([]uint32{b.edge}, pending), "a simultaneous liberation never exposes a flag to a pending spread")
	require.Equal(t, b.flagHolder, b.HoldsOf([]uint32{b.edge})[0].Holder)
	wave, err := b.Clear(ctx, clicks.Blast{Wave: &clicks.Wave{Rings: 2, Depth: 1, Reach: 1, Cap: 1, Coast: []clicks.Landfall{{Tile: b.neighbour}}}})
	require.NoError(t, err)
	require.Empty(t, wave.Cleared)
	require.Empty(t, wave.Struck)
	require.False(t, b.Covered(b.neighbour))
	require.Equal(t, 2, b.Held("fr"))
	require.NoError(t, b.Flush(ctx))
	data, err := b.rows.LoadOccupation(ctx, clicks.World)
	require.NoError(t, err)
	payload, journal, _ := storage.SavedOccupation(t, data)
	saved := world.Restored(t, b.ground, payload, journal)
	_, _, paid := storage.SavedOccupation(t, data)
	require.Zero(t, paid)
	require.Zero(t, saved.Pending, "no secondary impact feeds activity")
	require.EqualValues(t, 2, saved.Liberated)
}

func testPocket(t *testing.T, b *battlefield) {
	ctx := t.Context()
	geo := b.ground.Geography()
	id := clicks.Disc(geo, outbreak, 3)[18]
	b.peel(t, []uint32{id})
	terrain := charges.NewTerrain(geo, b.Visible())
	closing := geo.Neighbours(id)[0]
	require.False(t, terrain.Holds(id, "fr"))
	b.order(t, "pause", nil)
	require.True(t, terrain.PocketClosedBy(closing, "fr", 1).Empty())
	b.order(t, "resume", nil)
	pocket := terrain.PocketClosedBy(closing, "fr", 1)
	ring := pocket.Enclosure("fr", closing)
	require.Empty(t, pocket.Inside())
	require.ElementsMatch(t, geo.Neighbours(id), ring.Wall)
	require.Equal(t, []clicks.OccupationTarget{b.target(t, id)}, ring.Covered)
	events, _, err := b.Subscribe(ctx)
	require.NoError(t, err)
	claims := clicks.NewClaiming(b, func() int { return 2 }, nil)
	impacts, err := claims.Enclose(ctx, ring, pocket.Inside())
	require.NoError(t, err)
	require.Empty(t, impacts)
	require.Equal(t, 2, b.cell(t, id).HP)
	require.NotNil(t, (<-events).Occupation)
	ack := (<-events).Enclosure
	require.NotNil(t, ack)
	require.Empty(t, ack.Covered)
	require.Empty(t, ack.Filled)
	require.Empty(t, ack.Struck)

	// A gap appearing after the search cancels damage, even for an
	// otherwise valid target. A delayed hit cannot take a freed flag.
	require.NoError(t, clicks.Seed(ctx, b, closing, "de"))
	_, err = claims.Enclose(ctx, ring, pocket.Inside())
	require.NoError(t, err)
	require.Equal(t, 2, b.cell(t, id).HP)
	// The missing wall tile is now ordinary enemy land inside a larger
	// ring. Both cells count towards the limit. The final hit restores
	// the original holder while only the enemy land changes hands.
	b.spread([]uint32{id})
	require.Equal(t, 1, b.cell(t, id).HP)
	other := geo.Neighbours(id)[1]
	require.True(t, terrain.PocketClosedBy(other, "fr", 1).Empty())
	mixed := terrain.PocketClosedBy(other, "fr", 2)
	require.Equal(t, []uint32{closing}, mixed.Inside())
	shape := mixed.Enclosure("fr", other)
	require.Equal(t, ring.Covered, shape.Covered)
	impacts, err = claims.Enclose(ctx, shape, mixed.Inside())
	require.NoError(t, err)
	require.Len(t, impacts, 1)
	require.True(t, terrain.Holds(closing, "fr"))
	require.True(t, terrain.Holds(id, "fr"))
	_, err = claims.Enclose(ctx, ring, pocket.Inside())
	require.NoError(t, err)
	require.True(t, terrain.Holds(id, "fr"))
	require.Equal(t, b.flagHolder, b.HoldsOf([]uint32{id})[0].Holder)
}

func (b *battlefield) contagion() clicks.Contagion {
	return clicks.NewContagion(b, b.ground.Geography(), func(int) int { return 0 }, func() int { return 2 }, nil)
}

func testVirus(t *testing.T, b *battlefield) {
	ctx := t.Context()
	makeVirus := func() clicks.Virus {
		return clicks.NewVirus(clicks.VirusID(uuid.NewString()), b.flagHolder, "test", true, "fr", b.edge)
	}
	aimed := b.target(t, b.edge)
	stale := aimed
	stale.Born++
	for _, bad := range []*clicks.OccupationTarget{nil, &stale} {
		_, _, err := b.contagion().Start(ctx, makeVirus().AtOccupation(bad), 5, b.now)
		require.ErrorIs(t, err, clicks.ErrNotInfectable)
	}
	v, impacts, err := b.contagion().Start(ctx, makeVirus().AtOccupation(&aimed), 5, b.now)
	require.NoError(t, err)
	require.Empty(t, impacts)
	require.Equal(t, 2, b.cell(t, b.edge).HP)
	id := v.TakeSnapshot().ID
	require.Equal(t, []uint32{b.edge}, v.TakeSnapshot().Infected)
	_, _, err = b.contagion().Start(ctx, makeVirus().AtOccupation(&aimed), 5, b.now)
	require.ErrorIs(t, err, clicks.ErrNotInfectable)
	b.order(t, "pause", nil)
	b.boot(t)
	v, _, err = b.contagion().Spread(ctx, id, 5, b.now)
	require.NoError(t, err)
	require.False(t, v.TakeSnapshot().Ended)
	require.Equal(t, 1, v.TakeSnapshot().Infections)
	b.order(t, "resume", nil)
	v, impacts, err = b.contagion().Spread(ctx, id, 5, b.now)
	require.NoError(t, err)
	require.Empty(t, impacts)
	require.Equal(t, 2, v.TakeSnapshot().Infections)
	require.Equal(t, 2, b.cell(t, v.TakeSnapshot().Infected[1]).HP)
	require.Zero(t, b.Held("fr"))
	batch, err := b.StateBatchDense(b.edge, b.edge)
	require.NoError(t, err)
	require.Empty(t, batch.Infected, "a Void infection cannot mark the hidden flag")
	b.order(t, "stop", nil)
	v, impacts, err = b.contagion().Spread(ctx, id, 5, b.now)
	require.NoError(t, err)
	require.True(t, v.TakeSnapshot().Ended)
	require.Empty(t, impacts)
	require.Equal(t, b.flagHolder, b.HoldsOf([]uint32{b.edge})[0].Holder)
	require.Equal(t, world.OpeningSize, b.Held("fr"))
}

func testLandVirus(t *testing.T, b *battlefield) {
	ctx := t.Context()
	// Leave only the occupied edge as a candidate. Its flag matches the
	// infection, but its tissue is a target until liberated.
	for _, id := range b.ground.Geography().Neighbours(b.clear) {
		if id != b.edge && !b.Covered(id) {
			require.NoError(t, clicks.Seed(ctx, b, id, "fr"))
		}
	}
	v := clicks.NewVirus(clicks.VirusID(uuid.NewString()), b.flagHolder, "test", true, "fr", b.clear)
	v, _, err := b.contagion().Start(ctx, v, 4, b.now)
	require.NoError(t, err)
	v, impacts, err := b.contagion().Spread(ctx, v.TakeSnapshot().ID, 4, b.now)
	require.NoError(t, err)
	require.Len(t, impacts, 1)
	require.Equal(t, clicks.Unchanged, impacts[0].Outcome)
	require.Equal(t, 2, b.cell(t, impacts[0].Tile).HP)
	require.Equal(t, []uint32{b.clear}, v.TakeSnapshot().Infected)
}

func testDefences(t *testing.T, b *battlefield) {
	ctx := t.Context()
	minefield := clicks.NewMinefield(b, b.ground.Geography(), func() int { return 2 }, nil)
	traps := clicks.NewTrapline(b)
	boundary := cpcolls.NewSet[uint32]()
	for _, c := range b.view(t).Cells {
		if !c.Open {
			continue
		}
		for _, id := range b.ground.Geography().Neighbours(c.ID) {
			if b.Covered(id) || boundary.Contains(id) {
				continue
			}
			boundary.Add(id)
			require.NoError(t, clicks.Seed(ctx, b, id, "fr"))
			_, err := b.Shield(ctx, id, "fr", 2, clicks.PlacementID(uuid.New()))
			require.NoError(t, err)
			_, err = minefield.Lay(ctx, clicks.NewMine(b.flagHolder, "test", true, "fr", id))
			require.NoError(t, err)
			_, err = traps.Lay(ctx, clicks.NewTrap(b.flagHolder, "fr", id))
			require.NoError(t, err)
		}
	}
	var tripped []uint32
	b.TrapCost = func() int { return 10 }
	b.OccupationTrap = func(trap clicks.TrapSnapshot, _ int) {
		tripped = append(tripped, trap.Tile)
	}
	for range 4 {
		b.PaidWorldClick(0)
		b.PulseVoid()
	}
	require.Empty(t, tripped)
	boundary.ForEach(func(id uint32) {
		require.Equal(t, 1, b.Shields(id))
	})
	b.order(t, "tune", &world.Settings{Strength: 150})
	events, _, err := b.Subscribe(ctx)
	require.NoError(t, err)
	for range 32 {
		for range 20 {
			b.PaidWorldClick(0)
		}
		b.PulseVoid()
		if len(tripped) > 0 {
			break
		}
	}
	require.NotEmpty(t, tripped)
	var disarmed []uint32
	for len(events) > 0 {
		if event := <-events; event.Occupation != nil {
			disarmed = append(disarmed, event.Occupation.Disarmed...)
		}
	}
	require.ElementsMatch(t, tripped, disarmed)
	for _, id := range tripped {
		require.Zero(t, b.Shields(id))
		require.False(t, b.Covered(id))
	}
	select {
	case <-b.Fuse():
	default:
		t.Fatal("no fuse")
	}
	before, err := b.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	explosions, err := minefield.Detonate(ctx, 1)
	require.NoError(t, err)
	require.NotEmpty(t, explosions)
	after, err := b.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	require.Greater(t, after.Strikes, before.Strikes)
	require.Zero(t, b.ReadOccupation(0, "", 0, false).PaidStrikes, "a trap explosion is not a paid strike")
	for _, e := range explosions {
		for _, i := range e.Impacts {
			require.False(t, b.Covered(i.Tile))
		}
	}
}

// Peel back the outbreak from the outside, without ticking the hearts.
func (b *battlefield) peel(t *testing.T, keep []uint32) {
	t.Helper()
	for range 40 {
		open := make([]uint32, 0)
		for _, c := range b.view(t).Cells {
			if c.Open && !c.Anchor && !slices.Contains(keep, c.ID) {
				open = append(open, c.ID)
			}
		}
		if len(open) == 0 {
			break
		}
		b.spread(open)
	}
}

// Compare the visible resistance of a sealed heart to its saved state.
func (b *battlefield) resistance(t *testing.T, id uint32) int {
	t.Helper()
	require.NoError(t, b.Flush(t.Context()))
	data, err := b.rows.LoadOccupation(t.Context(), clicks.World)
	require.NoError(t, err)
	payload, journal, _ := storage.SavedOccupation(t, data)
	saved := world.Restored(t, b.ground, payload, journal)
	for _, h := range saved.Live.Hearts {
		if h.Tile == id {
			c := b.cell(t, id)
			require.Equal(t, h.Reserve, c.HP)
			require.Equal(t, h.Capacity(), world.Capacity(t, c.Appearance))
			return c.HP
		}
	}
	t.Fatal("no heart")
	return 0
}

func testFullRing(t *testing.T, b *battlefield) {
	ctx := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "198.51.100.2"), uuid.NewString())
	var direct int64
	b.RecordOccupationStrikes = func(_ context.Context, strikes clicks.OccupationStrikes) error {
		direct += strikes.Hits[clicks.AccountOf(ctx)]
		return nil
	}
	geo := b.ground.Geography()
	disc := clicks.Disc(geo, outbreak, 3)
	inside := append([]uint32{outbreak}, clicks.Disc(geo, outbreak, 2)...)
	require.Len(t, inside, 19)
	closing := disc[len(inside)-1]
	b.peel(t, append(slices.Clone(inside), closing))
	terrain := charges.NewTerrain(geo, b.Visible())
	// One wall tile is still covered. Its hidden flag cannot close the ring.
	require.False(t, terrain.Holds(closing, "fr"))
	for _, id := range disc[len(inside):] {
		require.True(t, terrain.Holds(id, "fr"), "wall tile %d", id)
	}
	require.False(t, b.cell(t, inside[1]).Open)
	require.False(t, b.cell(t, outbreak).Open)

	hands := charges.NewMemoryStore()
	holder := charges.HolderOf(clicks.PayerOf(ctx))
	hands.Keep(holder, charges.Held{Enclosures: 2})
	wallet := charges.NewCharges(hands, charges.TestRules)
	takings := inmemory_ledger_storage.New(inmemory_ledger_storage.Config{}, inmemory_ledger_storage.NewMemoryPersistence(), nil)
	require.NoError(t, takings.Load(ctx))
	claims := clicks.NewClaiming(b, func() int { return 10 }, clicks.NewSnareLog())
	writer := ledger.NewRecording(b, claims, takings, cptime.SystemClock{})
	flags := catalog.NewOpenCatalog()
	plain := click_usecase.New(clicks.PlayedOf(b.ground.Tiles()), writer, flags)
	play := enclose_click.New(occupation_click.New(plain, b, flags), wallet, terrain, enclose_click.NewAnnexer(writer, wallet), charges.TestRules)
	target := b.target(t, closing)
	click := func(want *clicks.OccupationTarget) {
		t.Helper()
		_, err := play.Execute(ctx, click_usecase.In{TileID: closing, CountryID: "fr", Enclose: true, Occupation: want, Debit: func() bool { return true }})
		require.NoError(t, err)
	}

	for range 2 {
		click(&target)
		require.Equal(t, 2, hands.Kept(holder).Enclosures)
	}
	resistance := b.resistance(t, outbreak)
	before, err := b.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	click(&target)
	require.Equal(t, resistance-1, b.resistance(t, outbreak))
	require.True(t, terrain.Holds(closing, "fr"))
	require.Equal(t, 1, hands.Kept(holder).Enclosures)
	after, err := b.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	require.EqualValues(t, 1+len(inside), after.Strikes-before.Strikes)
	require.EqualValues(t, 3, direct, "only the three direct hits count, including the one that closed the ring")
	for _, id := range inside[1:] {
		require.Equal(t, 2, b.cell(t, id).HP, "one hit on tile %d", id)
	}
	click(nil)
	require.Equal(t, 1, hands.Kept(holder).Enclosures, "replaying a closed wall is not a new ring")

	// Reopen a gap. This time a conventional land take completes it.
	require.NoError(t, clicks.Seed(ctx, b, closing, "de"))
	click(nil)
	require.Zero(t, hands.Kept(holder).Enclosures)
	require.Equal(t, resistance-2, b.resistance(t, outbreak))
	require.EqualValues(t, 3, direct, "a land click with bonus damage adds no direct hits")
	for _, id := range inside[1:] {
		require.Equal(t, 1, b.cell(t, id).HP, "second ring on tile %d", id)
	}
}

func testHeartBonuses(t *testing.T, b *battlefield) {
	ctx := t.Context()
	b.peel(t, nil)
	heart := b.cell(t, outbreak)
	require.True(t, heart.Open)
	require.Greater(t, heart.HP, 4)
	land := b.ground.Geography().Neighbours(outbreak)[0]
	require.Empty(t, b.SpreadLand([]uint32{outbreak}, b.AimSpread(land, 1)))
	require.Equal(t, heart.HP-1, b.cell(t, outbreak).HP)
	_, err := b.Clear(ctx, clicks.Blast{Cleared: []uint32{outbreak}})
	require.NoError(t, err)
	require.Equal(t, heart.HP-2, b.cell(t, outbreak).HP)
	target := b.target(t, outbreak)
	virus := clicks.NewVirus(clicks.VirusID(uuid.NewString()), b.flagHolder, "test", true, "fr", outbreak)
	_, _, err = b.contagion().Start(ctx, virus.AtOccupation(&target), 5, b.now)
	require.NoError(t, err)
	require.Equal(t, heart.HP-3, b.resistance(t, outbreak))
	b.boot(t)
	loaded := b.cell(t, outbreak)
	require.Equal(t, heart.HP-3, loaded.HP)
	require.Equal(t, world.Capacity(t, heart.Appearance), world.Capacity(t, loaded.Appearance))

	// A wave that exactly covers the remaining energy must not also
	// clear the flag under the heart, even on a previously infected tile.
	wave := &clicks.Wave{Rings: 2, Depth: loaded.HP, Reach: 1, Cap: loaded.HP, Coast: []clicks.Landfall{{Tile: outbreak}}}
	blast, err := b.Clear(ctx, clicks.Blast{Wave: wave})
	require.NoError(t, err)
	require.Len(t, blast.Wave.Hits, 1)
	require.Equal(t, loaded.HP, blast.Wave.Hits[0].Struck)
	require.Empty(t, blast.Cleared)
	require.False(t, b.Covered(outbreak))
	require.Equal(t, b.flagHolder, b.HoldsOf([]uint32{outbreak})[0].Holder)
}

func testIsolated(t *testing.T, b *battlefield) {
	sealed := b.AimSpread(b.ground.Geography().Neighbours(outbreak)[0], 1)
	require.Contains(t, sealed, outbreak)
	b.peel(t, nil)
	c := b.cell(t, outbreak)
	require.True(t, c.Open)
	require.Greater(t, c.HP, 8)

	// The flags under the heart and its ring all belong to the same country.
	// Only the ring counts as a wall. Pausing leaves nothing to spend on.
	terrain := charges.NewTerrain(b.ground.Geography(), b.Visible())
	closing := b.ground.Geography().Neighbours(outbreak)[0]
	require.True(t, terrain.Holds(closing, "fr"))
	pocket := terrain.PocketClosedBy(closing, "fr", 1)
	require.False(t, pocket.Empty())
	require.Empty(t, pocket.Inside())
	require.Equal(t, []clicks.OccupationTarget{b.target(t, outbreak)}, pocket.Enclosure("fr", closing).Covered)
	b.order(t, "pause", nil)
	require.True(t, terrain.PocketClosedBy(closing, "fr", 1).Empty())
	b.order(t, "resume", nil)

	require.Empty(t, b.SpreadLand([]uint32{outbreak}, sealed))
	require.Equal(t, c.HP, b.cell(t, outbreak).HP, "a spread cannot drill through the last lobe")
	target := b.target(t, outbreak)
	paid := 0
	pay := func() bool { paid++; return true }
	left := c.HP
	for remaining := left; remaining > 0; remaining-- {
		require.True(t, b.StrikeOccupation(target, b.flagHolder, pay))
		c = b.cell(t, outbreak)
		require.Equal(t, remaining-1, c.HP)
	}
	require.False(t, b.StrikeOccupation(target, b.flagHolder, pay))
	require.Equal(t, left, paid)
	require.False(t, b.Covered(outbreak))
	require.False(t, slices.ContainsFunc(b.view(t).Cells, func(c clicks.OccupiedTile) bool { return c.ID == outbreak }))
	require.Equal(t, b.flagHolder, b.HoldsOf([]uint32{outbreak})[0].Holder)
}
