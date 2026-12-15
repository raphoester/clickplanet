package minigames

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loopmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame/log_minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/get_match_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/join_practice_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/leave_practice_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/play_match_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/send_inputs_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/send_loop_inputs_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/stop_match_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/watch_match_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches/rpc_planet_ground"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/practice"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/practice/rpc_planet_flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "minigames"

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config, props, planes.DefaultRules(), loops.DefaultRules())
		},
	}
}

func build(
	ctx context.Context, config Config, props cpbootstrap.Props, planeRules planes.Rules, loopRules loops.Rules,
) error {
	config = config.withDefaults()
	clock := cptime.SystemClock{}

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("the minigames module asks planet for a province's ground and playable flags: %w", err)
	}
	planet := planetv1connect.NewInternalServiceClient(internal, baseURL)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the minigames module to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	hub := live.NewHub()
	matches := planematches.New(rpc_planet_ground.New(planet), hub, planeRules, clock)
	loopMatches := loopmatches.New(rpc_planet_ground.New(planet), hub, loopRules, clock)
	roomConfig := practice.Config{
		Enabled:    config.Practice.Enabled,
		Province:   minigame.Province{Board: config.Practice.Board, ID: config.Practice.Province},
		StartDelay: config.Practice.StartDelay,
	}
	playing := practice.AnyOf{matches, loopMatches}
	room := practice.New(roomConfig, log_minigame.New(matches, string(records.Planes), props.Logger), records.Planes,
		records.NewPostgresStore(db), rpc_planet_flags.New(planet), playing, hub, clock)
	loopRoom := practice.New(roomConfig, log_minigame.New(loopMatches, string(records.Loops), props.Logger), records.Loops,
		records.NewPostgresStore(db), rpc_planet_flags.New(planet), playing, hub, clock)
	bookings := booked.New([]booked.Game{
		{Kind: records.Planes, Minigame: log_minigame.New(matches, string(records.Planes), props.Logger), Matches: matches},
		{Kind: records.Loops, Minigame: log_minigame.New(loopMatches, string(records.Loops), props.Logger), Matches: loopMatches},
	}, records.NewPostgresStore(db), practice.Rooms{room, loopRoom}, clock)
	props.Runners.Add(cppg.CloseAfter(db, props.Logger,
		room.Runner(func(err error) {
			props.Logger.Error("a practice match failed", slog.Any("error", err))
		}),
		loopRoom.Runner(func(err error) {
			props.Logger.Error("a practice loop match failed", slog.Any("error", err))
		}),
		bookings.Runner(func(err error) {
			props.Logger.Error("a booked match failed", slog.Any("error", err))
		}),
	))
	if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return minigamesv1connect.NewInternalServiceHandler(minigamesv1controller.InternalService{
			PlayMatchHandler: play_match_handler.New(bookings),
			GetMatchHandler:  get_match_handler.New(bookings),
			StopMatchHandler: stop_match_handler.New(bookings),
		}, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount minigames.v1.InternalService: %w", err)
	}
	inputs := cpratelimit.New("minigames-input-limiter", config.Inputs, clock)
	seats := cpratelimit.New("minigames-seat-limiter", config.Seats, clock)
	watches := cpratelimit.New("minigames-watch-limiter", config.Watch.Opens, clock)
	props.Runners.Add(inputs)
	props.Runners.Add(seats)
	props.Runners.Add(watches)

	service := minigamesv1controller.MinigameService{
		JoinPracticeHandler:   join_practice_handler.New(room, loopRoom),
		LeavePracticeHandler:  leave_practice_handler.New(room, loopRoom),
		SendInputsHandler:     send_inputs_handler.New(matches),
		SendLoopInputsHandler: send_loop_inputs_handler.New(loopMatches),
		ListenForEventsHandler: listen_for_events_handler.New(hub, listen_for_events_handler.Rooms{Planes: room, Loops: loopRoom},
			matches, loopMatches, props.Server.StreamHeartbeat),
		WatchMatchHandler: watch_match_handler.New(hub, matches, loopMatches,
			live.Caps{
				PerMatch: config.Watch.PerMatch, Total: config.Watch.Total,
				PerAccount: config.Watch.PerAccount, PerScope: config.Watch.PerAddress,
			}, props.Server.StreamHeartbeat),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return minigamesv1connect.NewMinigameServiceHandler(service, options...)
	}, minigamesv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
		minigamesv1controller.NewLimitInterceptor(inputs, seats, watches),
		minigamesv1controller.NewStreamSessionReader(props.Sessions, clock)); err != nil {
		return fmt.Errorf("failed to mount minigames.v1.MinigameService: %w", err)
	}

	props.Logger.Info("minigames built", slog.String("schema", config.Database.Schema),
		slog.Bool("practice", config.Practice.Enabled))
	return nil
}
