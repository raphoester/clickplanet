package audit_adjust_coins

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/adjust_coins_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in adjust_coins_usecase.In) (adjust_coins_usecase.Out, error)
}

func New(inner UseCase, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  UseCase
	logger *slog.Logger
}

func (a *Audited) Execute(ctx context.Context, in adjust_coins_usecase.In) (adjust_coins_usecase.Out, error) {
	attributes := []any{
		slog.String("account", in.Account.String()),
		slog.String("direction", string(in.Direction)),
		slog.Uint64("coins", in.Coins),
		slog.String("reason", in.Reason),
		slog.String("client", in.By.Client),
		slog.Bool("dry_run", in.DryRun),
	}
	out, err := a.inner.Execute(ctx, in)
	if err != nil {
		a.logger.Warn("admin coins refused", append(attributes, slog.Any("error", err))...)
		return out, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	a.logger.Warn("admin coins", append(attributes, slog.Uint64("before", out.Before), slog.Uint64("after", out.After))...)
	return out, nil
}
