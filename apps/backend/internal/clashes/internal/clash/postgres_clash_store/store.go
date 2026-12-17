package postgres_clash_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

// OpeningBet reads the immutable bet before the join takes any seat locks.
func (s *Store) OpeningBet(ctx context.Context, id clash.ID) (string, clash.Bet, error) {
	var board string
	var bet clash.Bet
	err := s.db.On(ctx).QueryRowContext(ctx,
		"SELECT board, centre_tile_id, opening_bet FROM clashes WHERE clash_id = $1", uuid.UUID(id),
	).Scan(&board, &bet.Epicentre, &bet.Count)
	if errors.Is(err, sql.ErrNoRows) {
		return "", clash.Bet{}, fmt.Errorf("%w: %s", clash.ErrNotFound, id)
	}
	if err != nil {
		return "", clash.Bet{}, fmt.Errorf("failed to read the opening bet of clash %s: %w", id, err)
	}
	return board, bet, nil
}

func (s *Store) Clash(ctx context.Context, id clash.ID) (*clash.Clash, error) {
	q := s.db.On(ctx)
	var (
		snapshot                    clash.Snapshot
		organiser                   uuid.UUID
		province, centre, teamSize  int64
		round                       int64
		lockedAt, startsAt, endedAt sql.NullTime
		cancel                      sql.NullString
		ranking                     []string
		phase, game, kind           string
	)
	err := q.QueryRowContext(ctx, `
		SELECT version, organiser_id, board, province_id, centre_tile_id, team_size, game, phase, round, opened_at,
			locked_at, starts_at, ended_at, cancel_reason, stop_match, ranking, kind, opening_bet, fixed_buy_in
		FROM clashes WHERE clash_id = $1 FOR UPDATE
	`, uuid.UUID(id)).Scan(&snapshot.Version, &organiser, &snapshot.Board, &province, &centre, &teamSize, &game, &phase, &round,
		&snapshot.OpenedAt, &lockedAt, &startsAt, &endedAt, &cancel, &snapshot.StopMatch, pq.Array(&ranking), &kind,
		&snapshot.OpeningBet, &snapshot.FixedBuyIn)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", clash.ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read clash %s: %w", id, err)
	}
	snapshot.ID, snapshot.Organiser, snapshot.Phase = id, clash.AccountID(organiser), clash.Phase(phase)
	snapshot.Game, snapshot.Kind = clash.Game(game), clash.Kind(kind)
	snapshot.Province, snapshot.Centre, snapshot.TeamSize = uint32(province), clash.TileID(centre), uint32(teamSize) //nolint:gosec // checked by the table.
	snapshot.Round = uint32(round)                                                                                   //nolint:gosec // checked by the table.
	snapshot.LockedAt, snapshot.StartsAt, snapshot.EndedAt = timeOf(lockedAt), timeOf(startsAt), timeOf(endedAt)
	snapshot.Cancel = clash.CancelReason(cancel.String)
	for _, country := range ranking {
		snapshot.Ranking = append(snapshot.Ranking, clash.Country(country))
	}
	if err := s.readRows(ctx, &snapshot); err != nil {
		return nil, err
	}
	return clash.ClashOf(snapshot), nil
}

func (s *Store) readRows(ctx context.Context, snapshot *clash.Snapshot) error {
	q, id := s.db.On(ctx), uuid.UUID(snapshot.ID)
	if err := scanAll(ctx, q, `
		SELECT account_id, country_id, level, epicentre_tile_id, count, stake, ready, short, result_seen, COALESCE(network, '') FROM players
		WHERE clash_id = $1
		ORDER BY seat
	`, func(rows *sql.Rows) error {
		var (
			account          uuid.UUID
			player           clash.Player
			epicentre, count int64
			stake            []int64
		)
		if err := rows.Scan(&account, &player.Country, &player.Level, &epicentre, &count, pq.Array(&stake),
			&player.Ready, &player.Short, &player.ResultSeen, &player.Network); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		player.Stake = tilesOf(stake)
		player.Account, player.Bet = clash.AccountID(account), clash.Bet{Epicentre: clash.TileID(epicentre), Count: uint32(count)} //nolint:gosec // checked by the table.
		snapshot.Players = append(snapshot.Players, player)
		return nil
	}, id); err != nil {
		return err
	}
	if err := scanAll(ctx, q, `SELECT account_id FROM kicks WHERE clash_id = $1 ORDER BY account_id`,
		func(rows *sql.Rows) error {
			var account uuid.UUID
			if err := rows.Scan(&account); err != nil {
				return err //nolint:wrapcheck // wrapped by scanAll.
			}
			snapshot.Kicked = append(snapshot.Kicked, clash.AccountID(account))
			return nil
		}, id); err != nil {
		return err
	}
	if err := scanAll(ctx, q, `
		SELECT lock_id, account_id, round, tiles, locked, freed FROM bet_locks WHERE clash_id = $1 ORDER BY round, lock_id
	`, func(rows *sql.Rows) error {
		var (
			lock, account uuid.UUID
			round         int64
			tiles         []int64
			held          clash.BetLock
		)
		if err := rows.Scan(&lock, &account, &round, pq.Array(&tiles), &held.Locked, &held.Freed); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		held.Lock, held.Account, held.Round, held.Tiles = clash.LockID(lock), clash.AccountID(account), uint32(round), tilesOf(tiles) //nolint:gosec // checked by the table.
		snapshot.Locks = append(snapshot.Locks, held)
		return nil
	}, id); err != nil {
		return err
	}
	if err := scanAll(ctx, q, `SELECT account_id, tiles FROM awards WHERE clash_id = $1 ORDER BY cardinality(tiles) DESC, account_id`,
		func(rows *sql.Rows) error {
			var (
				account uuid.UUID
				tiles   []int64
			)
			if err := rows.Scan(&account, pq.Array(&tiles)); err != nil {
				return err //nolint:wrapcheck // wrapped by scanAll.
			}
			snapshot.Awards = append(snapshot.Awards, clash.Award{Account: clash.AccountID(account), Tiles: tilesOf(tiles)})
			return nil
		}, id); err != nil {
		return err
	}
	return scanAll(ctx, q, `
		SELECT from_account_id, to_account_id, tiles FROM gifts WHERE clash_id = $1 ORDER BY from_account_id, to_account_id
	`, func(rows *sql.Rows) error {
		var (
			from, to uuid.UUID
			tiles    int64
		)
		if err := rows.Scan(&from, &to, &tiles); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		snapshot.Gifts = append(snapshot.Gifts, clash.Gift{From: clash.AccountID(from), To: clash.AccountID(to), Tiles: uint32(tiles)}) //nolint:gosec // checked by the table.
		return nil
	}, id)
}

func (s *Store) Save(ctx context.Context, l *clash.Clash) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // wrapped inside.
		snapshot := l.Snapshot()
		q, id := s.db.On(ctx), uuid.UUID(snapshot.ID)
		ranking := make([]string, 0, len(snapshot.Ranking))
		for _, country := range snapshot.Ranking {
			ranking = append(ranking, string(country))
		}
		var cancel any
		if snapshot.Cancel != clash.NotCancelled {
			cancel = string(snapshot.Cancel)
		}
		if _, err := q.ExecContext(ctx, `
			INSERT INTO clashes (clash_id, version, organiser_id, board, province_id, centre_tile_id, team_size, phase, round,
				opened_at, locked_at, starts_at, ended_at, cancel_reason, stop_match, ranking, game, kind, opening_bet, fixed_buy_in)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
			ON CONFLICT (clash_id) DO UPDATE SET version = EXCLUDED.version, phase = EXCLUDED.phase, round = EXCLUDED.round,
				team_size = EXCLUDED.team_size, game = EXCLUDED.game,
				locked_at = EXCLUDED.locked_at, starts_at = EXCLUDED.starts_at, ended_at = EXCLUDED.ended_at,
				cancel_reason = EXCLUDED.cancel_reason, stop_match = EXCLUDED.stop_match, ranking = EXCLUDED.ranking
		`, id, snapshot.Version, uuid.UUID(snapshot.Organiser), snapshot.Board, snapshot.Province, snapshot.Centre,
			snapshot.TeamSize, string(snapshot.Phase), snapshot.Round, snapshot.OpenedAt, snapshot.LockedAt,
			snapshot.StartsAt, snapshot.EndedAt, cancel, snapshot.StopMatch, pq.Array(ranking), string(snapshot.Game), string(snapshot.Kind),
			snapshot.OpeningBet, snapshot.FixedBuyIn); err != nil {
			return fmt.Errorf("failed to keep clash %s: %w", snapshot.ID, err)
		}
		for _, table := range []string{"players", "kicks", "bet_locks", "awards", "gifts"} {
			if _, err := q.ExecContext(ctx, `DELETE FROM `+table+` WHERE clash_id = $1`, id); err != nil {
				return fmt.Errorf("failed to replace the %s of clash %s: %w", table, snapshot.ID, err)
			}
		}
		for seat, player := range snapshot.Players {
			if _, err := q.ExecContext(ctx, `
				INSERT INTO players (
					clash_id, account_id, seat, country_id, level, epicentre_tile_id, count, stake, ready, short, waiting,
					result_seen, network
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NULLIF($13, ''))
			`, id, uuid.UUID(player.Account), seat, string(player.Country), player.Level, player.Bet.Epicentre, player.Bet.Count,
				pq.Array(intsOf(player.Stake)), player.Ready, player.Short, !snapshot.Phase.Over(), player.ResultSeen, networkOf(snapshot.Phase, player.Network)); err != nil {
				return fmt.Errorf("failed to keep player %s of clash %s: %w", player.Account, snapshot.ID, err)
			}
		}
		for _, account := range snapshot.Kicked {
			if _, err := q.ExecContext(ctx, `INSERT INTO kicks (clash_id, account_id) VALUES ($1, $2)`,
				id, uuid.UUID(account)); err != nil {
				return fmt.Errorf("failed to keep a kick of clash %s: %w", snapshot.ID, err)
			}
		}
		for _, held := range snapshot.Locks {
			if _, err := q.ExecContext(ctx, `
				INSERT INTO bet_locks (lock_id, clash_id, account_id, round, tiles, locked, freed)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`, uuid.UUID(held.Lock), id, uuid.UUID(held.Account), held.Round, pq.Array(intsOf(held.Tiles)), held.Locked,
				held.Freed); err != nil {
				return fmt.Errorf("failed to keep lock %s of clash %s: %w", held.Lock, snapshot.ID, err)
			}
		}
		for _, award := range snapshot.Awards {
			if _, err := q.ExecContext(ctx, `INSERT INTO awards (clash_id, account_id, tiles) VALUES ($1, $2, $3)`,
				id, uuid.UUID(award.Account), pq.Array(intsOf(award.Tiles))); err != nil {
				return fmt.Errorf("failed to keep an award of clash %s: %w", snapshot.ID, err)
			}
		}
		for _, gift := range snapshot.Gifts {
			if _, err := q.ExecContext(ctx, `
				INSERT INTO gifts (clash_id, from_account_id, to_account_id, tiles) VALUES ($1, $2, $3, $4)
			`, id, uuid.UUID(gift.From), uuid.UUID(gift.To), gift.Tiles); err != nil {
				return fmt.Errorf("failed to keep a gift of clash %s: %w", snapshot.ID, err)
			}
		}
		return nil
	})
}

func (s *Store) Waiting(ctx context.Context, account clash.AccountID) (clash.ID, bool, error) {
	var id uuid.UUID
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT clash_id FROM players WHERE account_id = $1 AND waiting`,
		uuid.UUID(account)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return clash.ID{}, false, nil
	}
	if err != nil {
		return clash.ID{}, false, fmt.Errorf("failed to read the clash account %s waits in: %w", account, err)
	}
	return clash.ID(id), true, nil
}

// In id order: two calls that each lock two clashes never wait on each other.
func (s *Store) Hold(ctx context.Context, ids ...clash.ID) error {
	values := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		values = append(values, uuid.UUID(id))
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		SELECT clash_id FROM clashes WHERE clash_id = ANY($1) ORDER BY clash_id FOR UPDATE
	`, pq.Array(values)); err != nil {
		return fmt.Errorf("failed to lock clashes %v: %w", ids, err)
	}
	return nil
}

func (s *Store) Serialize(ctx context.Context, account clash.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		account.String()); err != nil {
		return fmt.Errorf("failed to hold account %s's turn: %w", account, err)
	}
	return nil
}

func (s *Store) Driven(ctx context.Context, openBefore time.Time) ([]clash.Moving, error) {
	var moving []clash.Moving
	err := scanAll(ctx, s.db.On(ctx), `
		SELECT clash_id, phase FROM clashes
		WHERE phase IN ('locking', 'reopening', 'locked', 'playing', 'settling', 'cancelling')
		   OR (phase = 'open' AND kind = 'real' AND opened_at <= $1)
		ORDER BY opened_at
	`, func(rows *sql.Rows) error {
		var id uuid.UUID
		var phase string
		if err := rows.Scan(&id, &phase); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		moving = append(moving, clash.Moving{Clash: clash.ID(id), Phase: clash.Phase(phase)})
		return nil
	}, openBefore)
	return moving, err
}

func (s *Store) Cancellable(ctx context.Context, kinds []clash.Kind) ([]clash.ID, error) {
	names := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		names = append(names, string(kind))
	}
	return s.ids(ctx, `
		SELECT clash_id FROM clashes
		WHERE phase IN ('open', 'locking', 'reopening', 'locked', 'playing') AND kind::text = ANY($1)
		ORDER BY opened_at
	`, pq.Array(names))
}

func (s *Store) ids(ctx context.Context, query string, args ...any) ([]clash.ID, error) {
	var ids []clash.ID
	err := scanAll(ctx, s.db.On(ctx), query, func(rows *sql.Rows) error {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		ids = append(ids, clash.ID(id))
		return nil
	}, args...)
	return ids, err
}

func (s *Store) Allowance(ctx context.Context, account clash.AccountID, now time.Time) (clash.Allowance, error) {
	start, end := clash.GameDay(now)
	var organised, joined int64
	if err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT count(*) FILTER (WHERE l.organiser_id = $1), count(*) FILTER (WHERE l.organiser_id <> $1)
		FROM players p JOIN clashes l USING (clash_id)
		WHERE p.account_id = $1 AND l.locked_at >= $2 AND l.locked_at < $3 AND l.phase <> 'cancelled'
	`, uuid.UUID(account), start, end).Scan(&organised, &joined); err != nil {
		return clash.Allowance{}, fmt.Errorf("failed to count account %s's clashes of the day: %w", account, err)
	}
	return clash.Allowance{Organised: uint32(organised), Joined: uint32(joined)}, nil //nolint:gosec // a few clashes.
}

func scanAll(ctx context.Context, q cppg.Querier, query string, scan func(rows *sql.Rows) error, args ...any) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to read the clashes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("failed to read a clash's row: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the clashes: %w", err)
	}
	return nil
}

func timeOf(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	at := t.Time.UTC()
	return &at
}

func tilesOf(values []int64) []clash.TileID {
	tiles := make([]clash.TileID, 0, len(values))
	for _, value := range values {
		tiles = append(tiles, clash.TileID(value)) //nolint:gosec // tile ids.
	}
	return tiles
}

func intsOf(tiles []clash.TileID) []int64 {
	values := make([]int64, 0, len(tiles))
	for _, tile := range tiles {
		values = append(values, int64(tile))
	}
	return values
}

func networkOf(phase clash.Phase, network clash.Network) string {
	if phase.Over() {
		return ""
	}
	return string(network)
}
