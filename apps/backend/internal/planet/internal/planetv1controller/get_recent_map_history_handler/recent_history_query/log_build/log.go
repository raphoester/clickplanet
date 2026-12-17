package log_build

import (
	"context"
	"log/slog"
)

func New(next func(context.Context) error, logger *slog.Logger) func(context.Context) error {
	return func(ctx context.Context) error {
		err := next(ctx)
		if err != nil && ctx.Err() == nil {
			logger.Error("failed to build the map's recent history", slog.Any("error", err))
		}
		return err
	}
}
