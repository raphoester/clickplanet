package log_reports

import (
	"context"
	"log/slog"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
)

type Store struct {
	message.Store

	logger *slog.Logger
}

func New(store message.Store, logger *slog.Logger) Store {
	return Store{Store: store, logger: logger}
}

func (s Store) Report(ctx context.Context, report message.Report) (message.Reported, error) {
	reported, err := s.Store.Report(ctx, report)
	if err != nil {
		return message.Reported{}, err //nolint:wrapcheck // a decorator adds nothing to it.
	}
	if reported.First {
		s.logger.WarnContext(ctx, "chat message reported",
			slog.String("message", report.Message.String()),
			slog.String("room", reported.Room.String()),
			slog.String("sender", reported.Sender.String()),
			slog.String("reporter", report.Reporter.String()),
		)
	}
	return reported, nil
}
