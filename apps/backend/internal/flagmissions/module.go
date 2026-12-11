package flagmissions

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1/flagmissionsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1/scoringv1connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/days/postgres_day_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/days/usecases/keep_day_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/inprocess_flag_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/log_grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/postgres_flag_day_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/rpc_planet_allegiance"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/rpc_planet_world"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/rpc_scoring_grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/rpc_scoring_standings"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/get_flag_mission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/record_flag_take_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/record_strike_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/get_flag_mission_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/get_rules_handler/rules_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/list_flag_days_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/list_flag_days_handler/flag_days_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/save_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/rules/postgres_rules_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/rules/usecases/save_rules_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/rules/usecases/save_rules_usecase/audit_save_rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/subscribers/day_started_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/subscribers/flag_mission_done_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/subscribers/flag_tiles_taken_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/subscribers/shields_struck_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "flagmissions"

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config, props)
		},
	}
}

func build(ctx context.Context, config Config, props cpbootstrap.Props) error {
	clock := cptime.SystemClock{}

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("the flag missions ask planet about the map, and scoring about the season and for the flags' points: %w", err)
	}
	planet := planetv1connect.NewInternalServiceClient(internal, baseURL)
	scoring := scoringv1connect.NewInternalServiceClient(internal, baseURL)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the flag missions to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the flag missions to redis: %w", err)
	}
	closeStores := func() {
		_ = streams.Close()
		_ = db.Close()
	}

	calendar := postgres_day_store.New(db)
	world, allegiances, outbox := rpc_planet_world.New(planet), rpc_planet_allegiance.New(planet), cpoutbox.New(db)
	flagDays := postgres_flag_day_store.New(db)
	flagRules := postgres_rules_store.New(db)
	briefing := flagmissions.NewBriefing(flagDays, calendar, world, rpc_scoring_standings.New(scoring, clock), allegiances, flagRules, clock)
	changes := inprocess_flag_feed.New()

	told, err := cpredis.Subscribe(ctx, streams, "flagmissions-days",
		log_subscriber.New(day_started_subscriber.New(keep_day_usecase.New(calendar)), props.Logger))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to subscribe to gamemaster.v1.DayStarted: %w", err)
	}
	// Both groups kept the names they had in the missions module, so they read on from where they were.
	takes, err := cpredis.SubscribeBatch(ctx, streams, "missions-flag-takes", log_subscriber.NewBatch(flag_tiles_taken_subscriber.New(
		record_flag_take_usecase.New(calendar, briefing, flagDays, db, outbox, changes),
	), props.Logger))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to subscribe to planet.v1.TilesTaken: %w", err)
	}
	strikes, err := cpredis.SubscribeBatch(ctx, streams, "missions-flag-strikes", log_subscriber.NewBatch(shields_struck_subscriber.New(
		record_strike_usecase.New(calendar, briefing, flagDays, db, outbox, changes),
	), props.Logger))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to subscribe to planet.v1.ShieldsStruck: %w", err)
	}
	points, err := cpredis.Subscribe(ctx, streams, "flagmissions-points", log_subscriber.New(
		flag_mission_done_subscriber.New(log_grants.New(rpc_scoring_grants.New(scoring), props.Logger)), props.Logger))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to subscribe to flagmissions.v1.FlagMissionDone: %w", err)
	}

	props.Runners.Add(cppg.CloseAfter(db, props.Logger, cpredis.CloseAfter(streams, props.Logger,
		told, takes, strikes, points, cpoutbox.NewRelay("flagmissions-outbox", db, streams, props.Logger))))

	getFlagMission := get_flag_mission_usecase.New(calendar, clock, briefing)
	service := flagmissionsv1controller.FlagMissionService{
		GetFlagMissionHandler: get_flag_mission_handler.New(getFlagMission),
		ListenForEventsHandler: listen_for_events_handler.New(
			listen_for_events_usecase.New(changes, getFlagMission, props.Server.StreamHeartbeat, listen_for_events_usecase.DefaultGap),
		),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return flagmissionsv1connect.NewFlagMissionServiceHandler(service, options...)
	}, flagmissionsv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
		flagmissionsv1controller.NewStreamSessionReader(props.Sessions, clock)); err != nil {
		return fmt.Errorf("failed to mount flagmissions.v1.FlagMissionService: %w", err)
	}

	adminService := flagmissionsv1controller.AdminService{
		ListFlagDaysHandler: list_flag_days_handler.New(flag_days_query.NewPostgresQuery(db, clock)),
		GetRulesHandler:     get_rules_handler.New(rules_query.NewPostgresQuery(db)),
		SaveRulesHandler: save_rules_handler.New(
			audit_save_rules.New(save_rules_usecase.New(flagRules), props.Logger),
		),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return flagmissionsv1connect.NewAdminServiceHandler(adminService, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount flagmissions.v1.AdminService: %w", err)
	}

	props.Logger.Info("flag missions built", slog.String("schema", config.Database.Schema))

	return nil
}

type Config struct {
	Database cppg.Config
	Redis    cpredis.Config
}

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("flagmissions.database: %w", err)
	}
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("flagmissions.redis: %w", err)
	}
	return nil
}
