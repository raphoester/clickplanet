package removals

import (
	"context"
	"log/slog"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/feed"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
)

type Store interface {
	RemovalsAfter(ctx context.Context, seq int64) ([]message.Removal, error)
}

type Feed interface {
	Publish(update feed.Update)
}

type Runner struct {
	store    Store
	feed     Feed
	interval time.Duration
	logger   *slog.Logger
}

func NewRunner(store Store, feed Feed, interval time.Duration, logger *slog.Logger) Runner {
	return Runner{store: store, feed: feed, interval: interval, logger: logger}
}

func (Runner) Name() string {
	return "chat removals"
}

func (r Runner) Run(ctx context.Context) {
	told := r.Tell(ctx, Told{})
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			told = r.Tell(ctx, told)
		}
	}
}

type Told struct {
	seq    int64
	caught bool
}

func (r Runner) Tell(ctx context.Context, told Told) Told {
	removed, err := r.store.RemovalsAfter(ctx, told.seq)
	if err != nil {
		r.logger.Error("failed to read the chat's removals, retrying next time", slog.Any("error", err))
		return told
	}
	for _, removal := range removed {
		if told.caught {
			r.feed.Publish(feed.MessageRemoved(removal.Room, removal.Message))
			r.logger.Warn("chat message removed",
				slog.String("message", removal.Message.String()), slog.String("room", removal.Room.String()))
		}
		told.seq = removal.Seq
	}
	told.caught = true
	return told
}
