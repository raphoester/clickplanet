package recent_history_query

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	Events         = events
	FirstForgotten = firstForgotten
)

func EncodedDay(ctx context.Context, recent ledger.Recent, rewind *ledger.Rewind, now clicks.DenseBatch, covering []eras.Era) ([]byte, error) {
	p := newPace(cptime.SystemClock{}, func(ctx context.Context, _ time.Duration) error { return ctx.Err() })
	history, err := frames(ctx, p, recent, rewind, now, covering)
	if err != nil {
		return nil, err
	}
	answer := built{history: history}
	if err := answer.encode(ctx, p); err != nil {
		return nil, err
	}
	return answer.zipped, nil
}

func (q *PostgresQuery) Busy() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.busy
}

func (q *PostgresQuery) Measure(see func(time.Duration), resume func()) {
	q.rest = func(ctx context.Context, d time.Duration) error {
		see(d / restRatio)
		err := sleep(ctx, d)
		resume()
		return err
	}
}
