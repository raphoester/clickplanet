package inmemory_tile_storage

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

const noStake = uint32(0)

type stakebook struct {
	stakes []clicks.StakeID
	ids    map[clicks.StakeID]uint32
	tiles  map[uint32][]uint32
}

func newStakebook() *stakebook {
	return &stakebook{
		stakes: []clicks.StakeID{clicks.NoStake},
		ids:    map[clicks.StakeID]uint32{clicks.NoStake: noStake},
		tiles:  map[uint32][]uint32{},
	}
}

func (b *stakebook) intern(stake clicks.StakeID) uint32 {
	if id, ok := b.ids[stake]; ok {
		return id
	}
	id := uint32(len(b.stakes)) //nolint:gosec // one entry per stake since the boot.
	b.stakes = append(b.stakes, stake)
	b.ids[stake] = id
	return id
}

func (b *stakebook) mark(stake clicks.StakeID, tile uint32) uint32 {
	id := b.intern(stake)
	if id != noStake {
		b.tiles[id] = append(b.tiles[id], tile)
	}
	return id
}

func (b *stakebook) idOf(stake clicks.StakeID) (uint32, bool) {
	id, ok := b.ids[stake]
	return id, ok && id != noStake
}

func (b *stakebook) stakeOf(id uint32) clicks.StakeID {
	return b.stakes[id]
}

func (b *stakebook) tilesOf(id uint32) []uint32 {
	return slices.Sorted(slices.Values(b.tiles[id]))
}

func (b *stakebook) drop(id uint32) {
	delete(b.tiles, id)
	delete(b.ids, b.stakes[id])
}
