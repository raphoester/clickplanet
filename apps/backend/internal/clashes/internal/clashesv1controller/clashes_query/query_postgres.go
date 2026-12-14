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

// Ended are the clashes that ended in the window, the newest first, with what each player won and lost.
func (q *PostgresQuery) Ended(ctx context.Context, since, until time.Time) ([]*clashesv1.EndedClash, error) {
	return q.ended(ctx, `SELECT `+columns+` FROM clashes WHERE ended_at >= $1 AND ended_at < $2
		ORDER BY ended_at DESC, clash_id`, since, until)
}

// The most unseen results a page reads at once.
const mostUnseen = 10

// Unseen are the account's ended clashes whose result it has not seen, the newest first, as Ended reads them.
func (q *PostgresQuery) Unseen(ctx context.Context, account clash.AccountID) ([]*clashesv1.EndedClash, error) {
	return q.ended(ctx, `SELECT `+columns+` FROM clashes WHERE ended_at IS NOT NULL
		AND clash_id IN (SELECT clash_id FROM players WHERE account_id = $1 AND NOT result_seen AND NOT waiting)
		ORDER BY ended_at DESC, clash_id LIMIT $2`, uuid.UUID(account), mostUnseen)
}

// Allowance counts the account's clashes locked in the game day of now, as postgres_clash_store's Allowance.
func (q *PostgresQuery) Allowance(ctx context.Context, account clash.AccountID, now time.Time) (clash.Allowance, error) {
	start, end := clash.GameDay(now)
	var organised, joined int64
	if err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT count(*) FILTER (WHERE l.organiser_id = $1), count(*) FILTER (WHERE l.organiser_id <> $1)
		FROM players p JOIN clashes l USING (clash_id)
		WHERE p.account_id = $1 AND l.locked_at >= $2 AND l.locked_at < $3 AND l.phase <> 'cancelled'
	`, uuid.UUID(account), start, end).Scan(&organised, &joined); err != nil {
		return clash.Allowance{}, fmt.Errorf("failed to count account %s's clashes of the day: %w", account, err)
	}
	return clash.Allowance{Organised: uint32(organised), Joined: uint32(joined)}, nil //nolint:gosec // a few clashes.
}

func (q *PostgresQuery) ended(ctx context.Context, query string, args ...any) ([]*clashesv1.EndedClash, error) {
	rows, err := q.read(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	clashes := make([]*clashesv1.EndedClash, 0, len(rows))
	byID := map[string]*clashesv1.EndedClash{}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ended := &clashesv1.EndedClash{
			Clash: r.clash, Ranking: r.ranking, EndedAt: timestamppb.New(r.endedAt.Time),
			CancelReason: clashmessage.CancelReason(clash.CancelReason(r.cancel.String)),
		}
		clashes = append(clashes, ended)
		byID[r.clash.GetClashId()] = ended
		ids = append(ids, r.clash.GetClashId())
	}
	if err := q.gifts(ctx, ids, byID); err != nil {
		return nil, err
	}
	if err := q.awards(ctx, ids, byID); err != nil {
		return nil, err
	}
	for _, ended := range clashes {
		if ended.GetClash().GetPhase() == clashesv1.Phase_PHASE_FINISHED {
			ended.Outcomes = outcomesOf(ended)
		}
	}
	return clashes, nil
}

func (q *PostgresQuery) gifts(ctx context.Context, ids []string, byID map[string]*clashesv1.EndedClash) error {
	return each(ctx, q.db, `
		SELECT clash_id, from_account_id, to_account_id, tiles FROM gifts WHERE clash_id = ANY($1::uuid[])
		ORDER BY clash_id, from_account_id, to_account_id
	`, pq.Array(ids), "gift", func(rows *sql.Rows) error {
		var (
			id, from, to string
			tiles        uint32
		)
		if err := rows.Scan(&id, &from, &to, &tiles); err != nil {
			return err //nolint:wrapcheck // each names the row.
		}
		byID[id].Gifts = append(byID[id].Gifts, &clashesv1.Gift{FromAccountId: from, ToAccountId: to, Tiles: tiles})
		return nil
	})
}

func (q *PostgresQuery) awards(ctx context.Context, ids []string, byID map[string]*clashesv1.EndedClash) error {
	return each(ctx, q.db, `
		SELECT clash_id, account_id, tiles FROM awards WHERE clash_id = ANY($1::uuid[])
		ORDER BY clash_id, cardinality(tiles) DESC, account_id
	`, pq.Array(ids), "award", func(rows *sql.Rows) error {
		var (
			id, account string
			tiles       []int64
		)
		if err := rows.Scan(&id, &account, pq.Array(&tiles)); err != nil {
			return err //nolint:wrapcheck // each names the row.
		}
		award := &clashesv1.Award{AccountId: account, TileIds: make([]uint32, 0, len(tiles))}
		for _, tile := range tiles {
			award.TileIds = append(award.TileIds, uint32(tile)) //nolint:gosec // checked by the table.
		}
		byID[id].Awards = append(byID[id].Awards, award)
		return nil
	})
}

// outcomesOf sums each player's gifts, as clash.Clash's Outcomes.
func outcomesOf(ended *clashesv1.EndedClash) []*clashesv1.Outcome {
	outcomes := make([]*clashesv1.Outcome, 0, len(ended.GetClash().GetPlayers()))
	for _, player := range ended.GetClash().GetPlayers() {
		outcome := &clashesv1.Outcome{AccountId: player.GetAccountId()}
		for _, gift := range ended.GetGifts() {
			if gift.GetToAccountId() == player.GetAccountId() {
				outcome.Won += gift.GetTiles()
			}
			if gift.GetFromAccountId() == player.GetAccountId() {
				outcome.Lost += gift.GetTiles()
			}
		}
		outcomes = append(outcomes, outcome)
	}
	return outcomes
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
	if err := q.players(ctx, byID); err != nil {
		return nil, err
	}
	return rows, q.kicks(ctx, byID)
}

func (q *PostgresQuery) kicks(ctx context.Context, byID map[string]*clashesv1.Clash) error {
	if len(byID) == 0 {
		return nil
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	return each(ctx, q.db, `SELECT clash_id, account_id FROM kicks WHERE clash_id = ANY($1::uuid[])
		ORDER BY clash_id, account_id`, pq.Array(ids), "kick", func(rows *sql.Rows) error {
		var id, account string
		if err := rows.Scan(&id, &account); err != nil {
			return err //nolint:wrapcheck // each names the row.
		}
		byID[id].KickedAccountIds = append(byID[id].KickedAccountIds, account)
		return nil
	})
}

// each reads every row of a query over the clashes' ids. Copied from postgres_clash_store's scanAll.
func each(ctx context.Context, db cppg.Conn, query string, ids any, what string, scan func(rows *sql.Rows) error) error {
	rows, err := db.On(ctx).QueryContext(ctx, query, ids)
	if err != nil {
		return fmt.Errorf("failed to read the clashes' %ss: %w", what, err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("failed to read a clash's %s: %w", what, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the clashes' %ss: %w", what, err)
	}
	return nil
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
