package clashes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/inprocess_clash_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/postgres_clash_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/rpc_minigames_matches"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/rpc_planet_allegiance"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/rpc_planet_region"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/rpc_planet_tiles"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/rpc_progression_level"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/advance_clashes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/advance_clashes_usecase/log_advance_clashes"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/cancel_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/change_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/create_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/drain_clashes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/join_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/kick_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/leave_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/lock_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/mark_ready_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/mark_result_seen_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/set_bet_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/cancel_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/change_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/create_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_clash_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_my_allowance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_my_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_rules_handler/rules_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_seat_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_seat_handler/seat_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/join_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/kick_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/leave_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/list_clashes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/list_current_clashes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/list_my_ended_clashes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/lock_clash_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/mark_ready_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/mark_result_seen_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/save_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/set_bet_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules/postgres_rules_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules/usecases/save_rules_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/rules/usecases/save_rules_usecase/audit_save_rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "clashes"

var errOnAndTest = errors.New("clashes.enabled and clashes.test are one switch: on, or test, never both")

const (
	advanceEvery = time.Second
	// Longer than planet's transfer timeout of 4 s.
	stepTimeout = 30 * time.Second
	patience    = time.Second
)

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: config.Enabled || config.Test || config.drains(),
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config, props)
		},
	}
}

//nolint:funlen // the module's wiring, in one place.
func build(ctx context.Context, config Config, props cpbootstrap.Props) error {
	clock := cptime.SystemClock{}

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("the clashes ask planet for regions and lock and move tiles, progression for levels, and minigames for clashes: %w", err)
	}
	planet := planetv1connect.NewInternalServiceClient(internal, baseURL)
	progression := progressionv1connect.NewInternalServiceClient(internal, baseURL)
	minigames := minigamesv1connect.NewInternalServiceClient(internal, baseURL)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the clashes to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}
	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the clashes to redis: %w", err)
	}

	store, rulesStore, outbox := postgres_clash_store.New(db), postgres_rules_store.New(db), cpoutbox.New(db)
	feed := inprocess_clash_feed.New()
	clashes := clashtx.New(db, store, feed, outbox, clock)
	allegiances := rpc_planet_allegiance.New(planet)
	tiles := rpc_planet_tiles.New(planet)
	levels := rpc_progression_level.New(progression)
	var advance advance_clashes_usecase.Executor = advance_clashes_usecase.New(clashes,
		advance_clashes_usecase.Stores{Clashes: store, Rules: rulesStore, Outbox: outbox},
		advance_clashes_usecase.Ports{Planet: tiles, Matches: rpc_minigames_matches.New(minigames), Allegiances: allegiances},
		clock, advance_clashes_usecase.Limits{Step: stepTimeout, Patience: patience})
	advance = drain_clashes_usecase.New(clashes, store, advance, clock, stepTimeout, config.drained())
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, cpredis.CloseAfter(streams, props.Logger,
		advance_clashes_usecase.NewRunner(advanceEvery, log_advance_clashes.New(advance, props.Logger)),
		cpoutbox.NewRelay("clashes-outbox", db, streams, props.Logger))))
	if !config.Enabled && !config.Test {
		props.Logger.Info("clashes switched off: every clash is cancelled and its locks given back")
		return nil
	}

	limiter := cpratelimit.New("clashes-limiter", config.Calls, clock)
	props.Runners.Add(limiter)

	query := clashes_query.NewPostgresQuery(db)
	rulesQuery := rules_query.NewPostgresQuery(db)
	service := clashesv1controller.ClashService{
		GetClashRulesHandler:      get_clash_rules_handler.New(rulesQuery),
		ListCurrentClashesHandler: list_current_clashes_handler.New(query),
		GetMyClashHandler:         get_my_clash_handler.New(query),
		ListMyEndedClashesHandler: list_my_ended_clashes_handler.New(query),
		MarkResultSeenHandler:     mark_result_seen_handler.New(mark_result_seen_usecase.New(clashes)),
		GetMyAllowanceHandler:     get_my_allowance_handler.New(query, clock),
		CreateClashHandler: create_clash_handler.New(create_clash_usecase.New(clashes,
			create_clash_usecase.Stores{Rules: rulesStore, Allowances: store, Outbox: outbox},
			create_clash_usecase.Ports{
				Levels: levels, Allegiances: allegiances, Regions: rpc_planet_region.New(planet),
				Tiles: tiles,
			}, clock, config.opens())),
		JoinClashHandler: join_clash_handler.New(join_clash_usecase.New(clashes, rulesStore, store,
			join_clash_usecase.Ports{Allegiances: allegiances, Levels: levels}, clock)),
		LeaveClashHandler:      leave_clash_handler.New(leave_clash_usecase.New(clashes, clock)),
		SetBetHandler:          set_bet_handler.New(set_bet_usecase.New(clashes, store, rulesStore, tiles)),
		MarkReadyHandler:       mark_ready_handler.New(mark_ready_usecase.New(clashes, store, tiles)),
		KickPlayerHandler:      kick_player_handler.New(kick_player_usecase.New(clashes)),
		LockClashHandler:       lock_clash_handler.New(lock_clash_usecase.New(clashes)),
		ChangeClashHandler:     change_clash_handler.New(change_clash_usecase.New(clashes, rulesStore)),
		ListenForEventsHandler: listen_for_events_handler.New(feed, props.Server.StreamHeartbeat),
	}
	var interceptors []connect.Interceptor
	if config.Test {
		interceptors = append(interceptors, clashesv1controller.NewSessionReader(props.Sessions, clock),
			clashesv1controller.NewTesterGate(rulesStore))
		props.Logger.Info("clashes at test: only the rules' testers play, and no tile moves")
	}
	interceptors = append(interceptors, clashesv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
		clashesv1controller.NewLimitInterceptor(limiter))
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return clashesv1connect.NewClashServiceHandler(service, options...)
	}, interceptors...); err != nil {
		return fmt.Errorf("failed to mount clashes.v1.ClashService: %w", err)
	}

	if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return clashesv1connect.NewInternalServiceHandler(clashesv1controller.InternalService{
			GetSeatHandler: get_seat_handler.New(seat_query.NewPostgresQuery(db)),
		}, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount clashes.v1.InternalService: %w", err)
	}

	adminService := clashesv1controller.AdminService{
		GetRulesHandler:    get_rules_handler.New(rulesQuery),
		SaveRulesHandler:   save_rules_handler.New(audit_save_rules.New(save_rules_usecase.New(rulesStore), props.Logger)),
		ListClashesHandler: list_clashes_handler.New(query, clock),
		CancelClashHandler: cancel_clash_handler.New(cancel_clash_usecase.New(clashes, clock)),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return clashesv1connect.NewAdminServiceHandler(adminService, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount clashes.v1.AdminService: %w", err)
	}

	props.Logger.Info("clashes built", slog.String("schema", config.Database.Schema))
	return nil
}

type Config struct {
	Enabled  bool
	Test     bool
	Database cppg.Config
	Redis    cpredis.Config
	Calls    cpratelimit.Config
}

func (c Config) Validate() error {
	if c.Enabled && c.Test {
		return errOnAndTest
	}
	if !c.Enabled && !c.Test && !c.drains() {
		return nil
	}
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("clashes.database: %w", err)
	}
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("clashes.redis: %w", err)
	}
	return nil
}

func (c Config) drains() bool { return !c.Enabled && !c.Test && c.Database.Host != "" }

func (c Config) opens() clash.Kind {
	if c.Test {
		return clash.KindTest
	}
	return clash.KindReal
}

func (c Config) drained() []clash.Kind {
	switch {
	case c.Enabled:
		return []clash.Kind{clash.KindTest}
	case c.Test:
		return []clash.Kind{clash.KindReal}
	}
	return []clash.Kind{clash.KindReal, clash.KindTest}
}
