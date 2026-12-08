package clicks

import (
	"cmp"
	"container/heap"
	"math"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	// Tile spacings a second.
	waveSpeed  = 9.0
	inlandStep = 220 * time.Millisecond
)

type Landfall struct {
	Tile uint32
	Arc  float64
}

type Sea struct {
	Points []Vec3
	Coast  []Landfall
}

func (s Sea) Within(centre Vec3, radius float64) Sea {
	within := math.Cos(radius)
	inside := Sea{}
	for _, point := range s.Points {
		if unit := point.Unit(); unit.X*centre.X+unit.Y*centre.Y+unit.Z*centre.Z > within {
			inside.Points = append(inside.Points, point)
		}
	}
	return inside
}

// Wave is a bomb's at sea: Coast is what its sea touches, Hits what Clear's flood reached, first reached first.
type Wave struct {
	Reach float64
	Rings float64
	Depth int
	// Each tile flooded and each shield struck is one.
	Cap   int
	Coast []Landfall
	Hits  []WaveHit
}

// WaveHit floods its tile when Struck is 0; otherwise the tile keeps its flag.
type WaveHit struct {
	Tile   uint32
	After  time.Duration
	Struck int
}

func (w Wave) Flood(land Neighbourhood, shields func(tile uint32) int) []WaveHit {
	flood := flooding{best: map[uint32]water{}, met: cpcolls.NewSet[uint32]()}
	for _, landfall := range w.Coast {
		if landfall.Arc < w.Reach {
			flood.offer(water{tile: landfall.Tile, power: w.powerAt(landfall.Arc), at: w.arrivalAt(landfall.Arc)})
		}
	}

	var hits []WaveHit
	for flood.waiting.Len() > 0 {
		next := heap.Pop(&flood.waiting).(water) //nolint:forcetypeassert // the heap holds water alone.
		if flood.met.Contains(next.tile) {
			continue
		}
		flood.met.Add(next.tile)
		standing := shields(next.tile)
		hits = append(hits, WaveHit{Tile: next.tile, After: next.at, Struck: min(standing, next.power)})
		left := next.power - 1 - standing
		if left < 1 {
			continue
		}
		for _, inland := range land.Neighbours(next.tile) {
			if !flood.met.Contains(inland) {
				flood.offer(water{tile: inland, power: left, at: next.at + inlandStep})
			}
		}
	}

	slices.SortStableFunc(hits, func(a, b WaveHit) int {
		return cmp.Or(cmp.Compare(a.After, b.After), cmp.Compare(a.Tile, b.Tile))
	})
	return w.capped(hits)
}

func (w Wave) powerAt(arc float64) int {
	return int(math.Ceil(float64(w.Depth) * (1 - arc/w.Reach)))
}

func (w Wave) arrivalAt(arc float64) time.Duration {
	return time.Duration(arc / w.Reach * w.Rings / waveSpeed * float64(time.Second))
}

func (w Wave) capped(hits []WaveHit) []WaveHit {
	work := 0
	for i, hit := range hits {
		if work >= w.Cap {
			return hits[:i]
		}
		work += max(hit.Struck, 1)
	}
	return hits
}

type water struct {
	tile  uint32
	power int
	at    time.Duration
}

func (w water) stronger(than water) bool {
	return w.power > than.power || (w.power == than.power && w.at < than.at)
}

type flooding struct {
	best    map[uint32]water
	met     *cpcolls.Set[uint32]
	waiting waters
}

func (f *flooding) offer(next water) {
	if was, offered := f.best[next.tile]; offered && !next.stronger(was) {
		return
	}
	f.best[next.tile] = next
	heap.Push(&f.waiting, next)
}

// waters pops the strongest water first, then the earliest.
type waters []water

func (w waters) Len() int { return len(w) }

func (w waters) Less(i, j int) bool {
	if w[i].power != w[j].power || w[i].at != w[j].at {
		return w[i].stronger(w[j])
	}
	return w[i].tile < w[j].tile
}

func (w waters) Swap(i, j int) { w[i], w[j] = w[j], w[i] }

func (w *waters) Push(x any) { *w = append(*w, x.(water)) } //nolint:forcetypeassert // the heap holds water alone.

func (w *waters) Pop() any {
	old := *w
	last := old[len(old)-1]
	*w = old[:len(old)-1]
	return last
}
