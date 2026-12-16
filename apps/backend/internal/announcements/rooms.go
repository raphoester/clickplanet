package announcements

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_room_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

// A clash's room hears each of its facts on a group of its own: a fact added later is one more subscription here.
func subscribeClashRooms(
	ctx context.Context,
	streams *cpredis.Streams,
	useCase clash_room_subscriber.UseCase,
	logger *slog.Logger,
) ([]cpbootstrap.Runner, error) {
	const group = "chat-announcements-clash-rooms-"
	var runners []cpbootstrap.Runner
	keep := func(fact string, runner cpbootstrap.Runner, err error) error {
		if err != nil {
			return fmt.Errorf("failed to subscribe a clash's room to its %s facts: %w", fact, err)
		}
		runners = append(runners, runner)
		return nil
	}

	runner, err := cpredis.Subscribe(ctx, streams, group+"opened",
		log_subscriber.New(clash_room_subscriber.NewOpened(useCase), logger))
	if err := keep("opened", runner, err); err != nil {
		return nil, err
	}
	runner, err = cpredis.Subscribe(ctx, streams, group+"joined",
		log_subscriber.New(clash_room_subscriber.NewJoined(useCase), logger))
	if err := keep("joined", runner, err); err != nil {
		return nil, err
	}
	runner, err = cpredis.Subscribe(ctx, streams, group+"left",
		log_subscriber.New(clash_room_subscriber.NewLeft(useCase), logger))
	if err := keep("left", runner, err); err != nil {
		return nil, err
	}
	runner, err = cpredis.Subscribe(ctx, streams, group+"kicked",
		log_subscriber.New(clash_room_subscriber.NewKicked(useCase), logger))
	if err := keep("kicked", runner, err); err != nil {
		return nil, err
	}
	runner, err = cpredis.Subscribe(ctx, streams, group+"bets",
		log_subscriber.New(clash_room_subscriber.NewBetChanged(useCase), logger))
	if err := keep("bets", runner, err); err != nil {
		return nil, err
	}
	runner, err = cpredis.Subscribe(ctx, streams, group+"rules",
		log_subscriber.New(clash_room_subscriber.NewRulesChanged(useCase), logger))
	if err := keep("rules", runner, err); err != nil {
		return nil, err
	}
	runner, err = cpredis.Subscribe(ctx, streams, group+"locked",
		log_subscriber.New(clash_room_subscriber.NewLocked(useCase), logger))
	if err := keep("locked", runner, err); err != nil {
		return nil, err
	}
	runner, err = cpredis.Subscribe(ctx, streams, group+"ended",
		log_subscriber.New(clash_room_subscriber.NewEnded(useCase), logger))
	if err := keep("ended", runner, err); err != nil {
		return nil, err
	}
	return runners, nil
}
