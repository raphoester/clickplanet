//go:build testing

package rooms

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"
	"sync"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
)

var ErrStoreDown = errors.New("the store is down")

// MemoryStore keeps the rooms as the postgres store does: each keep's tiles over the ones before.
type MemoryStore struct {
	mu     sync.Mutex
	kept   map[match.ID]match.Kept
	guests map[match.ID][]Guest
	down   bool
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{kept: map[match.ID]match.Kept{}, guests: map[match.ID][]Guest{}}
}

func (s *MemoryStore) Kept(context.Context) ([]match.Kept, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := slices.Collect(maps.Values(s.kept))
	slices.SortFunc(all, func(a, b match.Kept) int { return bytes.Compare(a.ID[:], b.ID[:]) })
	return all, nil
}

func (s *MemoryStore) Guests(context.Context) (map[match.ID][]Guest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.guests), nil
}

func (s *MemoryStore) Keep(_ context.Context, batch Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.down {
		return ErrStoreDown
	}
	for i := range batch.Kept {
		kept := batch.Kept[i]
		// A tile's seat, as the rows hold it: cleared for a tile a bomb blanked.
		const cleared = -1
		seats := map[ground.Tile]int{}
		for _, before := range []*match.Kept{new(s.kept[kept.ID]), &kept} {
			for _, hold := range before.Holds {
				seats[hold.Tile] = hold.Seat
			}
			for _, tile := range before.Cleared {
				seats[tile] = cleared
			}
		}
		kept.Holds, kept.Cleared = nil, nil
		for _, tile := range slices.Sorted(maps.Keys(seats)) {
			if seats[tile] == cleared {
				kept.Cleared = append(kept.Cleared, tile)
				continue
			}
			kept.Holds = append(kept.Holds, match.Hold{Tile: tile, Seat: seats[tile]})
		}
		s.kept[kept.ID] = kept
	}
	for _, id := range batch.Gone {
		delete(s.kept, id)
	}
	maps.Copy(s.guests, batch.Guests)
	for room := range s.guests {
		if !slices.ContainsFunc(slices.Collect(maps.Values(s.kept)), func(k match.Kept) bool { return k.Room == room }) {
			delete(s.guests, room)
		}
	}
	return nil
}

func (s *MemoryStore) Fail() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down = true
}

func (s *MemoryStore) Heal() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down = false
}

// Give hands the seat of the room's match charges, as if it looted them.
func (r *Rooms) Give(id match.ID, seat int, charges match.Charges) {
	found, err := r.room(id)
	if err != nil {
		panic(err)
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	found.match.Give(seat, charges)
}

// PutBox lays a box on tile of the room's match.
func (r *Rooms) PutBox(id match.ID, tile ground.Tile) {
	found, err := r.room(id)
	if err != nil {
		panic(err)
	}
	found.mu.Lock()
	defer found.mu.Unlock()
	found.match.PutBox(tile)
}
