package planes

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	chaseReach = 25.0
	bombGap    = 0.5
	aimEvery   = 15
)

// raider flies a plane to win: it chases an enemy plane in reach, else bombs the nearest enemy land, else flies home
// to reload.
type raider struct {
	b      *Dogfight
	seq    uint32
	aim    []point
	bombAt []float64
}

func (r *raider) nearestLand(p Plane, enemy bool) point {
	best, bestD := point{p.X, p.Y}, math.Inf(1)
	for cell, o := range r.b.owner {
		if (enemy && (int(o) == p.Faction || o == 0)) || (!enemy && int(o) != p.Faction) {
			continue
		}
		if d := sq(r.b.ground.Xs[cell]-p.X) + sq(r.b.ground.Ys[cell]-p.Y); d < bestD {
			best, bestD = point{r.b.ground.Xs[cell], r.b.ground.Ys[cell]}, d
		}
	}
	return best
}

func (r *raider) fly(tick int) {
	planes := r.b.Planes()
	for k, p := range planes {
		if !p.Alive {
			continue
		}
		if tick%aimEvery == 0 {
			r.aim[k] = r.nearestLand(p, p.Bombs > 0)
		}
		target := r.aim[k]
		closest := chaseReach
		for _, other := range planes {
			if other.Alive && other.Faction != p.Faction {
				if d := math.Hypot(other.X-p.X, other.Y-p.Y); d < closest {
					closest = d
					target = point{other.X + math.Cos(other.Heading)*3, other.Y + math.Sin(other.Heading)*3}
				}
			}
		}
		ahead := r.b.rules.Speed * BombThrow
		landsOn := r.b.ownerAt(p.X+math.Cos(p.Heading)*ahead, p.Y+math.Sin(p.Heading)*ahead)
		bombs := 0
		if landsOn != 0 && landsOn != p.Faction && r.b.time-r.bombAt[k] >= bombGap {
			bombs = 1
			r.bombAt[k] = r.b.time
		}
		r.seq++
		r.b.Command(k, Command{Seq: r.seq, Steers: []float64{math.Atan2(target.y-p.Y, target.x-p.X)}, Bombs: bombs, View: r.b.time})
	}
}

func shares(b *Dogfight, countries int) string {
	parts := make([]string, countries)
	for k := range parts {
		parts[k] = fmt.Sprintf("%.0f", 100*float64(b.Held(k+1))/float64(b.ground.Count()))
	}
	return strings.Join(parts, "/")
}

func TestMeasureTheLandThatChangesHandsWhenEveryPilotPlaysToWin(t *testing.T) {
	if os.Getenv("MINIGAMES_MEASURE") == "" {
		t.Skip("set MINIGAMES_MEASURE=1 to fly raiders through whole matches")
	}
	for _, name := range []string{"Brokopondo", "Ohio"} {
		province := realProvinceNamed(t, name)
		for _, match := range []struct{ countries, pilots int }{{2, 1}, {2, 2}, {4, 5}} {
			ground, err := NewGround(province.world(), province.Spacing, match.countries*match.pilots, DefaultRules().TilesPerPlayer)
			require.NoError(t, err)
			factions := make([]int, 0, match.countries*match.pilots)
			for k := range match.countries * match.pilots {
				factions = append(factions, k%match.countries+1)
			}
			for seed := uint64(1); seed <= 4; seed++ {
				b := NewDogfight(ground, match.countries, factions, DefaultRules(), seed)
				start := b.Owners()
				begin := shares(b, match.countries)
				r := &raider{b: b, aim: make([]point, len(factions)), bombAt: make([]float64, len(factions))}
				for tick := 0; b.Time() < DefaultRules().RoundSeconds; tick++ {
					r.fly(tick)
					b.Step(1.0 / 30)
				}
				moved, kills := 0, 0
				for cell, o := range b.Owners() {
					if o != start[cell] {
						moved++
					}
				}
				for _, p := range b.Planes() {
					kills += p.Kills
				}
				t.Logf("%s %d countries x %d, seed %d: start %s, end %s, %.0f%% of the cells changed hands, %d kills",
					name, match.countries, match.pilots, seed, begin, shares(b, match.countries),
					100*float64(moved)/float64(ground.Count()), kills)
			}
		}
	}
}
