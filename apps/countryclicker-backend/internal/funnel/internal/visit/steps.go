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

// Steps takes the steps the matches report, and the board each match started on, and keeps them off the click's path,
// a batch a second.
type Steps struct {
	store   Store
	logger  *slog.Logger
	waiting chan Reached
	played  chan Played
}

func NewSteps(store Store, logger *slog.Logger) *Steps {
	return &Steps{store: store, logger: logger, waiting: make(chan Reached, queue), played: make(chan Played, queue)}
}

func (s *Steps) Play(played Played) {
	select {
	case s.played <- played:
	default:
		s.logger.Warn("funnel board dropped: the queue is full", slog.String("board", played.Board))
	}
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
	if played := drained(s.played); len(played) > 0 {
		if err := s.store.Play(ctx, played); err != nil {
			s.logger.Error("failed to keep the matches' boards", slog.Int("matches", len(played)), slog.Any("error", err))
		}
	}
	if batch := drained(s.waiting); len(batch) > 0 {
		if err := s.store.Reach(ctx, batch); err != nil {
			s.logger.Error("failed to keep the funnel's steps", slog.Int("steps", len(batch)), slog.Any("error", err))
		}
	}
}

// drained is what waits in queue now.
func drained[T any](queue chan T) []T {
	var batch []T
	for {
		select {
		case item := <-queue:
			batch = append(batch, item)
		default:
			return batch
		}
	}
}
