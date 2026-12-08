package log_order_archive

import (
	"context"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/order_archive_usecase"
)

func New(inner order_archive_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  order_archive_usecase.Executor
	logger *slog.Logger
}

var _ order_archive_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context, command order_archive_usecase.Command) (archives.Count, error) {
	count, err := l.inner.Execute(ctx, command)
	attrs := []any{
		slog.String("reset", string(command.Reset)), slog.Bool("dryRun", command.DryRun),
		slog.Uint64("before", uint64(count.Before)), slog.Int64("left", count.Left), slog.Int64("archived", count.Archived),
	}
	switch {
	case err != nil:
		l.logger.Error("refused to archive the ledger", append(attrs, slog.Any("error", err))...)
	case command.DryRun:
		l.logger.Info("counted an archive of the ledger", attrs...)
	default:
		l.logger.Warn("ordered the ledger's rows before a reset to R2", attrs...)
	}
	return count, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
