package inmemory_tile_storage

import (
	"encoding/binary"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
)

// Every tile's owner, shields and holder, the codes they are written in, and the tiles and shields of each country.
type board struct {
	tiles    []tileState
	occupied map[uint32]organism.Tissue
	codes    *codebook
	holders  *holderbook
	locks    *lockbook
	held     []uint32
	shielded []uint32
	dirty    dirtySet
}

func newBoard(last uint32) *board {
	return &board{
		tiles:   make([]tileState, int(last)+1),
		codes:   newCodebook(),
		holders: newHolderbook(),
		locks:   newLockbook(),
		dirty:   newDirtySet(int(last) + 1),
	}
}

func (b *board) last() uint32 {
	return uint32(len(b.tiles) - 1) //nolint:gosec // sized from a uint32.
}

func (b *board) intern(country string) (uint16, error) {
	return b.codes.intern(country)
}

func (b *board) codeOf(country string) (uint16, bool) {
	return b.codes.idOf(country)
}

func (b *board) nameOf(code uint16) string {
	return b.codes.nameOf(code)
}

func (b *board) countries() int {
	return b.codes.countries()
}

func (b *board) markDirty(tile uint32) {
	b.dirty.mark(tile)
}

func (b *board) ownerOf(tile uint32) string {
	return b.codes.nameOf(b.tiles[tile].owner)
}

func (b *board) shieldsOn(tile uint32) int {
	return int(b.tiles[tile].shields)
}

func (b *board) tile(id uint32) clicks.TileSnapshot {
	state := b.tiles[id]
	return clicks.TileSnapshot{
		ID: id, Owner: b.codes.nameOf(state.owner), Shields: int(state.shields), Holder: b.holders.accountOf(state.holder),
		Lock: b.locks.lockOf(state.lock),
	}
}

func (b *board) covered(tile uint32) bool {
	_, ok := b.occupied[tile]
	return ok
}

func (b *board) locked(tile uint32) bool {
	return b.tiles[tile].lock != noLock || b.covered(tile)
}

func (b *board) put(tile uint32, state tileState) (from uint16) {
	before := b.tiles[tile]
	from = before.owner
	if from != unownedCode {
		b.held[from]--
		b.shielded[from] -= uint32(before.shields)
	}
	b.count(state)

	b.tiles[tile] = state
	b.dirty.mark(tile)

	return from
}

func (b *board) release(tile uint32) {
	b.tiles[tile].holder = noHolder
	b.dirty.mark(tile)
}

// A stored tile put back at boot: nothing to flush.
func (b *board) restore(tile uint32, state tileState) {
	b.tiles[tile] = state
	b.count(state)
}

func (b *board) raise(tile uint32) int {
	b.tiles[tile].shields++
	b.shielded[b.tiles[tile].owner]++
	b.dirty.mark(tile)
	return int(b.tiles[tile].shields)
}

func (b *board) strike(tile uint32) int {
	b.tiles[tile].shields--
	b.shielded[b.tiles[tile].owner]--
	b.dirty.mark(tile)
	return int(b.tiles[tile].shields)
}

func (b *board) heldBy(country string) uint32 {
	id, ok := b.codeOf(country)
	if !ok || id == unownedCode || int(id) >= len(b.held) {
		return 0
	}
	return b.held[id]
}

func (b *board) counts() []clicks.FlagTiles {
	var counts []clicks.FlagTiles
	for code, tiles := range b.held {
		if code != int(unownedCode) && tiles > 0 {
			counts = append(counts, clicks.FlagTiles{Flag: b.codes.nameOf(uint16(code)), Tiles: tiles}) //nolint:gosec // an index of the code table.
		}
	}
	return counts
}

func (b *board) countOf(code uint16) clicks.FlagTiles {
	count := clicks.FlagTiles{Flag: b.codes.nameOf(code)}
	if int(code) < len(b.held) {
		count.Tiles = b.held[code]
	}
	return count
}

func (b *board) batch(start, end uint32) clicks.DenseBatch {
	tiles := make([]byte, 0, (uint64(end-start)+1)*2)
	var shields []clicks.TileShields
	for i, state := range b.tiles[start : uint64(end)+1] {
		tiles = binary.LittleEndian.AppendUint16(tiles, state.owner)
		if state.shields > 0 {
			tile := start + uint32(i) //nolint:gosec // tile <= end, which is a uint32.
			shields = append(shields, clicks.TileShields{Tile: tile, Shields: int(state.shields)})
		}
	}

	return clicks.DenseBatch{Start: start, Codes: b.codes.all(), Tiles: tiles, Shields: shields}
}

func (b *board) drainDirty() []Tile {
	var tiles []Tile
	b.dirty.drain(func(tile uint32) {
		state := b.tiles[tile]
		tiles = append(tiles, Tile{
			ID: tile, Owner: b.codes.nameOf(state.owner), Shields: int(state.shields), Holder: b.holders.accountOf(state.holder),
			Lock: b.locks.lockOf(state.lock),
		})
	})
	return tiles
}

func (b *board) shieldCounts() []clicks.FlagShields {
	var counts []clicks.FlagShields
	for code, shields := range b.shielded {
		if code != int(unownedCode) && shields > 0 {
			counts = append(counts, clicks.FlagShields{Flag: b.codes.nameOf(uint16(code)), Shields: shields}) //nolint:gosec // an index of the code table.
		}
	}
	return counts
}

func (b *board) count(state tileState) {
	if state.owner == unownedCode {
		return
	}
	if int(state.owner) >= len(b.held) {
		b.held = append(b.held, make([]uint32, int(state.owner)+1-len(b.held))...)
		b.shielded = append(b.shielded, make([]uint32, int(state.owner)+1-len(b.shielded))...)
	}
	b.held[state.owner]++
	b.shielded[state.owner] += uint32(state.shields)
}
