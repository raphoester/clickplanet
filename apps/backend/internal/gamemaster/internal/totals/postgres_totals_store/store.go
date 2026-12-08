package postgres_totals_store

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

// Store keeps each sealed season's totals beside the seasons, as planet answered them.
type Store struct {
	db cppg.Conn
}

func (s *Store) Kept(ctx context.Context) ([]season.Number, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT season FROM season_totals ORDER BY season`)
	if err != nil {
		return nil, fmt.Errorf("failed to read the seasons whose totals are kept: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var kept []season.Number
	for rows.Next() {
		var number int64
		if err := rows.Scan(&number); err != nil {
			return nil, fmt.Errorf("failed to read a season whose totals are kept: %w", err)
		}
		kept = append(kept, season.Number(number)) //nolint:gosec // seasons.number fits.
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the seasons whose totals are kept: %w", err)
	}
	return kept, nil
}

// Keep records a season's totals once: the first kept stay.
func (s *Store) Keep(ctx context.Context, number season.Number, totals *planetv1.LedgerTotals) error {
	encoded, err := protojson.Marshal(totals)
	if err != nil {
		return fmt.Errorf("failed to encode the totals of season %d: %w", number, err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx,
		`INSERT INTO season_totals (season, totals) VALUES ($1, $2) ON CONFLICT (season) DO NOTHING`,
		int64(number), encoded,
	); err != nil {
		return fmt.Errorf("failed to keep the totals of season %d: %w", number, err)
	}
	return nil
}
