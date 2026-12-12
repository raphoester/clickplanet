package postgres_inputs

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce/usecases/save_inputs_usecase"
)

type Store struct {
	db cppg.Conn
}

func New(db cppg.Conn) Store { return Store{db: db} }

func (s Store) Save(ctx context.Context, start time.Time, in save_inputs_usecase.In) error {
	names := make([]string, len(in.Costs))
	amounts := make([]int64, len(in.Costs))
	for i, cost := range in.Costs {
		names[i], amounts[i] = cost.Name, cost.Amount
	}
	args := []any{in.Currency, start.Format(time.DateOnly), pq.Array(names), pq.Array(amounts), in.Complete, in.Net, uuid.UUID(in.Operator)}
	query := `INSERT INTO commerce_inputs
		(currency, month_start, cost_names, cost_amounts, costs_complete, net_settlement, operator_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`
	if in.Revision != 0 {
		query = `UPDATE commerce_inputs SET cost_names=$3, cost_amounts=$4, costs_complete=$5, net_settlement=$6,
			operator_id=$7, updated_at=now(), revision=revision+1
			WHERE currency=$1 AND month_start=$2 AND revision=$8`
		args = append(args, in.Revision)
	}
	result, err := s.db.On(ctx).ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to write commerce inputs: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to count saved commerce inputs: %w", err)
	}
	if n == 0 {
		return save_inputs_usecase.ErrChanged
	}
	return nil
}
