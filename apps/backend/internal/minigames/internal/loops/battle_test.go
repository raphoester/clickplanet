package loops

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

func squareField(t *testing.T, pilots int) *Field {
	t.Helper()
	const lat, lon, half, gap = 40.4, -82.8, 2.0, 0.08
	var world []planes.WorldTile
	stretch := math.Cos(lat * math.Pi / 180)
	for la := lat - half - gap; la <= lat+half+gap; la += gap {
		for lo := lon - half/stretch - gap; lo <= lon+half/stretch+gap; lo += gap / stretch {
			phi, theta := la*math.Pi/180, lo*math.Pi/180
			point := planes.Vec3{X: math.Cos(phi) * math.Sin(theta), Y: math.Sin(phi), Z: math.Cos(phi) * math.Cos(theta)}
			inside := math.Abs(la-lat) <= half && math.Abs(lo-lon) <= half/stretch
			world = append(world, planes.WorldTile{Point: point, Inside: inside})
		}
	}
	ground, err := planes.NewGround(world, gap*math.Pi/180, pilots, DefaultRules().TilesPerPlayer)
	require.NoError(t, err)
	return NewField(ground)
}

func battle(t *testing.T, teams []int, seed uint64) *Battle {
	t.Helper()
	return NewBattle(squareField(t, len(teams)), teams, DefaultRules(), seed)
}

func benched(p *Pilot) {
	p.Alive = false
	p.RespawnAt = math.Inf(1)
}

func fly(b *Battle, pilot int, want, seconds float64) {
	for range int(math.Round(seconds / Tick)) {
		b.Command(pilot, Command{Want: want})
		b.Step(Tick)
	}
}

func loop(b *Battle, pilot int, out float64) {
	p := b.pilots[pilot]
	h := math.Atan2(b.cy-p.Y, b.cx-p.X)
	fly(b, pilot, h, out)
	fly(b, pilot, h+math.Pi/2, 1)
	fly(b, pilot, h+math.Pi, out)
	fly(b, pilot, h-math.Pi/2, 1.2)
}

func flyAlone(b *Battle, pilot int, want, seconds float64) {
	p := b.pilots[pilot]
	for range int(math.Round(seconds / Tick)) {
		b.time += Tick
		b.Command(pilot, Command{Want: want})
		b.fly(p, Tick)
	}
}

func loopAlone(b *Battle, pilot int, out, turn float64) {
	p := b.pilots[pilot]
	h := math.Atan2(b.cy-p.Y, b.cx-p.X) + turn
	flyAlone(b, pilot, h, out)
	flyAlone(b, pilot, h+math.Pi/2, 1)
	flyAlone(b, pilot, h+math.Pi, out)
	flyAlone(b, pilot, h-math.Pi/2, 1.2)
}

func capturesOf(events []Event) []Capture {
	var out []Capture
	for _, e := range events {
		if c, ok := e.(Capture); ok {
			out = append(out, c)
		}
	}
	return out
}

func cutsOf(events []Event) []Cut {
	var out []Cut
	for _, e := range events {
		if c, ok := e.(Cut); ok {
			out = append(out, c)
		}
	}
	return out
}

func TestEachTeamStartsOnItsHomeDisk(t *testing.T) {
	b := battle(t, []int{0, 1, 2}, 7)

	for team := range 3 {
		assert.InDelta(t, math.Pi*5.6*5.6, float64(b.Held(team)), 25)
	}
	for _, p := range b.pilots {
		assert.Equal(t, p.Team+1, int(b.owner[p.Tile]))
	}
}

func TestALoopBackHomeTakesTheTrailAndWhatItClosesIn(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	benched(b.pilots[1])
	before := b.Held(0)

	loop(b, 0, 1.2)

	captures := capturesOf(b.Events())
	require.Len(t, captures, 1)
	assert.Greater(t, len(captures[0].Tiles), 80)
	assert.Equal(t, before+len(captures[0].Tiles), b.Held(0))
	assert.Empty(t, b.pilots[0].Trail)
	for _, c := range captures[0].Tiles {
		assert.Equal(t, uint8(1), b.owner[c])
		assert.Equal(t, uint8(0), b.trailOf[c])
	}
}

func TestAHeadThatEntersARivalsTrailCutsItAndTheCutCostsItsLandOutsideHome(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	benched(b.pilots[1])
	loop(b, 0, 1.2)
	home := b.Held(0) - len(capturesOf(b.Events())[0].Tiles)
	p := b.pilots[0]
	fly(b, 0, math.Atan2(b.cy-p.Y, b.cx-p.X), 0.7)
	require.NotEmpty(t, p.Trail)
	rival := b.pilots[1]
	rival.Alive = true

	b.visit(rival, p.Trail[len(p.Trail)/2])

	assert.False(t, p.Alive)
	assert.Empty(t, p.Trail)
	assert.Equal(t, 1, p.Deaths)
	assert.Equal(t, 1, rival.Kills)
	assert.Equal(t, home, b.Held(0))
	cuts := cutsOf(b.Events())
	require.Len(t, cuts, 1)
	assert.Equal(t, Cut{Pilot: 0, By: 1, X: p.X, Y: p.Y, At: b.time, RespawnAt: b.time + 2, Lost: cuts[0].Lost}, cuts[0])
	assert.NotEmpty(t, cuts[0].Lost)
}

func TestACutPilotComesBackHomeAfterTwoSecondsAndRetakesItsDisk(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	benched(b.pilots[1])
	p := b.pilots[0]
	b.cut(p, p)
	disk := b.homes[0]
	rivalTile := -1
	for c := range b.owner {
		if b.field.Distance(c, disk.X, disk.Y) < 2 && c != disk.Tile {
			rivalTile = c
		}
	}
	b.setOwner(rivalTile, 2, 2)

	fly(b, 0, 0, 2)

	assert.True(t, p.Alive)
	assert.Equal(t, disk.Tile, p.Tile)
	assert.Equal(t, uint8(1), b.owner[rivalTile])
}

func TestAPilotThatCrossesItsOwnTrailCutsItself(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	benched(b.pilots[1])
	p := b.pilots[0]
	fly(b, 0, math.Atan2(b.cy-p.Y, b.cx-p.X), 1.5)
	require.Greater(t, len(p.Trail), 6)

	b.visit(p, p.Trail[1])

	assert.False(t, p.Alive)
	assert.Equal(t, 1, p.Deaths)
	assert.Equal(t, 0, p.Kills)
}

func TestATightTurnMayCrossTheLastTrailTiles(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	benched(b.pilots[1])
	p := b.pilots[0]
	fly(b, 0, math.Atan2(b.cy-p.Y, b.cx-p.X), 1.5)

	b.visit(p, p.Trail[len(p.Trail)-2])

	assert.True(t, p.Alive)
}

func TestALoopClosedOverARivalsLandTakesIt(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	p := b.pilots[0]
	h := math.Atan2(b.cy-p.Y, b.cx-p.X)
	inside := b.field.TileAt(p.X+math.Cos(h)*8+math.Cos(h+math.Pi/2)*5, p.Y+math.Sin(h)*8+math.Sin(h+math.Pi/2)*5)
	require.GreaterOrEqual(t, inside, 0)
	var rivalLand []int
	for c := range b.owner {
		if b.field.Distance(c, b.field.Xs[inside], b.field.Ys[inside]) < 2.5 {
			b.setOwner(c, 2, 2)
			rivalLand = append(rivalLand, c)
		}
	}
	rivalHeld := b.Held(1)

	loopAlone(b, 0, 1.2, 0)

	captures := capturesOf(b.Events())
	require.Len(t, captures, 1)
	assert.Equal(t, len(rivalLand), captures[0].Stolen)
	assert.Equal(t, rivalHeld-len(rivalLand), b.Held(1))
	for _, c := range rivalLand {
		assert.Equal(t, uint8(1), b.owner[c])
	}
}

func TestARivalWhoseTrailALoopClosesInIsCut(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	p, rival := b.pilots[0], b.pilots[1]
	h := math.Atan2(b.cy-p.Y, b.cx-p.X)
	inside := b.field.TileAt(p.X+math.Cos(h)*8+math.Cos(h+math.Pi/2)*5, p.Y+math.Sin(h)*8+math.Sin(h+math.Pi/2)*5)
	rival.X, rival.Y, rival.Tile = b.field.Xs[inside], b.field.Ys[inside], inside
	rival.Trail = []int{inside}
	b.trailOf[inside] = 2

	loopAlone(b, 0, 1.2, 0)

	assert.False(t, rival.Alive)
	assert.Equal(t, 1, p.Kills)
	assert.Equal(t, uint8(1), b.owner[inside])
}

func TestARivalWhoseHeadALoopClosesInIsCutEvenWithoutATrail(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	p, rival := b.pilots[0], b.pilots[1]
	h := math.Atan2(b.cy-p.Y, b.cx-p.X)
	inside := b.field.TileAt(p.X+math.Cos(h)*8+math.Cos(h+math.Pi/2)*5, p.Y+math.Sin(h)*8+math.Sin(h+math.Pi/2)*5)
	b.setOwner(inside, 2, 2)
	rival.X, rival.Y, rival.Tile = b.field.Xs[inside], b.field.Ys[inside], inside

	loopAlone(b, 0, 1.2, 0)

	assert.False(t, rival.Alive)
	assert.Equal(t, 1, p.Kills)
	assert.Equal(t, uint8(1), b.owner[inside])
}

func TestTeammatesShareLandAndNeverCutEachOther(t *testing.T) {
	b := battle(t, []int{0, 0, 1}, 5)
	a, mate := b.pilots[0], b.pilots[1]
	flyAlone(b, 1, math.Atan2(b.cy-mate.Y, b.cx-mate.X), 1.2)
	require.NotEmpty(t, mate.Trail)
	crossed := mate.Trail[len(mate.Trail)/2]

	b.visit(a, crossed)

	assert.True(t, mate.Alive)
	assert.Equal(t, uint8(2), b.trailOf[crossed])
	assert.NotContains(t, a.Trail, crossed)
}

func TestACutCostsOnlyTheLandTheCutPilotTook(t *testing.T) {
	b := battle(t, []int{0, 0, 1}, 5)
	loopAlone(b, 0, 1.2, 0)
	loopAlone(b, 1, 1.2, math.Pi)
	captures := capturesOf(b.Events())
	require.Len(t, captures, 2)
	mine, theirs := captures[0].Tiles, captures[1].Tiles
	held := b.Held(0)

	b.cut(b.pilots[1], b.pilots[2])

	assert.Equal(t, held-len(theirs), b.Held(0))
	for _, c := range mine {
		assert.Equal(t, uint8(1), b.owner[c])
	}
}

func TestTheRankingIsLandThenCutsThenFewerDeathsThenTheSeed(t *testing.T) {
	assert.Equal(t, []int{1, 0}, Rank([]Score{{Tiles: 10}, {Tiles: 11}}, 1))
	assert.Equal(t, []int{0, 1}, Rank([]Score{{Tiles: 10, Kills: 2}, {Tiles: 10, Kills: 1}}, 1))
	assert.Equal(t, []int{1, 0}, Rank([]Score{{Tiles: 10, Kills: 1, Deaths: 3}, {Tiles: 10, Kills: 1, Deaths: 2}}, 1))
	tied := []Score{{Tiles: 5}, {Tiles: 5}, {Tiles: 5}}
	once, again := Rank(tied, 42), Rank(tied, 42)
	assert.Equal(t, once, again)
	assert.ElementsMatch(t, []int{0, 1, 2}, once)
	firsts := cpcolls.NewSet[int]()
	for seed := range uint64(40) {
		firsts.Add(Rank(tied, seed)[0])
	}
	assert.Equal(t, 3, firsts.Len())
}

func TestAMatchIsTheSameFromTheSameSeed(t *testing.T) {
	play := func(seed uint64) (*Battle, []Pilot) {
		b := battle(t, []int{0, 1, 1, 2}, seed)
		for k := range 360 {
			for pilot := range b.pilots {
				b.Command(pilot, Command{Seq: uint32(k), Want: float64(pilot) + math.Sin(float64(k)/20+float64(pilot))*2.5})
			}
			b.Step(Tick)
		}
		return b, b.Pilots()
	}
	one, pilotsOne := play(9)
	two, pilotsTwo := play(9)
	other, _ := play(10)

	assert.Equal(t, one.Owners(), two.Owners())
	assert.Equal(t, pilotsOne, pilotsTwo)
	assert.Equal(t, one.Scores(), two.Scores())
	assert.NotEqual(t, one.Homes(), other.Homes())
}

func TestATickTellsOnlyTheTrailTilesLaidSinceTheLast(t *testing.T) {
	b := battle(t, []int{0, 1}, 3)
	benched(b.pilots[1])
	p := b.pilots[0]
	h := math.Atan2(b.cy-p.Y, b.cx-p.X)
	fly(b, 0, h, 1)
	first := b.Laid()[0]
	fly(b, 0, h, 0.3)
	second := b.Laid()[0]

	assert.Equal(t, p.Trail, append(slices.Clone(first), second...))
	assert.Empty(t, b.Laid()[0])
}
