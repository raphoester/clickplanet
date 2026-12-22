package loss_recap_query

import (
	"cmp"
	"encoding/binary"
	"math"
	"slices"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type Ground interface {
	Neighbours(id uint32) []uint32
	Position(id uint32) (clicks.Vec3, bool)
}

const (
	shownTakers = 3
	// Counted on earth-1's tiles.
	leastTiles = 10
	leastShare = 0.02
)

// A tile's owner at since is what it held before its first change at or after since.
type losses struct {
	since   time.Time
	world   clicks.Stage
	erasure *ledger.Erasure
	was     map[uint32]string
	moved   *cpcolls.Set[uint32]
}

func newLosses(since time.Time, world clicks.Stage) *losses {
	return &losses{
		since: since, world: world, erasure: ledger.NewErasure(), was: map[uint32]string{}, moved: cpcolls.NewSet[uint32](),
	}
}

// The entries come in position order.
func (l *losses) record(entry ledger.Entry) error {
	if entry.Stage != l.world {
		_, err := ledger.EventOf(entry)
		return err //nolint:wrapcheck // it names the kind it does not know.
	}
	if taking, plain := l.erasure.PlainTake(entry); plain {
		if !entry.At.Before(l.since) {
			l.change(taking)
		}
		return nil
	}
	event, kept, err := l.erasure.Read(entry)
	if err != nil || !kept || entry.At.Before(l.since) {
		return err //nolint:wrapcheck // it names the kind it does not know.
	}
	event.Replay(l.change)
	return nil
}

func (l *losses) change(taking ledger.Taking) {
	if _, seen := l.was[taking.Tile]; !seen {
		l.was[taking.Tile] = taking.Previous
	}
	if taking.Moved {
		l.moved.Add(taking.Tile)
	} else {
		l.moved.Delete(taking.Tile)
	}
}

func (l *losses) recap(flag string, now clicks.DenseBatch, ground Ground, scale cpboards.Scale) *planetv1.LossRecap {
	held := 0
	for i := 0; i+1 < len(now.Tiles); i += 2 {
		if ownerAt(now, i/2) == flag {
			held++
		}
	}
	taken := map[string][]uint32{}
	lost := 0
	for tile, was := range l.was {
		owner := ownerOf(now, tile)
		switch {
		case was == flag && owner != flag:
			held++
			if owner != "" && !l.moved.Contains(tile) {
				taken[owner] = append(taken[owner], tile)
				lost++
			}
		case was != flag && owner == flag:
			held--
		}
	}
	if lost < max(scale.Tiles(leastTiles), int(math.Ceil(float64(held)*leastShare))) {
		return nil
	}

	takers := make([]*planetv1.LossTaker, 0, len(taken))
	for country, tiles := range taken {
		takers = append(takers, &planetv1.LossTaker{CountryId: country, Tiles: uint32(len(tiles))}) //nolint:gosec // a board's tiles fit.
	}
	slices.SortFunc(takers, func(a, b *planetv1.LossTaker) int {
		return cmp.Or(cmp.Compare(b.GetTiles(), a.GetTiles()), cmp.Compare(a.GetCountryId(), b.GetCountryId()))
	})
	takers = takers[:min(len(takers), shownTakers)]
	for _, taker := range takers {
		taker.TileId = middleOf(largestGroup(taken[taker.GetCountryId()], ground), ground)
	}
	return &planetv1.LossRecap{Tiles: uint32(lost), Takers: takers} //nolint:gosec // a board's tiles fit.
}

func ownerOf(now clicks.DenseBatch, tile uint32) string {
	if tile < now.Start {
		return ""
	}
	return ownerAt(now, int(tile-now.Start))
}

func ownerAt(now clicks.DenseBatch, index int) string {
	if 2*index+1 >= len(now.Tiles) {
		return ""
	}
	code := int(binary.LittleEndian.Uint16(now.Tiles[2*index:]))
	if code >= len(now.Codes) {
		return ""
	}
	return now.Codes[code]
}

func largestGroup(tiles []uint32, ground Ground) []uint32 {
	slices.Sort(tiles)
	in := cpcolls.NewSet(tiles...)
	var largest []uint32
	seen := cpcolls.NewSetWithCapacity[uint32](len(tiles))
	for _, start := range tiles {
		if seen.Contains(start) {
			continue
		}
		seen.Add(start)
		group := []uint32{start}
		for next := 0; next < len(group); next++ {
			for _, neighbour := range ground.Neighbours(group[next]) {
				if in.Contains(neighbour) && !seen.Contains(neighbour) {
					seen.Add(neighbour)
					group = append(group, neighbour)
				}
			}
		}
		if len(group) > len(largest) {
			largest = group
		}
	}
	return largest
}

func middleOf(group []uint32, ground Ground) uint32 {
	var mean clicks.Vec3
	for _, tile := range group {
		at, _ := ground.Position(tile)
		mean = clicks.Vec3{X: mean.X + at.X, Y: mean.Y + at.Y, Z: mean.Z + at.Z}
	}
	middle, nearest := group[0], math.Inf(1)
	for _, tile := range group {
		at, _ := ground.Position(tile)
		n := float64(len(group))
		dx, dy, dz := at.X-mean.X/n, at.Y-mean.Y/n, at.Z-mean.Z/n
		if distance := dx*dx + dy*dy + dz*dz; distance < nearest {
			middle, nearest = tile, distance
		}
	}
	return middle
}
