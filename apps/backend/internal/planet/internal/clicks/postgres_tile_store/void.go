package postgres_tile_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

func (s *Store) LoadVoid(ctx context.Context, played clicks.MapID) ([]byte, error) {
	var data []byte
	err := s.db.On(ctx).QueryRowContext(ctx, "SELECT state FROM world_void WHERE map = $1", string(played)).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read world Void: %w", err)
	}
	return data, nil
}

func (s *Store) SaveVoid(ctx context.Context, played clicks.Stage, data []byte) error {
	_, err := s.db.On(ctx).ExecContext(ctx, `
  INSERT INTO world_void (map,board,state) VALUES ($1,$2,$3)
  ON CONFLICT (map) DO UPDATE SET board=EXCLUDED.board, state=EXCLUDED.state
 `, string(played.Map), played.Board, data)
	if err != nil {
		return fmt.Errorf("save world Void: %w", err)
	}
	return nil
}
