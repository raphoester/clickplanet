package recent_history_query

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

func (q *PostgresQuery) world(ctx context.Context, p *pace, world clicks.Stage) (clicks.DenseBatch, error) {
	if q.tiles.Stage().Map != clicks.World {
		return q.keptWorld(ctx, p, world)
	}
	now, err := q.tiles.StateBatchDense(1, math.MaxUint32)
	if err != nil {
		return clicks.DenseBatch{}, fmt.Errorf("failed to read the map: %w", err)
	}
	if q.tiles.Stage() != world {
		return clicks.DenseBatch{}, ErrUnavailable
	}
	return now, nil
}

func (q *PostgresQuery) keptWorld(ctx context.Context, p *pace, world clicks.Stage) (clicks.DenseBatch, error) {
	batch := clicks.DenseBatch{Start: 1, Board: world.Board, Codes: []string{""}}
	codes := map[string]uint16{"": 0}
	for {
		before := len(batch.Tiles)
		if err := q.tilesPage(ctx, &batch, codes); err != nil {
			return clicks.DenseBatch{}, err
		}
		if err := p.yield(ctx); err != nil {
			return clicks.DenseBatch{}, err
		}
		if len(batch.Tiles) == before {
			return batch, nil
		}
	}
}

func (q *PostgresQuery) tilesPage(ctx context.Context, batch *clicks.DenseBatch, codes map[string]uint16) error {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT id, country FROM tiles WHERE map = 'world' AND board = $1 AND id > $2 ORDER BY id LIMIT 1024
	`, batch.Board, len(batch.Tiles)/2)
	if err != nil {
		return fmt.Errorf("failed to read the stored world: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var tile int
		var country string
		if err := rows.Scan(&tile, &country); err != nil {
			return fmt.Errorf("failed to scan a stored tile: %w", err)
		}
		code, ok := codes[country]
		if !ok {
			code = uint16(len(batch.Codes))
			batch.Codes = append(batch.Codes, country)
			codes[country] = code
		}
		batch.Tiles = append(batch.Tiles, make([]byte, 2*tile-len(batch.Tiles))...)
		binary.LittleEndian.PutUint16(batch.Tiles[2*(tile-1):], code)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read stored tiles: %w", err)
	}
	return nil
}
