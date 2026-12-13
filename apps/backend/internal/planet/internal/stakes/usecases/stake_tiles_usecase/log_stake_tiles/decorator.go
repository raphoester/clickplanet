package log_stake_tiles

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes/usecases/stake_tiles_usecase"
)

type Executor interface {
	Execute(ctx context.Context, in stake_tiles_usecase.In) (stake_tiles_usecase.Out, error)
}

func New(inner Executor, logger *slog.Logger) Logged {
	return Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  Executor
	logger *slog.Logger
}

func (l Logged) Execute(ctx context.Context, in stake_tiles_usecase.In) (stake_tiles_usecase.Out, error) {
	out, err := l.inner.Execute(ctx, in)
	attrs := []any{
		slog.String("stake", in.Stake.String()), slog.String("account", in.Account.String()),
		slog.Int("bet", in.Count), slog.Int("staked", len(out.Tiles)),
	}
	if err != nil {
		l.logger.Warn("failed to stake tiles", append(attrs, slog.Any("error", err))...)
	} else {
		l.logger.Info("tiles are staked", attrs...)
	}
	return out, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
