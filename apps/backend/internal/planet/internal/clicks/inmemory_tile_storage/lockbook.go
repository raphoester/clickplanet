package inmemory_tile_storage

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

const noLock = uint32(0)

type lockbook struct {
	locks []clicks.LockID
	ids   map[clicks.LockID]uint32
	tiles map[uint32][]uint32
}

func newLockbook() *lockbook {
	return &lockbook{
		locks: []clicks.LockID{clicks.NoLock},
		ids:   map[clicks.LockID]uint32{clicks.NoLock: noLock},
		tiles: map[uint32][]uint32{},
	}
}

func (b *lockbook) intern(lock clicks.LockID) uint32 {
	if id, ok := b.ids[lock]; ok {
		return id
	}
	id := uint32(len(b.locks)) //nolint:gosec // one entry per lock since the boot.
	b.locks = append(b.locks, lock)
	b.ids[lock] = id
	return id
}

func (b *lockbook) mark(lock clicks.LockID, tile uint32) uint32 {
	id := b.intern(lock)
	if id != noLock {
		b.tiles[id] = append(b.tiles[id], tile)
	}
	return id
}

func (b *lockbook) idOf(lock clicks.LockID) (uint32, bool) {
	id, ok := b.ids[lock]
	return id, ok && id != noLock
}

func (b *lockbook) lockOf(id uint32) clicks.LockID {
	return b.locks[id]
}

func (b *lockbook) tilesOf(id uint32) []uint32 {
	return slices.Sorted(slices.Values(b.tiles[id]))
}

func (b *lockbook) drop(id uint32) {
	delete(b.tiles, id)
	delete(b.ids, b.locks[id])
}
