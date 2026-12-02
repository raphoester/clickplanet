package balance_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var ErrUnknownKind = errors.New("a kind missions.v1.MissionKind does not name")

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Balance(ctx context.Context, account wallets.AccountID) (*coinsv1.GetBalanceResponse, error) {
	var kept []byte
	if err := q.db.On(ctx).QueryRowContext(ctx, `SELECT rules FROM rules`).Scan(&kept); err != nil {
		return nil, fmt.Errorf("failed to read the coin rates: %w", err)
	}
	var document coinsv1.Rules
	if err := protojson.Unmarshal(kept, &document); err != nil {
		return nil, fmt.Errorf("the coin rates kept are no coins.v1.Rules: %w", err)
	}
	read, err := rates.RatesOf(&document)
	if err != nil {
		return nil, err //nolint:wrapcheck // it names every rate that cannot play.
	}
	missionRates, err := MissionRatesOf(read)
	if err != nil {
		return nil, err
	}

	var balance int64
	err = q.db.On(ctx).QueryRowContext(ctx, `SELECT balance FROM wallets WHERE account_id = $1`, uuid.UUID(account)).Scan(&balance)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("failed to read the balance: %w", err)
	}
	var played int64
	err = q.db.On(ctx).QueryRowContext(ctx, `SELECT days FROM days_played WHERE account_id = $1`, uuid.UUID(account)).Scan(&played)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("failed to read the days played: %w", err)
	}
	return &coinsv1.GetBalanceResponse{
		Balance:      uint64(balance), //nolint:gosec // a bigint column with a CHECK (>= 0).
		MissionRates: missionRates,
		DaysPlayed:   uint64(played), //nolint:gosec // a bigint column with a CHECK (>= 0).
	}, nil
}

func MissionRatesOf(read rates.Rates) ([]*coinsv1.MissionRate, error) {
	wire := make([]*coinsv1.MissionRate, 0, len(read))
	for kind, rate := range read {
		number, known := missionsv1.MissionKind_value["MISSION_KIND_"+strings.ToUpper(string(kind))]
		if !known {
			return nil, fmt.Errorf("%w: %q", ErrUnknownKind, kind)
		}
		wire = append(wire, &coinsv1.MissionRate{Kind: missionsv1.MissionKind(number), Coins: rate.Coins, Per: rate.Per})
	}
	slices.SortFunc(wire, func(a, b *coinsv1.MissionRate) int { return int(a.GetKind()) - int(b.GetKind()) })
	return wire, nil
}
