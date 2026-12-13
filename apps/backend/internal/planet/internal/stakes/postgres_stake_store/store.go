package postgres_stake_store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store { return &Store{db: db} }

type Store struct{ db cppg.Conn }

var _ stakes.Store = (*Store)(nil)

var states = map[stakes.State]string{
	stakes.Open: "open", stakes.Released: "released", stakes.Settled: "settled", stakes.Voided: "voided",
}

func stateOf(kept string) (stakes.State, error) {
	for state, name := range states {
		if name == kept {
			return state, nil
		}
	}
	return 0, fmt.Errorf("%w: state %q", stakes.ErrInvalid, kept)
}

func (s *Store) Stake(ctx context.Context, id stakes.ID) (stakes.Stake, bool, error) {
	kept, err := s.read(ctx, `WHERE id = $1`, uuid.UUID(id))
	if err != nil || len(kept) == 0 {
		return stakes.Stake{}, false, err
	}
	return kept[0], true, nil
}

func (s *Store) Open(ctx context.Context) ([]stakes.Stake, error) {
	return s.read(ctx, `WHERE state = 'open'`)
}

func (s *Store) read(ctx context.Context, where string, args ...any) ([]stakes.Stake, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT s.id, s.state::text, s.winner, s.moved, s.changed_at, b.account, b.epicentre, b.tiles
		FROM (SELECT * FROM stakes `+where+`) s
		LEFT JOIN stake_bets b ON b.stake = s.id
		ORDER BY s.id, b.account
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to read stakes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var snapshots []stakes.Snapshot
	for rows.Next() {
		var (
			id, account uuid.NullUUID
			state       string
			winner      string
			moved       int
			changedAt   time.Time
			epicentre   *int64
			tiles       pq.Int64Array
		)
		if err := rows.Scan(&id, &state, &winner, &moved, &changedAt, &account, &epicentre, &tiles); err != nil {
			return nil, fmt.Errorf("failed to read a stake: %w", err)
		}
		if len(snapshots) == 0 || snapshots[len(snapshots)-1].ID != stakes.ID(id.UUID) {
			kept, err := stateOf(state)
			if err != nil {
				return nil, err
			}
			snapshots = append(snapshots, stakes.Snapshot{
				ID: stakes.ID(id.UUID), State: kept, Winner: winner, Moved: moved, ChangedAt: changedAt.UTC(),
			})
		}
		if !account.Valid || epicentre == nil {
			continue
		}
		bet := stakes.Bet{Account: stakes.AccountID(account.UUID), Epicentre: uint32(*epicentre), Tiles: make([]uint32, len(tiles))} //nolint:gosec // a tile id.
		for i, tile := range tiles {
			bet.Tiles[i] = uint32(tile) //nolint:gosec // a tile id.
		}
		last := &snapshots[len(snapshots)-1]
		last.Bets = append(last.Bets, bet)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read stakes: %w", err)
	}

	kept := make([]stakes.Stake, len(snapshots))
	for i, snapshot := range snapshots {
		stake, err := snapshot.Restore()
		if err != nil {
			return nil, err //nolint:wrapcheck // the snapshot names it.
		}
		kept[i] = stake
	}
	return kept, nil
}

func (s *Store) Save(ctx context.Context, kept ...stakes.Stake) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		for _, stake := range kept {
			if err := s.save(ctx, stake.TakeSnapshot()); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) save(ctx context.Context, stake stakes.Snapshot) error {
	tx := s.db.On(ctx)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO stakes (id, state, winner, moved, changed_at) VALUES ($1, $2::stake_state, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET state = EXCLUDED.state, winner = EXCLUDED.winner, moved = EXCLUDED.moved,
			changed_at = EXCLUDED.changed_at
	`, uuid.UUID(stake.ID), states[stake.State], stake.Winner, stake.Moved, stake.ChangedAt.UTC()); err != nil {
		return fmt.Errorf("failed to keep stake %s: %w", stake.ID, err)
	}
	for _, bet := range stake.Bets {
		tiles := make(pq.Int64Array, len(bet.Tiles))
		for i, tile := range bet.Tiles {
			tiles[i] = int64(tile)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stake_bets (stake, account, epicentre, tiles) VALUES ($1, $2, $3, $4)
			ON CONFLICT (stake, account) DO UPDATE SET epicentre = EXCLUDED.epicentre, tiles = EXCLUDED.tiles
		`, uuid.UUID(stake.ID), uuid.UUID(bet.Account), int64(bet.Epicentre), tiles); err != nil {
			return fmt.Errorf("failed to keep a bet of stake %s: %w", stake.ID, err)
		}
	}
	return nil
}
