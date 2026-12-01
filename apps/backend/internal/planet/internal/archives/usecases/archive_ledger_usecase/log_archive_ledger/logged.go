package log_archive_ledger

import (
	"context"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/archive_ledger_usecase"
)

func New(inner archive_ledger_usecase.Executor, logger *slog.Logger) *Logged {
	return &Logged{inner: inner, logger: logger}
}

type Logged struct {
	inner  archive_ledger_usecase.Executor
	logger *slog.Logger
}

var _ archive_ledger_usecase.Executor = (*Logged)(nil)

func (l *Logged) Execute(ctx context.Context) (archives.File, bool, error) {
	started := time.Now()
	file, moved, err := l.inner.Execute(ctx)
	attrs := []any{
		slog.Uint64("from", uint64(file.Span.From)), slog.Uint64("before", uint64(file.Span.Before)),
		slog.Int64("rows", file.Rows), slog.String("key", string(file.Key)), slog.Duration("took", time.Since(started)),
	}
	switch {
	case err != nil && ctx.Err() == nil:
		l.logger.Error("failed to move ledger rows to R2", append(attrs, slog.Any("error", err))...)
	case moved:
		l.logger.Warn("moved ledger rows to R2", attrs...)
	}
	return file, moved, err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
}
