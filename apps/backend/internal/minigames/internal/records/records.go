package records

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Kind string

const Planes Kind = "planes"

type Record struct {
	Match     minigame.MatchID
	Kind      Kind
	Province  minigame.Province
	Seed      uint64
	StartedAt time.Time
	EndedAt   time.Time
	Ranking   minigame.Ranking
}

func NewPostgresStore(db cppg.Conn) *PostgresStore {
	return &PostgresStore{db: db}
}

type PostgresStore struct {
	db cppg.Conn
}

func (s *PostgresStore) Record(ctx context.Context, record Record) error {
	places := make([]int, len(record.Ranking))
	countries := make([]string, len(record.Ranking))
	tiles := make([]int, len(record.Ranking))
	kills := make([]int, len(record.Ranking))
	deaths := make([]int, len(record.Ranking))
	forfeited := make([]bool, len(record.Ranking))
	for k, standing := range record.Ranking {
		places[k], countries[k] = k+1, string(standing.Country)
		tiles[k], kills[k], deaths[k], forfeited[k] = standing.Tiles, standing.Kills, standing.Deaths, standing.Forfeited
	}
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // wrapped inside.
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO matches (match_id, minigame, board, province_id, seed, started_at, ended_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (match_id) DO NOTHING
		`, uuid.UUID(record.Match), string(record.Kind), record.Province.Board, int(record.Province.ID),
			int64(record.Seed), record.StartedAt, record.EndedAt); err != nil { //nolint:gosec // the seed's bits, kept as they are.
			return fmt.Errorf("failed to record match %s: %w", record.Match, err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO standings (match_id, place, country_id, tiles, kills, deaths, forfeited)
			SELECT $1, place, country_id, tiles, kills, deaths, forfeited
			FROM unnest($2::smallint[], $3::text[], $4::integer[], $5::integer[], $6::integer[], $7::boolean[])
				AS given(place, country_id, tiles, kills, deaths, forfeited)
			ON CONFLICT (match_id, place) DO NOTHING
		`, uuid.UUID(record.Match), pq.Array(places), pq.Array(countries), pq.Array(tiles), pq.Array(kills),
			pq.Array(deaths), pq.Array(forfeited)); err != nil {
			return fmt.Errorf("failed to record the standings of match %s: %w", record.Match, err)
		}
		return nil
	})
}

func (s *PostgresStore) Ranking(ctx context.Context, match minigame.MatchID) (minigame.Ranking, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT country_id, tiles, kills, deaths, forfeited FROM standings WHERE match_id = $1 ORDER BY place
	`, uuid.UUID(match))
	if err != nil {
		return nil, fmt.Errorf("failed to read the standings of match %s: %w", match, err)
	}
	defer func() { _ = rows.Close() }()
	var ranking minigame.Ranking
	for rows.Next() {
		var standing minigame.Standing
		if err := rows.Scan(&standing.Country, &standing.Tiles, &standing.Kills, &standing.Deaths, &standing.Forfeited); err != nil {
			return nil, fmt.Errorf("failed to read a standing of match %s: %w", match, err)
		}
		ranking = append(ranking, standing)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the standings of match %s: %w", match, err)
	}
	return ranking, nil
}
