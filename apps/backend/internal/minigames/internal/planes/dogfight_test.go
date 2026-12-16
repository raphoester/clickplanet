package planes

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const step = 1.0 / 120

func squareProvince() ([]WorldTile, float64) {
	const lat, lon, half, gap = 40.4, -82.8, 2.0, 0.08
	var world []WorldTile
	for la := lat - half - gap; la <= lat+half+gap; la += gap {
		for lo := lon - half/math.Cos(lat*math.Pi/180) - gap; lo <= lon+half/math.Cos(lat*math.Pi/180)+gap; lo += gap / math.Cos(lat*math.Pi/180) {
			phi, theta := la*math.Pi/180, lo*math.Pi/180
			point := Vec3{math.Cos(phi) * math.Sin(theta), math.Sin(phi), math.Cos(phi) * math.Cos(theta)}
			inside := math.Abs(la-lat) <= half && math.Abs(lo-lon) <= half/math.Cos(lat*math.Pi/180)
			world = append(world, WorldTile{Point: point, Inside: inside})
		}
	}
	return world, gap * math.Pi / 180
}

// The thousand seeded duels share the same ground. Each gets its own
// split, pilots and mutable state in NewDogfight.
var duelGround = sync.OnceValues(func() (*Ground, error) {
	world, spacing := squareProvince()
	return NewGround(world, spacing, 2, DefaultRules().TilesPerPlayer)
})

func testGround(t *testing.T) *Ground {
	t.Helper()
	ground, err := duelGround()
	require.NoError(t, err)
	return ground
}

func duel(t *testing.T, seed uint64) *Dogfight {
	t.Helper()
	return NewDogfight(testGround(t), 2, []int{1, 2}, DefaultRules(), seed)
}

func median(values []float64) float64 {
	slices.Sort(values)
	return values[len(values)/2]
}

func centre(b *Dogfight) (float64, float64) {
	return (b.ground.MinX + b.ground.MaxX) / 2, (b.ground.MinY + b.ground.MaxY) / 2
}

func place(p *Plane, x, y, heading float64) {
	p.X, p.Y, p.Heading, p.Want = x, y, heading, heading
	p.ShieldUntil = 0
	p.RespawnAt = math.Inf(1)
}

func TestGroundHoldsTheTilesTheDensityAsks(t *testing.T) {
	ground := testGround(t)

	assert.InDelta(t, 2*DefaultRules().TilesPerPlayer, float64(ground.Count()), 0.1*2*DefaultRules().TilesPerPlayer)
}

func TestSteadyFireFromATailDownsARival(t *testing.T) {
	var times []float64
	for seed := uint64(1); seed <= 100; seed++ {
		b := duel(t, seed)
		random := rand.New(rand.NewPCG(seed, 41)) //nolint:gosec // a test's dice.
		gun, target := b.planes[0], b.planes[1]
		cx, cy := centre(b)
		h := random.Float64() * 2 * math.Pi
		place(target, cx+math.Cos(h)*20, cy+math.Sin(h)*20, h+math.Pi)
		place(gun, target.X+math.Cos(h)*5, target.Y+math.Sin(h)*5+random.Float64()-0.5, h+math.Pi)
		gun.ShieldUntil = math.Inf(1)
		firstShot := -1.0
		for t := 0.0; t < 15 && target.Alive; t += step {
			if firstShot < 0 && gun.GunAt > 0 {
				firstShot = b.time
			}
			b.steer(gun, math.Atan2(target.Y-gun.Y, target.X-gun.X))
			b.Step(step)
		}
		require.False(t, target.Alive)
		times = append(times, b.time-firstShot)
	}

	t.Logf("median %.2f s", median(times))
	assert.InDelta(t, 1.5, median(times), 0.2)
}

func TestFireOnAPlaneTurningHardDownsIt(t *testing.T) {
	var times []float64
	downed := 0
	for seed := uint64(1); seed <= 100; seed++ {
		b := duel(t, seed)
		random := rand.New(rand.NewPCG(seed, 37)) //nolint:gosec // a test's dice.
		gun, target := b.planes[0], b.planes[1]
		cx, cy := centre(b)
		h := random.Float64() * 2 * math.Pi
		place(target, cx, cy, h)
		place(gun, cx-math.Cos(h)*5, cy-math.Sin(h)*5+random.Float64()-0.5, h)
		firstShot, turnAt, side := -1.0, 0.0, 1.0
		for t := 0.0; t < 10 && target.Alive; t += step {
			if firstShot < 0 && gun.GunAt > 0 {
				firstShot = b.time
			}
			if b.time >= turnAt {
				side = -side
				target.Want = target.Heading + side*1.9
				turnAt = b.time + 0.5 + random.Float64()*0.7
			}
			b.steer(gun, math.Atan2(target.Y-gun.Y, target.X-gun.X))
			b.Step(step)
		}
		if !target.Alive {
			downed++
			times = append(times, b.time-firstShot)
		}
	}

	t.Logf("downed %d of 100, median %.2f s", downed, median(times))
	assert.GreaterOrEqual(t, downed, 90)
	assert.InDelta(t, 1.4, median(times), 0.3)
}

func TestKnockoutLastsSixSeconds(t *testing.T) {
	b := duel(t, 1)
	victim := b.planes[1]
	victim.ShieldUntil = 0
	b.damage(victim, 1000, 0, 0)
	downAt := b.time
	for victim.RespawnAt > b.time+step/2 {
		require.False(t, victim.Alive)
		b.Step(step)
	}
	b.Step(step)

	assert.True(t, victim.Alive)
	assert.InDelta(t, 6, b.time-downAt, 2*step)
	assert.Equal(t, 1, b.planes[0].Kills)
	assert.Equal(t, 1, victim.Deaths)
}

type fortPass int

const (
	straight fortPass = iota
	jink
	dodge
	loopOut
)

func fortHitRate(t *testing.T, pass fortPass) float64 {
	t.Helper()
	fired, hits := 0, 0
	for seed := uint64(1); seed <= 200; seed++ {
		b := duel(t, seed)
		random := rand.New(rand.NewPCG(seed, 53)) //nolint:gosec // a test's dice.
		me, rival := b.planes[0], b.planes[1]
		rival.Alive = false
		rival.RespawnAt = math.Inf(1)
		fort := b.capitalOf(2)
		a := random.Float64() * 2 * math.Pi
		side := (random.Float64() - 0.5) * 3
		place(me, fort.X-math.Cos(a)*11-math.Sin(a)*side, fort.Y-math.Sin(a)*11+math.Cos(a)*side, a)
		me.HP = 1e6
		me.LoopReadyAt = 0
		turnAt, turnSide, firstShotAt, seen, dodgeAt := 0.0, 1.0, -1.0, 0, math.Inf(1)
		shells := 0
		for t := 0.0; t < 22/b.planeSpeed(me)+flakFlight+0.2; t += step {
			if firstShotAt < 0 && shells > 0 {
				firstShotAt = b.time
			}
			switch pass {
			case jink:
				if b.time >= turnAt {
					turnSide = -turnSide
					me.Want = a + turnSide*1.1
					turnAt = b.time + 0.35 + random.Float64()*0.25
				}
			case dodge:
				if shells > seen {
					seen = shells
					dodgeAt = b.time + 0.3
				}
				if b.time >= dodgeAt {
					dodgeAt = math.Inf(1)
					turnSide = -turnSide
					me.Want = me.Heading + turnSide*1.2
				}
			case loopOut:
				if firstShotAt >= 0 && b.time-firstShotAt > 0.3 && b.loopReady(me) {
					b.loop(me, me.Heading+math.Pi)
				}
			case straight:
			}
			b.Step(step)
			for _, e := range b.Events() {
				switch e := e.(type) {
				case Shell:
					shells++
				case Hit:
					if e.By < 0 {
						hits++
					}
				}
			}
		}
		fired += shells - len(b.shells)
	}
	t.Logf("%d shells, %.2f hit", fired, float64(hits)/float64(fired))
	return float64(hits) / float64(fired)
}

func TestFortsHitAPlaneFlyingStraight(t *testing.T) {
	assert.GreaterOrEqual(t, fortHitRate(t, straight), 0.95)
}

func TestFortsHitAPlaneTurningOneWayThenTheOtherHalfTheTime(t *testing.T) {
	assert.InDelta(t, 0.58, fortHitRate(t, jink), 0.12)
}

func TestFortsHitAPlaneTurningHardAfterTheMark(t *testing.T) {
	assert.GreaterOrEqual(t, fortHitRate(t, dodge), 0.9)
}

func TestALoopDodgesHalfTheShells(t *testing.T) {
	assert.InDelta(t, 0.54, fortHitRate(t, loopOut), 0.12)
}

func TestASharpSteerTurnsAndNeverLoops(t *testing.T) {
	b := duel(t, 1)
	me := b.planes[0]
	x, y := centre(b)
	place(me, x, y, 0)
	require.True(t, b.loopReady(me))
	want := 170 * math.Pi / 180
	b.Command(0, Command{Seq: 1, Steers: []float64{want}, View: b.Time()})
	b.Step(0.1)

	assert.False(t, b.looping(me))
	assert.InDelta(t, DefaultRules().TurnRate*0.1, me.Heading, 0.05)
	for range 120 {
		b.Step(step)
	}
	assert.False(t, b.looping(me))
	assert.InDelta(t, want, me.Heading, 1e-6)
}

func TestTheLoopCommandLoops(t *testing.T) {
	b := duel(t, 1)
	me := b.planes[0]
	x, y := centre(b)
	place(me, x, y, 0)
	b.Command(0, Command{Seq: 1, Loop: true, View: b.Time()})

	assert.True(t, b.looping(me))
	assert.InDelta(t, math.Pi, math.Abs(me.LoopTo), 1e-9)
}

func TestASteerDuringALoopIsFlownWhenTheLoopEnds(t *testing.T) {
	b := duel(t, 1)
	me := b.planes[0]
	x, y := centre(b)
	place(me, x, y, 0)
	b.Command(0, Command{Seq: 1, Loop: true, View: b.Time()})
	require.True(t, b.looping(me))
	b.Command(0, Command{Seq: 2, Steers: []float64{math.Pi / 2}, View: b.Time()})
	for b.looping(me) {
		b.Step(step)
	}

	assert.InDelta(t, math.Pi, math.Abs(me.Heading), 0.2)
	assert.InDelta(t, math.Pi/2, me.Want, 1e-9)
	b.Step(step)
	assert.Less(t, math.Abs(angleDiff(math.Pi/2, me.Heading)), math.Pi/2)
}

func TestAPadBoostsSixtyPercentForTwoAndAHalfSeconds(t *testing.T) {
	b := duel(t, 1)
	require.NotEmpty(t, b.pads)
	me := b.planes[0]
	pad := b.pads[0]
	place(me, pad.X, pad.Y, 0)
	b.Step(step)
	require.True(t, b.boosting(me))
	boostedAt := me.Clock

	x := me.X
	b.Step(step)
	assert.InDelta(t, DefaultRules().Speed*1.6*step, me.X-x, 1e-9)
	for b.boosting(me) {
		b.Step(step)
	}

	assert.InDelta(t, 2.5, me.Clock-boostedAt, 2*step)
}

func TestFourBombsOfRadiusFourComeBackOneEachReloadOverOwnLand(t *testing.T) {
	b := duel(t, 1)
	me, rival := b.planes[0], b.planes[1]
	rival.Alive = false
	rival.RespawnAt = math.Inf(1)
	capital := b.capitalOf(1)
	place(me, capital.X, capital.Y, 0)
	me.HP = 1e6
	require.Equal(t, 4, me.Bombs)

	for range 5 {
		b.Command(0, Command{Bombs: 1, View: b.time})
	}
	require.Equal(t, 0, me.Bombs)
	place(me, capital.X, capital.Y, 0)
	for me.Bombs == 0 {
		place(me, capital.X, capital.Y, 0)
		b.Step(step)
	}

	assert.InDelta(t, 1.5, b.time, 2*step)
}

func TestABombTakesTheTilesWithinItsRadius(t *testing.T) {
	b := duel(t, 1)
	me := b.planes[0]
	enemy := b.capitalOf(2)
	ahead := DefaultRules().Speed * BombThrow
	place(me, enemy.X-ahead, enemy.Y, 0)
	b.dropBomb(me)
	for range int(BombFall/step) + 2 {
		b.Step(step)
	}

	var taken []int
	for _, e := range b.Events() {
		if landing, ok := e.(Landing); ok {
			taken = landing.Tiles
		}
	}
	require.NotEmpty(t, taken)
	for _, tile := range taken {
		assert.LessOrEqual(t, math.Hypot(b.ground.Xs[tile]-enemy.X, b.ground.Ys[tile]-enemy.Y), 4+1e-9)
	}
	assert.Equal(t, 1, b.holderOf(enemy))
}

func TestASplitOfNoTileHasNoMiddle(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 1)) //nolint:gosec // a test's dice.
	part, middles := testGround(t).splitTiles([]int{}, 3, random)

	assert.Empty(t, part)
	assert.Equal(t, []int{-1, -1, -1}, middles)
}

func TestAFactionWithNoTileGetsNoFort(t *testing.T) {
	ground := testGround(t)
	owner := make([]uint8, ground.Count())
	for i := range owner {
		owner[i] = 1
	}
	random := rand.New(rand.NewPCG(1, 1)) //nolint:gosec // a test's dice.
	_, middles := ground.split(1, random)

	forts := fortsOf(ground, owner, []int{middles[0], -1}, 3, random)

	require.NotEmpty(t, forts)
	for _, fort := range forts {
		assert.Equal(t, 1, fort.Home, "faction 2 holds no tile: no capital, no fort")
	}
}
