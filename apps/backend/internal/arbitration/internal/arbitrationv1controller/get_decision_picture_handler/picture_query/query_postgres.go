package picture_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var (
	ErrUnknownDecision = errors.New("no such decision")
	ErrNoPicture       = errors.New("no picture sent with its bytes at that place")
	ErrErased          = errors.New("the decision's content is erased")
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Picture(ctx context.Context, id uuid.UUID, position int) (*arbitrationv1.Picture, error) {
	var (
		block  []byte
		erased bool
	)
	err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT COALESCE(content->'blocks'->($2::int), 'null'::jsonb), erased_at IS NOT NULL FROM decisions WHERE id = $1
	`, id, position).Scan(&block, &erased)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("%w: %s", ErrUnknownDecision, id)
	case err != nil:
		return nil, fmt.Errorf("failed to read the decision: %w", err)
	case erased:
		return nil, fmt.Errorf("%w: %s", ErrErased, id)
	}
	var shown arbitrationv1.Block
	if string(block) == "null" {
		return nil, fmt.Errorf("%w: %d", ErrNoPicture, position)
	}
	if err := protojson.Unmarshal(block, &shown); err != nil {
		return nil, fmt.Errorf("failed to read the block: %w", err)
	}
	picture := shown.GetPicture()
	if picture == nil {
		return nil, fmt.Errorf("%w: %d", ErrNoPicture, position)
	}
	return picture, nil
}
