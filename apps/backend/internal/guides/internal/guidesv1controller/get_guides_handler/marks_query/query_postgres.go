package marks_query

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	guidesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/guidemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var ErrUnknownGuide = errors.New("postgres keeps a guide the wire does not name")

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Marks(ctx context.Context, account marks.AccountID) (*guidesv1.GetGuidesResponse, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT guide, key, marked_at FROM marks WHERE account_id = $1 ORDER BY guide, marked_at, key
	`, uuid.UUID(account))
	if err != nil {
		return nil, fmt.Errorf("failed to read the marks: %w", err)
	}
	defer func() { _ = rows.Close() }()

	answer := &guidesv1.GetGuidesResponse{Marks: []*guidesv1.Mark{}}
	for rows.Next() {
		var (
			guide marks.Guide
			key   string
			at    time.Time
		)
		if err := rows.Scan(&guide, &key, &at); err != nil {
			return nil, fmt.Errorf("failed to read a mark: %w", err)
		}
		message, ok := guidemessage.MessageOf(guide)
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownGuide, guide)
		}
		answer.Marks = append(answer.Marks, &guidesv1.Mark{Guide: message, Key: key, AtUnixMs: at.UnixMilli()})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the marks: %w", err)
	}
	return answer, nil
}
