package audit_save_rates

import (
	"context"
	"log/slog"

	"google.golang.org/protobuf/encoding/protojson"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
)

type UseCase interface {
	Execute(ctx context.Context, in *coinsv1.Rules) error
}

func New(inner UseCase, logger *slog.Logger) *Audited {
	return &Audited{inner: inner, logger: logger}
}

type Audited struct {
	inner  UseCase
	logger *slog.Logger
}

func (a *Audited) Execute(ctx context.Context, in *coinsv1.Rules) error {
	rates := slog.String("rates", protojson.Format(in))
	if err := a.inner.Execute(ctx, in); err != nil {
		a.logger.Warn("admin coin rates refused", rates, slog.Any("error", err))
		return err //nolint:wrapcheck // a decorator adds a log line, not a sentence.
	}
	a.logger.Warn("admin coin rates saved", rates)
	return nil
}
