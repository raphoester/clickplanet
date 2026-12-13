package postgres_lobby_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

// A lobby across six tables: written whole at each save, its rows replaced.
type Store struct {
	db cppg.Conn
}

// Lobby reads the lobby and locks its row until the transaction ends.
func (s *Store) Lobby(ctx context.Context, id lobby.ID) (*lobby.Lobby, error) {
	q := s.db.On(ctx)
	var (
		snapshot                    lobby.Snapshot
		organiser                   uuid.UUID
		province, centre, teamSize  int64
		round                       int64
		lockedAt, startsAt, endedAt sql.NullTime
		cancel                      sql.NullString
		ranking                     []string
		phase                       string
	)
	err := q.QueryRowContext(ctx, `
		SELECT version, organiser_id, board, province_id, centre_tile_id, team_size, phase, round, opened_at, locked_at,
			starts_at, ended_at, cancel_reason, ranking
		FROM lobbies WHERE lobby_id = $1 FOR UPDATE
	`, uuid.UUID(id)).Scan(&snapshot.Version, &organiser, &snapshot.Board, &province, &centre, &teamSize, &phase, &round,
		&snapshot.OpenedAt, &lockedAt, &startsAt, &endedAt, &cancel, pq.Array(&ranking))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", lobby.ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read lobby %s: %w", id, err)
	}
	snapshot.ID, snapshot.Organiser, snapshot.Phase = id, lobby.AccountID(organiser), lobby.Phase(phase)
	snapshot.Province, snapshot.Centre, snapshot.TeamSize = uint32(province), lobby.TileID(centre), uint32(teamSize) //nolint:gosec // checked by the table.
	snapshot.Round = uint32(round)                                                                                   //nolint:gosec // checked by the table.
	snapshot.LockedAt, snapshot.StartsAt, snapshot.EndedAt = timeOf(lockedAt), timeOf(startsAt), timeOf(endedAt)
	snapshot.Cancel = lobby.CancelReason(cancel.String)
	for _, country := range ranking {
		snapshot.Ranking = append(snapshot.Ranking, lobby.Country(country))
	}
	if err := s.readRows(ctx, &snapshot); err != nil {
		return nil, err
	}
	return lobby.LobbyOf(snapshot), nil
}

func (s *Store) readRows(ctx context.Context, snapshot *lobby.Snapshot) error {
	q, id := s.db.On(ctx), uuid.UUID(snapshot.ID)
	if err := scanAll(ctx, q, `
		SELECT account_id, country_id, epicentre_tile_id, count, ready, short FROM players WHERE lobby_id = $1 ORDER BY seat
	`, func(rows *sql.Rows) error {
		var (
			account          uuid.UUID
			player           lobby.Player
			epicentre, count int64
		)
		if err := rows.Scan(&account, &player.Country, &epicentre, &count, &player.Ready, &player.Short); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		player.Account, player.Bet = lobby.AccountID(account), lobby.Bet{Epicentre: lobby.TileID(epicentre), Count: uint32(count)} //nolint:gosec // checked by the table.
		snapshot.Players = append(snapshot.Players, player)
		return nil
	}, id); err != nil {
		return err
	}
	if err := scanAll(ctx, q, `SELECT account_id FROM kicks WHERE lobby_id = $1 ORDER BY account_id`,
		func(rows *sql.Rows) error {
			var account uuid.UUID
			if err := rows.Scan(&account); err != nil {
				return err //nolint:wrapcheck // wrapped by scanAll.
			}
			snapshot.Kicked = append(snapshot.Kicked, lobby.AccountID(account))
			return nil
		}, id); err != nil {
		return err
	}
	if err := scanAll(ctx, q, `
		SELECT lock_id, account_id, round, tiles, locked, freed FROM bet_locks WHERE lobby_id = $1 ORDER BY round, lock_id
	`, func(rows *sql.Rows) error {
		var (
			lock, account uuid.UUID
			round         int64
			tiles         []int64
			held          lobby.BetLock
		)
		if err := rows.Scan(&lock, &account, &round, pq.Array(&tiles), &held.Locked, &held.Freed); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		held.Lock, held.Account, held.Round, held.Tiles = lobby.LockID(lock), lobby.AccountID(account), uint32(round), tilesOf(tiles) //nolint:gosec // checked by the table.
		snapshot.Locks = append(snapshot.Locks, held)
		return nil
	}, id); err != nil {
		return err
	}
	if err := scanAll(ctx, q, `SELECT account_id, tiles FROM awards WHERE lobby_id = $1 ORDER BY cardinality(tiles) DESC, account_id`,
		func(rows *sql.Rows) error {
			var (
				account uuid.UUID
				tiles   []int64
			)
			if err := rows.Scan(&account, pq.Array(&tiles)); err != nil {
				return err //nolint:wrapcheck // wrapped by scanAll.
			}
			snapshot.Awards = append(snapshot.Awards, lobby.Award{Account: lobby.AccountID(account), Tiles: tilesOf(tiles)})
			return nil
		}, id); err != nil {
		return err
	}
	return scanAll(ctx, q, `
		SELECT from_account_id, to_account_id, tiles FROM gifts WHERE lobby_id = $1 ORDER BY from_account_id, to_account_id
	`, func(rows *sql.Rows) error {
		var (
			from, to uuid.UUID
			tiles    int64
		)
		if err := rows.Scan(&from, &to, &tiles); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		snapshot.Gifts = append(snapshot.Gifts, lobby.Gift{From: lobby.AccountID(from), To: lobby.AccountID(to), Tiles: uint32(tiles)}) //nolint:gosec // checked by the table.
		return nil
	}, id)
}

func (s *Store) Save(ctx context.Context, l *lobby.Lobby) error {
	return s.db.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // wrapped inside.
		snapshot := l.Snapshot()
		q, id := s.db.On(ctx), uuid.UUID(snapshot.ID)
		ranking := make([]string, 0, len(snapshot.Ranking))
		for _, country := range snapshot.Ranking {
			ranking = append(ranking, string(country))
		}
		var cancel any
		if snapshot.Cancel != lobby.NotCancelled {
			cancel = string(snapshot.Cancel)
		}
		if _, err := q.ExecContext(ctx, `
			INSERT INTO lobbies (lobby_id, version, organiser_id, board, province_id, centre_tile_id, team_size, phase, round,
				opened_at, locked_at, starts_at, ended_at, cancel_reason, ranking)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
			ON CONFLICT (lobby_id) DO UPDATE SET version = EXCLUDED.version, phase = EXCLUDED.phase, round = EXCLUDED.round,
				locked_at = EXCLUDED.locked_at, starts_at = EXCLUDED.starts_at, ended_at = EXCLUDED.ended_at,
				cancel_reason = EXCLUDED.cancel_reason, ranking = EXCLUDED.ranking
		`, id, snapshot.Version, uuid.UUID(snapshot.Organiser), snapshot.Board, snapshot.Province, snapshot.Centre,
			snapshot.TeamSize, string(snapshot.Phase), snapshot.Round, snapshot.OpenedAt, snapshot.LockedAt,
			snapshot.StartsAt, snapshot.EndedAt, cancel, pq.Array(ranking)); err != nil {
			return fmt.Errorf("failed to keep lobby %s: %w", snapshot.ID, err)
		}
		for _, table := range []string{"players", "kicks", "bet_locks", "awards", "gifts"} {
			if _, err := q.ExecContext(ctx, `DELETE FROM `+table+` WHERE lobby_id = $1`, id); err != nil {
				return fmt.Errorf("failed to replace the %s of lobby %s: %w", table, snapshot.ID, err)
			}
		}
		for seat, player := range snapshot.Players {
			if _, err := q.ExecContext(ctx, `
				INSERT INTO players (lobby_id, account_id, seat, country_id, epicentre_tile_id, count, ready, short, waiting)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			`, id, uuid.UUID(player.Account), seat, string(player.Country), player.Bet.Epicentre, player.Bet.Count,
				player.Ready, player.Short, !snapshot.Phase.Over()); err != nil {
				return fmt.Errorf("failed to keep player %s of lobby %s: %w", player.Account, snapshot.ID, err)
			}
		}
		for _, account := range snapshot.Kicked {
			if _, err := q.ExecContext(ctx, `INSERT INTO kicks (lobby_id, account_id) VALUES ($1, $2)`,
				id, uuid.UUID(account)); err != nil {
				return fmt.Errorf("failed to keep a kick of lobby %s: %w", snapshot.ID, err)
			}
		}
		for _, held := range snapshot.Locks {
			if _, err := q.ExecContext(ctx, `
				INSERT INTO bet_locks (lock_id, lobby_id, account_id, round, tiles, locked, freed)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`, uuid.UUID(held.Lock), id, uuid.UUID(held.Account), held.Round, pq.Array(intsOf(held.Tiles)), held.Locked,
				held.Freed); err != nil {
				return fmt.Errorf("failed to keep lock %s of lobby %s: %w", held.Lock, snapshot.ID, err)
			}
		}
		for _, award := range snapshot.Awards {
			if _, err := q.ExecContext(ctx, `INSERT INTO awards (lobby_id, account_id, tiles) VALUES ($1, $2, $3)`,
				id, uuid.UUID(award.Account), pq.Array(intsOf(award.Tiles))); err != nil {
				return fmt.Errorf("failed to keep an award of lobby %s: %w", snapshot.ID, err)
			}
		}
		for _, gift := range snapshot.Gifts {
			if _, err := q.ExecContext(ctx, `
				INSERT INTO gifts (lobby_id, from_account_id, to_account_id, tiles) VALUES ($1, $2, $3, $4)
			`, id, uuid.UUID(gift.From), uuid.UUID(gift.To), gift.Tiles); err != nil {
				return fmt.Errorf("failed to keep a gift of lobby %s: %w", snapshot.ID, err)
			}
		}
		return nil
	})
}

// Waiting is the lobby the account waits or plays in.
func (s *Store) Waiting(ctx context.Context, account lobby.AccountID) (lobby.ID, bool, error) {
	var id uuid.UUID
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT lobby_id FROM players WHERE account_id = $1 AND waiting`,
		uuid.UUID(account)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return lobby.ID{}, false, nil
	}
	if err != nil {
		return lobby.ID{}, false, fmt.Errorf("failed to read the lobby account %s waits in: %w", account, err)
	}
	return lobby.ID(id), true, nil
}

// Hold locks the rows of the lobbies, in the order of their ids, until the transaction ends: two calls that each lock
// two lobbies never wait on each other.
func (s *Store) Hold(ctx context.Context, ids ...lobby.ID) error {
	values := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		values = append(values, uuid.UUID(id))
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		SELECT lobby_id FROM lobbies WHERE lobby_id = ANY($1) ORDER BY lobby_id FOR UPDATE
	`, pq.Array(values)); err != nil {
		return fmt.Errorf("failed to lock lobbies %v: %w", ids, err)
	}
	return nil
}

// Serialize holds the account's turn until the transaction ends: one call at a time moves it between lobbies.
func (s *Store) Serialize(ctx context.Context, account lobby.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		account.String()); err != nil {
		return fmt.Errorf("failed to hold account %s's turn: %w", account, err)
	}
	return nil
}

// Driven are the lobbies the reconciler moves on, the oldest first.
func (s *Store) Driven(ctx context.Context) ([]lobby.ID, error) {
	return s.ids(ctx, `
		SELECT lobby_id FROM lobbies
		WHERE phase IN ('locking', 'reopening', 'locked', 'playing', 'settling', 'cancelling') ORDER BY opened_at
	`)
}

// Cancellable are the lobbies a cancel ends: none over, none cancelling, none whose tiles are moving.
func (s *Store) Cancellable(ctx context.Context) ([]lobby.ID, error) {
	return s.ids(ctx, `
		SELECT lobby_id FROM lobbies
		WHERE phase IN ('open', 'locking', 'reopening', 'locked', 'playing') ORDER BY opened_at
	`)
}

func (s *Store) ids(ctx context.Context, query string) ([]lobby.ID, error) {
	var ids []lobby.ID
	err := scanAll(ctx, s.db.On(ctx), query, func(rows *sql.Rows) error {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return err //nolint:wrapcheck // wrapped by scanAll.
		}
		ids = append(ids, lobby.ID(id))
		return nil
	})
	return ids, err
}

// Allowance counts the account's battles locked in the game day of now, a cancelled one not counted.
func (s *Store) Allowance(ctx context.Context, account lobby.AccountID, now time.Time) (lobby.Allowance, error) {
	start, end := lobby.GameDay(now)
	var organised, joined int64
	if err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT count(*) FILTER (WHERE l.organiser_id = $1), count(*) FILTER (WHERE l.organiser_id <> $1)
		FROM players p JOIN lobbies l USING (lobby_id)
		WHERE p.account_id = $1 AND l.locked_at >= $2 AND l.locked_at < $3 AND l.phase <> 'cancelled'
	`, uuid.UUID(account), start, end).Scan(&organised, &joined); err != nil {
		return lobby.Allowance{}, fmt.Errorf("failed to count account %s's battles of the day: %w", account, err)
	}
	return lobby.Allowance{Organised: uint32(organised), Joined: uint32(joined)}, nil //nolint:gosec // a few battles.
}

func scanAll(ctx context.Context, q cppg.Querier, query string, scan func(rows *sql.Rows) error, args ...any) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to read the lobbies: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("failed to read a lobby's row: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the lobbies: %w", err)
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

func tilesOf(values []int64) []lobby.TileID {
	tiles := make([]lobby.TileID, 0, len(values))
	for _, value := range values {
		tiles = append(tiles, lobby.TileID(value)) //nolint:gosec // tile ids.
	}
	return tiles
}

func intsOf(tiles []lobby.TileID) []int64 {
	values := make([]int64, 0, len(tiles))
	for _, tile := range tiles {
		values = append(values, int64(tile))
	}
	return values
}
