package visit

import (
	"context"
	"log/slog"
	"time"
)

const (
	// Steps wait here for the writer: a full queue drops the newest, never blocks a click.
	queue = 4096
	// The writer keeps what waits this often.
	flush = time.Second
)

// Steps takes the steps the matches report and keeps them off the click's path, a batch a second.
type Steps struct {
	store   Store
	logger  *slog.Logger
	waiting chan Reached
}

func NewSteps(store Store, logger *slog.Logger) *Steps {
	return &Steps{store: store, logger: logger, waiting: make(chan Reached, queue)}
}

func (s *Steps) Reach(step Reached) {
	select {
	case s.waiting <- step:
	default:
		s.logger.Warn("funnel step dropped: the queue is full", slog.String("step", string(step.Step)))
	}
}

func (*Steps) Name() string {
	return "funnel steps"
}

func (s *Steps) Run(ctx context.Context) {
	ticker := time.NewTicker(flush)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			s.keep(context.WithoutCancel(ctx))
			return
		case <-ticker.C:
			s.keep(ctx)
		}
	}
}

func (s *Steps) keep(ctx context.Context) {
	var batch []Reached
	for {
		select {
		case step := <-s.waiting:
			batch = append(batch, step)
			continue
		default:
		}
		break
	}
	if len(batch) == 0 {
		return
	}
	if err := s.store.Reach(ctx, batch); err != nil {
		s.logger.Error("failed to keep the funnel's steps", slog.Int("steps", len(batch)), slog.Any("error", err))
	}
}
