package postgres_rules_store

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

const readEvery = 5 * time.Second

type Remembered struct {
	source rules.Store
	now    func() time.Time
	logger *slog.Logger

	mu     sync.Mutex
	valid  rules.Rules
	held   bool
	readAt time.Time
}

var _ rules.Store = (*Remembered)(nil)

func Remembering(source rules.Store, now func() time.Time, logger *slog.Logger) *Remembered {
	return &Remembered{source: source, now: now, logger: logger}
}

func (r *Remembered) InForce(ctx context.Context) (rules.Rules, error) {
	now := r.now()
	r.mu.Lock()
	last, held := r.valid, r.held
	fresh := held && now.Sub(r.readAt) < readEvery
	r.readAt = now
	r.mu.Unlock()
	if fresh {
		return last, nil
	}

	read, err := r.source.InForce(ctx)
	if err != nil && !held {
		return rules.Rules{}, err //nolint:wrapcheck // the source names why.
	}
	if err != nil {
		r.logger.Error("failed to read the rules, new rooms play the last valid ones", slog.Any("error", err))
		return last, nil
	}

	r.mu.Lock()
	r.valid, r.held = read, true
	r.mu.Unlock()
	return read, nil
}
