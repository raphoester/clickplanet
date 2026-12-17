package recent_history_query

import (
	"context"
	"encoding/binary"
	"iter"
	"maps"
	"math"
	"slices"

	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/planetmessage"
)

func frames(ctx context.Context, p *pace, recent ledger.Recent, rewind *ledger.Rewind, now clicks.DenseBatch, covering []eras.Era) (*planetv1.MapHistory, error) {
	opening, err := whole(ctx, p, rewind.Opening(now))
	if err != nil {
		return nil, err
	}
	hits := rewind.Hits()
	history := &planetv1.MapHistory{
		Eras: planetmessage.Eras(covering),
		Hits: make([]*planetv1.TileHits, 0, len(hits)),
	}
	tiles := slices.Sorted(maps.Keys(hits))
	if err := p.yield(ctx); err != nil {
		return nil, err
	}
	for group := range slices.Chunk(tiles, 4096) {
		for _, tile := range group {
			history.Hits = append(history.Hits, &planetv1.TileHits{Tile: tile, Hits: hits[tile], Era: uint32(len(covering) - 1)})
		}
		if err := p.yield(ctx); err != nil {
			return nil, err
		}
	}
	history.Frames = append(history.Frames, &planetv1.MapFrame{At: timestamppb.New(recent.Since), Whole: opening})
	previous := recent.Since
	for frame := range rewind.Changes() {
		if err := p.yield(ctx); err != nil {
			return nil, err
		}
		history.Frames = append(history.Frames, planetmessage.MapFrame(frame, previous))
		previous = frame.At
	}
	return history, p.yield(ctx)
}

func whole(ctx context.Context, p *pace, opening iter.Seq2[uint32, string]) (*planetv1.WholeMap, error) {
	const batch = 16384
	held := map[string]uint16{}
	first, last := uint32(math.MaxUint32), uint32(0)
	count := 0
	for tile, country := range opening {
		if country != "" {
			held[country] = 0
			first, last = min(first, tile), max(last, tile)
		}
		count++
		if count%batch == 0 {
			if err := p.yield(ctx); err != nil {
				return nil, err
			}
		}
	}
	codes := append([]string{""}, slices.Sorted(maps.Keys(held))...)
	if len(held) == 0 {
		return &planetv1.WholeMap{Codes: codes}, nil
	}
	for i, code := range codes[1:] {
		held[code] = uint16(i + 1)
	}
	tiles := make([]byte, 2*(last-first+1))
	for tile, country := range opening {
		if country != "" {
			binary.LittleEndian.PutUint16(tiles[2*(tile-first):], held[country])
		}
		count++
		if count%batch == 0 {
			if err := p.yield(ctx); err != nil {
				return nil, err
			}
		}
	}
	return &planetv1.WholeMap{StartTileId: first, Codes: codes, Tiles: tiles}, p.yield(ctx)
}
