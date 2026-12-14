// Package clashes_query reads the clashes as the wire shows them, straight from the tables postgres_clash_store keeps.
package clashes_query

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// The most clashes a list holds.
const most = 200

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

type row struct {
	clash   *clashesv1.Clash
	ranking []string
	cancel  sql.NullString
	endedAt sql.NullTime
}

const columns = `clash_id, version, organiser_id, board, province_id, centre_tile_id, team_size, phase, opened_at,
	starts_at, ranking, cancel_reason, ended_at`

// Open is every clash not over, the newest first.
func (q *PostgresQuery) Open(ctx context.Context) ([]*clashesv1.Clash, error) {
	rows, err := q.read(ctx, `SELECT `+columns+` FROM clashes WHERE phase NOT IN ('finished', 'cancelled')
		ORDER BY opened_at DESC LIMIT $1`, most)
	if err != nil {
		return nil, err
	}
	clashes := make([]*clashesv1.Clash, 0, len(rows))
	for _, r := range rows {
		clashes = append(clashes, r.clash)
	}
	return clashes, nil
}

// Mine is the clash the account waits or plays in.
func (q *PostgresQuery) Mine(ctx context.Context, account clash.AccountID) (*clashesv1.Clash, error) {
	rows, err := q.read(ctx, `SELECT `+columns+` FROM clashes
		WHERE clash_id = (SELECT clash_id FROM players WHERE account_id = $1 AND waiting)`, uuid.UUID(account))
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0].clash, nil
}

// Ended are the clashes that ended in the window, the newest first, with who gave how many tiles to whom.
func (q *PostgresQuery) Ended(ctx context.Context, since, until time.Time) ([]*clashesv1.EndedClash, error) {
	rows, err := q.read(ctx, `SELECT `+columns+` FROM clashes WHERE ended_at >= $1 AND ended_at < $2
		ORDER BY ended_at DESC, clash_id`, since, until)
	if err != nil {
		return nil, err
	}
	clashes := make([]*clashesv1.EndedClash, 0, len(rows))
	byID := map[string]*clashesv1.EndedClash{}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		clash := &clashesv1.EndedClash{
			Clash: r.clash, Ranking: r.ranking, EndedAt: timestamppb.New(r.endedAt.Time),
			CancelReason: clashmessage.CancelReason(clash.CancelReason(r.cancel.String)),
		}
		clashes = append(clashes, clash)
		byID[r.clash.GetClashId()] = clash
		ids = append(ids, r.clash.GetClashId())
	}
	gifts, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT clash_id, from_account_id, to_account_id, tiles FROM gifts WHERE clash_id = ANY($1::uuid[])
		ORDER BY clash_id, from_account_id, to_account_id
	`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("failed to read the clashes' gifts: %w", err)
	}
	defer func() { _ = gifts.Close() }()
	for gifts.Next() {
		var (
			id, from, to string
			tiles        uint32
		)
		if err := gifts.Scan(&id, &from, &to, &tiles); err != nil {
			return nil, fmt.Errorf("failed to read a clash's gift: %w", err)
		}
		byID[id].Gifts = append(byID[id].Gifts, &clashesv1.Gift{FromAccountId: from, ToAccountId: to, Tiles: tiles})
	}
	if err := gifts.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the clashes' gifts: %w", err)
	}
	return clashes, nil
}

func (q *PostgresQuery) read(ctx context.Context, query string, args ...any) ([]row, error) {
	found, err := q.db.On(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to read the clashes: %w", err)
	}
	defer func() { _ = found.Close() }()
	var rows []row
	byID := map[string]*clashesv1.Clash{}
	for found.Next() {
		var (
			r        = row{clash: &clashesv1.Clash{}}
			phase    string
			startsAt sql.NullTime
			openedAt time.Time
		)
		l := r.clash
		if err := found.Scan(&l.ClashId, &l.Version, &l.OrganiserAccountId, &l.Board, &l.ProvinceId, &l.CentreTileId,
			&l.TeamSize, &phase, &openedAt, &startsAt, pq.Array(&r.ranking), &r.cancel, &r.endedAt); err != nil {
			return nil, fmt.Errorf("failed to read a clash: %w", err)
		}
		l.Phase, l.OpenedAtUnixMs = clashmessage.Phase(clash.Phase(phase)), openedAt.UnixMilli()
		if startsAt.Valid {
			at := startsAt.Time.UnixMilli()
			l.StartsAtUnixMs = &at
		}
		rows = append(rows, r)
		byID[l.GetClashId()] = l
	}
	if err := found.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the clashes: %w", err)
	}
	return rows, q.players(ctx, byID)
}

func (q *PostgresQuery) players(ctx context.Context, byID map[string]*clashesv1.Clash) error {
	if len(byID) == 0 {
		return nil
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	found, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT clash_id, account_id, country_id, level, epicentre_tile_id, count, stake, ready, short FROM players
		WHERE clash_id = ANY($1::uuid[]) ORDER BY clash_id, seat
	`, pq.Array(ids))
	if err != nil {
		return fmt.Errorf("failed to read the clashes' players: %w", err)
	}
	defer func() { _ = found.Close() }()
	for found.Next() {
		var (
			id     string
			stake  []int64
			player = &clashesv1.Player{Bet: &clashesv1.Bet{}}
		)
		if err := found.Scan(&id, &player.AccountId, &player.CountryId, &player.Level, &player.Bet.EpicentreTileId, &player.Bet.Count,
			pq.Array(&stake), &player.Ready, &player.Short); err != nil {
			return fmt.Errorf("failed to read a clash's player: %w", err)
		}
		for _, tile := range stake {
			player.StakeTileIds = append(player.StakeTileIds, uint32(tile)) //nolint:gosec // checked by the table.
		}
		byID[id].Players = append(byID[id].Players, player)
	}
	if err := found.Err(); err != nil {
		return fmt.Errorf("failed to read the clashes' players: %w", err)
	}
	return nil
}
