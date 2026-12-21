package audit_erase_decision

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/erase_decision_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

func New(inner erase_decision_usecase.Executor, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  erase_decision_usecase.Executor
	logger *slog.Logger
}

func (a *Audited) Execute(ctx context.Context, id decisions.DecisionID) (decisions.Snapshot, error) {
	operator := cpctx.GetOperator(ctx)
	attributes := []any{
		slog.String("decision", id.String()), slog.String("operator", operator.Account().String()),
		slog.String("client", operator.Client()),
	}
	erased, err := a.inner.Execute(ctx, id)
	if err != nil {
		a.logger.Warn("admin erase decision refused", append(attributes, slog.Any("error", err))...)
		return erased, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	a.logger.Warn("admin erase decision", append(attributes, slog.String("task", string(erased.Task)),
		slog.String("subject", string(erased.Subject)))...)
	return erased, nil
}
