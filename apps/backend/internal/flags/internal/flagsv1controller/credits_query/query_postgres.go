package credits_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/creditmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

// Held is the account's credits not used yet, the first granted first.
func (q *PostgresQuery) Held(ctx context.Context, account catalog.AccountID) ([]*flagsv1.Credit, error) {
	return q.credits(ctx, account, `AND c.used_at IS NULL ORDER BY c.granted_at, c.id`)
}

// Every credit of the account, held and used, the latest granted first.
func (q *PostgresQuery) Every(ctx context.Context, account catalog.AccountID) ([]*flagsv1.Credit, error) {
	return q.credits(ctx, account, `ORDER BY c.granted_at DESC, c.id`)
}

func (q *PostgresQuery) credits(ctx context.Context, account catalog.AccountID, tail string) ([]*flagsv1.Credit, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT c.id, c.period, c.source, c.granted_at, c.used_at, coalesce(g.flag, '')
		FROM credits c LEFT JOIN time_grants g ON g.id = 'credit:' || c.id
		WHERE c.account_id = $1 `+tail, uuid.UUID(account))
	if err != nil {
		return nil, fmt.Errorf("failed to list the credits of %s: %w", account, err)
	}
	list := []*flagsv1.Credit{}
	for rows.Next() {
		var id, period, source, flag string
		var credit flagsv1.Credit
		var grantedAt time.Time
		var usedAt sql.NullTime
		if err := rows.Scan(&id, &period, &source, &grantedAt, &usedAt, &flag); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("failed to read a credit of %s: %w", account, err)
		}
		credit.Id, credit.Flag = id, flag
		credit.Period = creditmessage.Period(grants.Period(period))
		credit.Source = creditmessage.Source(credits.Source(source))
		credit.GrantedAt = timestamppb.New(grantedAt)
		if usedAt.Valid {
			credit.UsedAt = timestamppb.New(usedAt.Time)
		}
		list = append(list, &credit)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, fmt.Errorf("failed to list the credits of %s: %w", account, err)
	}
	return list, nil
}
