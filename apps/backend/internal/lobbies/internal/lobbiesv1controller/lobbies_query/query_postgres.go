// Package lobbies_query reads the lobbies as the wire shows them, straight from the tables postgres_lobby_store keeps.
package lobbies_query

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"google.golang.org/protobuf/types/known/timestamppb"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbymessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// The most lobbies a list holds.
const most = 200

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

type row struct {
	lobby   *lobbiesv1.Lobby
	ranking []string
	cancel  sql.NullString
	endedAt sql.NullTime
}

const columns = `lobby_id, version, organiser_id, board, province_id, centre_tile_id, team_size, phase, opened_at,
	starts_at, ranking, cancel_reason, ended_at`

// Open is every lobby not over, the newest first.
func (q *PostgresQuery) Open(ctx context.Context) ([]*lobbiesv1.Lobby, error) {
	rows, err := q.read(ctx, `SELECT `+columns+` FROM lobbies WHERE phase NOT IN ('finished', 'cancelled')
		ORDER BY opened_at DESC LIMIT $1`, most)
	if err != nil {
		return nil, err
	}
	lobbies := make([]*lobbiesv1.Lobby, 0, len(rows))
	for _, r := range rows {
		lobbies = append(lobbies, r.lobby)
	}
	return lobbies, nil
}

// Mine is the lobby the account waits or plays in.
func (q *PostgresQuery) Mine(ctx context.Context, account lobby.AccountID) (*lobbiesv1.Lobby, error) {
	rows, err := q.read(ctx, `SELECT `+columns+` FROM lobbies
		WHERE lobby_id = (SELECT lobby_id FROM players WHERE account_id = $1 AND waiting)`, uuid.UUID(account))
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0].lobby, nil
}

// Ended are the battles that ended in the window, the newest first, with who gave how many tiles to whom.
func (q *PostgresQuery) Ended(ctx context.Context, since, until time.Time) ([]*lobbiesv1.Battle, error) {
	rows, err := q.read(ctx, `SELECT `+columns+` FROM lobbies WHERE ended_at >= $1 AND ended_at < $2
		ORDER BY ended_at DESC, lobby_id`, since, until)
	if err != nil {
		return nil, err
	}
	battles := make([]*lobbiesv1.Battle, 0, len(rows))
	byID := map[string]*lobbiesv1.Battle{}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		battle := &lobbiesv1.Battle{
			Lobby: r.lobby, Ranking: r.ranking, EndedAt: timestamppb.New(r.endedAt.Time),
			CancelReason: lobbymessage.CancelReason(lobby.CancelReason(r.cancel.String)),
		}
		battles = append(battles, battle)
		byID[r.lobby.GetLobbyId()] = battle
		ids = append(ids, r.lobby.GetLobbyId())
	}
	gifts, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT lobby_id, from_account_id, to_account_id, tiles FROM gifts WHERE lobby_id = ANY($1::uuid[])
		ORDER BY lobby_id, from_account_id, to_account_id
	`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("failed to read the battles' gifts: %w", err)
	}
	defer func() { _ = gifts.Close() }()
	for gifts.Next() {
		var (
			id, from, to string
			tiles        uint32
		)
		if err := gifts.Scan(&id, &from, &to, &tiles); err != nil {
			return nil, fmt.Errorf("failed to read a battle's gift: %w", err)
		}
		byID[id].Gifts = append(byID[id].Gifts, &lobbiesv1.Gift{FromAccountId: from, ToAccountId: to, Tiles: tiles})
	}
	if err := gifts.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the battles' gifts: %w", err)
	}
	return battles, nil
}

func (q *PostgresQuery) read(ctx context.Context, query string, args ...any) ([]row, error) {
	found, err := q.db.On(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to read the lobbies: %w", err)
	}
	defer func() { _ = found.Close() }()
	var rows []row
	byID := map[string]*lobbiesv1.Lobby{}
	for found.Next() {
		var (
			r        = row{lobby: &lobbiesv1.Lobby{}}
			phase    string
			startsAt sql.NullTime
			openedAt time.Time
		)
		l := r.lobby
		if err := found.Scan(&l.LobbyId, &l.Version, &l.OrganiserAccountId, &l.Board, &l.ProvinceId, &l.CentreTileId,
			&l.TeamSize, &phase, &openedAt, &startsAt, pq.Array(&r.ranking), &r.cancel, &r.endedAt); err != nil {
			return nil, fmt.Errorf("failed to read a lobby: %w", err)
		}
		l.Phase, l.OpenedAtUnixMs = lobbymessage.Phase(lobby.Phase(phase)), openedAt.UnixMilli()
		if startsAt.Valid {
			at := startsAt.Time.UnixMilli()
			l.StartsAtUnixMs = &at
		}
		rows = append(rows, r)
		byID[l.GetLobbyId()] = l
	}
	if err := found.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the lobbies: %w", err)
	}
	return rows, q.players(ctx, byID)
}

func (q *PostgresQuery) players(ctx context.Context, byID map[string]*lobbiesv1.Lobby) error {
	if len(byID) == 0 {
		return nil
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	found, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT lobby_id, account_id, country_id, epicentre_tile_id, count, ready, short FROM players
		WHERE lobby_id = ANY($1::uuid[]) ORDER BY lobby_id, seat
	`, pq.Array(ids))
	if err != nil {
		return fmt.Errorf("failed to read the lobbies' players: %w", err)
	}
	defer func() { _ = found.Close() }()
	for found.Next() {
		var (
			id     string
			player = &lobbiesv1.Player{Bet: &lobbiesv1.Bet{}}
		)
		if err := found.Scan(&id, &player.AccountId, &player.CountryId, &player.Bet.EpicentreTileId, &player.Bet.Count,
			&player.Ready, &player.Short); err != nil {
			return fmt.Errorf("failed to read a lobby's player: %w", err)
		}
		byID[id].Players = append(byID[id].Players, player)
	}
	if err := found.Err(); err != nil {
		return fmt.Errorf("failed to read the lobbies' players: %w", err)
	}
	return nil
}
