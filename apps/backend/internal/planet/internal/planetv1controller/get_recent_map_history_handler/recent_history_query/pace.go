package recent_history_query

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const restRatio = 9

type rest func(context.Context, time.Duration) error

type pace struct {
	clock   cptime.Clock
	rest    rest
	started time.Time
}

func newPace(clock cptime.Clock, pause rest) *pace {
	return &pace{clock: clock, rest: pause, started: clock.Now()}
}

// Leave room for postgres and GC running alongside the reader.
func (p *pace) yield(ctx context.Context) error {
	worked := p.clock.Now().Sub(p.started)
	if err := p.rest(ctx, restRatio*worked); err != nil {
		return fmt.Errorf("interrupted the history build: %w", err)
	}
	p.started = p.clock.Now()
	return nil
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("rest cancelled: %w", ctx.Err())
	}
}
