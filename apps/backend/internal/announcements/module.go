package announcements

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1/chatv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1/playerv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1/scoringv1connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/rpc_chat_poster"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/rpc_chat_rooms"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/rpc_player_names"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/rpc_scoring_results"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_bomb_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_champion_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_fact_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_rally_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_round_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/battle_ended_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/board_switched_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/bomb_landed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_ended_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_opened_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/day_ended_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/flag_knocked_out_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/flag_mission_done_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/fortified_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/rally_called_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/season_ended_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/tiles_moved_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

const moduleName = "announcements"

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config, props)
		},
	}
}

// The groups keep the names they had in the chat, so each reads on from where the chat's left off: a new name would
// read its stream again from its start.
func build(ctx context.Context, config Config, props cpbootstrap.Props) error {
	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("the announcements ask scoring who won, player who acted and the chat to post: %w", err)
	}
	chat := rpc_chat_poster.New(chatv1connect.NewInternalServiceClient(internal, baseURL))
	names := rpc_player_names.New(playerv1connect.NewInternalServiceClient(internal, baseURL))
	results := rpc_scoring_results.New(scoringv1connect.NewInternalServiceClient(internal, baseURL))

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the announcements to redis: %w", err)
	}

	bombs, err := cpredis.Subscribe(ctx, streams, "chat-announcements-bombs",
		log_subscriber.New(bomb_landed_subscriber.New(announce_bomb_usecase.New(names, chat)), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to planet.v1.BombLanded: %w", err)
	}

	fortifies, err := cpredis.Subscribe(ctx, streams, "chat-announcements-fortifies",
		log_subscriber.New(fortified_subscriber.New(chat), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to planet.v1.Fortified: %w", err)
	}

	knockOuts, err := cpredis.Subscribe(ctx, streams, "chat-announcements-knock-outs",
		log_subscriber.New(flag_knocked_out_subscriber.New(chat), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to planet.v1.FlagKnockedOut: %w", err)
	}

	switches, err := cpredis.Subscribe(ctx, streams, "chat-announcements-board-switches",
		log_subscriber.New(board_switched_subscriber.New(chat), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to planet.v1.BoardSwitched: %w", err)
	}

	rallies, err := cpredis.Subscribe(ctx, streams, "chat-announcements-rallies",
		log_subscriber.New(rally_called_subscriber.New(announce_rally_usecase.New(names, chat)), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to planet.v1.RallyCalled: %w", err)
	}

	moves, err := cpredis.Subscribe(ctx, streams, "chat-announcements-moves",
		log_subscriber.New(tiles_moved_subscriber.New(announce_move_usecase.New(names, chat)), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to planet.v1.TilesMoved: %w", err)
	}

	// The flag missions tell their missions done since 2026-12-02: the group handles what the missions module's stream
	// held first.
	flagMissions, err := cpredis.SubscribeMoved(ctx, streams, "missions.v1.FlagMissionDone", "chat-announcements-flag-missions",
		log_subscriber.New(flag_mission_done_subscriber.New(chat), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to flagmissions.v1.FlagMissionDone: %w", err)
	}

	days, err := cpredis.Subscribe(ctx, streams, "chat-announcements-days",
		log_subscriber.New(day_ended_subscriber.New(announce_round_usecase.New(results, chat)), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to gamemaster.v1.DayEnded: %w", err)
	}

	battles, err := cpredis.Subscribe(ctx, streams, "chat-announcements-battles",
		log_subscriber.New(battle_ended_subscriber.New(announce_round_usecase.New(results, chat)), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to gamemaster.v1.BattleEnded: %w", err)
	}

	champions, err := cpredis.Subscribe(ctx, streams, "chat-announcements-champions",
		log_subscriber.New(season_ended_subscriber.New(announce_champion_usecase.New(results, chat)), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to gamemaster.v1.SeasonEnded: %w", err)
	}

	clashesOpened, err := cpredis.Subscribe(ctx, streams, "chat-announcements-clashes-opened",
		log_subscriber.New(clash_opened_subscriber.New(announce_clash_usecase.New(names, chat)), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to clashes.v1.ClashOpened: %w", err)
	}

	clashesEnded, err := cpredis.Subscribe(ctx, streams, "chat-announcements-clashes-ended",
		log_subscriber.New(clash_ended_subscriber.New(chat), props.Logger))
	if err != nil {
		_ = streams.Close()
		return fmt.Errorf("failed to subscribe to clashes.v1.ClashEnded: %w", err)
	}

	rooms, err := subscribeClashRooms(ctx, streams, announce_clash_fact_usecase.New(names, chat,
		rpc_chat_rooms.New(chatv1connect.NewInternalServiceClient(internal, baseURL))), props.Logger)
	if err != nil {
		_ = streams.Close()
		return err
	}

	// Not a closer: closers run before the runners stop, and the runners use the client.
	props.Runners.Add(cpredis.CloseAfter(streams, props.Logger, append([]cpbootstrap.Runner{
		bombs, fortifies, knockOuts, switches, rallies, moves, flagMissions, days, battles, champions, clashesOpened, clashesEnded,
	}, rooms...)...))

	props.Logger.Info("announcements built")

	return nil
}

type Config struct {
	Redis cpredis.Config
}

func (c Config) Validate() error {
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("announcements.redis: %w", err)
	}
	return nil
}
