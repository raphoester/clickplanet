package postgres_replay_store

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

// Store keeps where each part's snapshot is, beside the seasons.
type Store struct {
	db cppg.Conn
}

func (s *Store) Built(ctx context.Context) ([]replays.Part, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT season, part = 'finale' FROM season_replays`)
	if err != nil {
		return nil, fmt.Errorf("failed to read the replays built: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var built []replays.Part
	for rows.Next() {
		var (
			number int64
			finale bool
		)
		if err := rows.Scan(&number, &finale); err != nil {
			return nil, fmt.Errorf("failed to read a replay built: %w", err)
		}
		built = append(built, replays.Part{Season: season.Number(number), Finale: finale}) //nolint:gosec // seasons.number fits.
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the replays built: %w", err)
	}
	return built, nil
}

// Keep records a part's snapshot once: the first kept stays.
func (s *Store) Keep(ctx context.Context, part replays.Part, key replays.Key) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO season_replays (season, part, object_key)
		VALUES ($1, CASE WHEN $2 THEN 'finale' ELSE 'season' END::replay_part, $3)
		ON CONFLICT (season, part) DO NOTHING
	`, int64(part.Season), part.Finale, string(key)); err != nil {
		return fmt.Errorf("failed to keep the replay of season %d (finale %t): %w", part.Season, part.Finale, err)
	}
	return nil
}
