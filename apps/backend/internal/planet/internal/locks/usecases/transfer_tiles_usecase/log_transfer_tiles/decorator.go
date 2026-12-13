package log_transfer_tiles

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks/usecases/transfer_tiles_usecase"
)

type Executor interface {
	Execute(ctx context.Context, in transfer_tiles_usecase.In) (int, error)
}

func New(inner Executor, logger *slog.Logger) Logged {
	return Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Executor
	logger *slog.Logger
}

func (l Logged) Execute(ctx context.Context, in transfer_tiles_usecase.In) (int, error) {
	moved, err := l.inner.Execute(ctx, in)
	attrs := []any{
		slog.String("transfer", in.Transfer.String()), slog.Int("locks", len(in.Locks)),
		slog.Int("items", len(in.Items)), slog.Int("moved", moved),
	}
	if err != nil {
		l.logger.Error("failed to transfer tiles", append(attrs, slog.Any("error", err))...)
	} else {
		l.logger.Warn("tiles are transferred", attrs...)
	}
	return moved, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
