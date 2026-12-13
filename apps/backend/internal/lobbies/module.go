package lobbies

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1/lobbiesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/cancel_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/create_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/get_lobby_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/get_my_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/join_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/kick_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/leave_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/list_battles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/list_lobbies_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lobbies_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/lock_lobby_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/mark_ready_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/rules_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/save_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobbiesv1controller/set_bet_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/inprocess_lobby_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/postgres_lobby_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/rpc_minigames_matches"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/rpc_planet_allegiance"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/rpc_planet_region"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/rpc_planet_tiles"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/rpc_progression_level"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/advance_lobbies_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/advance_lobbies_usecase/log_advance_lobbies"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/cancel_lobby_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/create_lobby_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/drain_lobbies_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/join_lobby_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/kick_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/leave_lobby_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lock_lobby_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/mark_ready_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/set_bet_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules/postgres_rules_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules/usecases/save_rules_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules/usecases/save_rules_usecase/audit_save_rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "lobbies"

// The reconciler's tick: a step of every lobby between its lock and its end.
const advanceEvery = time.Second

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: config.Enabled || config.drains(),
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
		return fmt.Errorf("the lobbies ask planet for regions and lock and move tiles, progression for levels, and minigames for battles: %w", err)
	}
	planet := planetv1connect.NewInternalServiceClient(internal, baseURL)
	progression := progressionv1connect.NewInternalServiceClient(internal, baseURL)
	minigames := minigamesv1connect.NewInternalServiceClient(internal, baseURL)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the lobbies to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}
	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the lobbies to redis: %w", err)
	}

	store, rulesStore, outbox := postgres_lobby_store.New(db), postgres_rules_store.New(db), cpoutbox.New(db)
	feed := inprocess_lobby_feed.New()
	lobbies := lobbytx.New(db, store, feed)
	allegiances := rpc_planet_allegiance.New(planet)
	tiles := rpc_planet_tiles.New(planet)
	var advance advance_lobbies_usecase.Executor = advance_lobbies_usecase.New(lobbies,
		advance_lobbies_usecase.Stores{Lobbies: store, Rules: rulesStore, Outbox: outbox},
		advance_lobbies_usecase.Ports{Planet: tiles, Matches: rpc_minigames_matches.New(minigames), Allegiances: allegiances},
		clock)
	if !config.Enabled {
		advance = drain_lobbies_usecase.New(lobbies, store, advance, clock)
	}
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, cpredis.CloseAfter(streams, props.Logger,
		advance_lobbies_usecase.NewRunner(advanceEvery, log_advance_lobbies.New(advance, props.Logger)),
		cpoutbox.NewRelay("lobbies-outbox", db, streams, props.Logger))))
	if !config.Enabled {
		props.Logger.Info("lobbies switched off: every lobby is cancelled and its locks given back")
		return nil
	}

	limiter := cpratelimit.New("lobbies-limiter", config.Calls, clock)
	props.Runners.Add(limiter)

	query := lobbies_query.NewPostgresQuery(db)
	rulesQuery := rules_query.NewPostgresQuery(db)
	service := lobbiesv1controller.LobbyService{
		GetLobbyRulesHandler: get_lobby_rules_handler.New(rulesQuery),
		ListLobbiesHandler:   list_lobbies_handler.New(query),
		GetMyLobbyHandler:    get_my_lobby_handler.New(query),
		CreateLobbyHandler: create_lobby_handler.New(create_lobby_usecase.New(lobbies,
			create_lobby_usecase.Stores{Rules: rulesStore, Allowances: store, Outbox: outbox},
			create_lobby_usecase.Ports{
				Levels: rpc_progression_level.New(progression), Allegiances: allegiances, Regions: rpc_planet_region.New(planet),
			}, clock)),
		JoinLobbyHandler:       join_lobby_handler.New(join_lobby_usecase.New(lobbies, rulesStore, store, allegiances, clock)),
		LeaveLobbyHandler:      leave_lobby_handler.New(leave_lobby_usecase.New(lobbies, clock)),
		SetBetHandler:          set_bet_handler.New(set_bet_usecase.New(lobbies, rulesStore, tiles)),
		MarkReadyHandler:       mark_ready_handler.New(mark_ready_usecase.New(lobbies)),
		KickPlayerHandler:      kick_player_handler.New(kick_player_usecase.New(lobbies)),
		LockLobbyHandler:       lock_lobby_handler.New(lock_lobby_usecase.New(lobbies)),
		ListenForEventsHandler: listen_for_events_handler.New(feed, props.Server.StreamHeartbeat),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return lobbiesv1connect.NewLobbyServiceHandler(service, options...)
	}, lobbiesv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
		lobbiesv1controller.NewLimitInterceptor(limiter)); err != nil {
		return fmt.Errorf("failed to mount lobbies.v1.LobbyService: %w", err)
	}

	adminService := lobbiesv1controller.AdminService{
		GetRulesHandler:    get_rules_handler.New(rulesQuery),
		SaveRulesHandler:   save_rules_handler.New(audit_save_rules.New(save_rules_usecase.New(rulesStore), props.Logger)),
		ListBattlesHandler: list_battles_handler.New(query, clock),
		CancelLobbyHandler: cancel_lobby_handler.New(cancel_lobby_usecase.New(lobbies, clock)),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return lobbiesv1connect.NewAdminServiceHandler(adminService, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount lobbies.v1.AdminService: %w", err)
	}

	props.Logger.Info("lobbies built", slog.String("schema", config.Database.Schema))
	return nil
}

type Config struct {
	// Off by default: no lobby call is served, and nothing locks a tile. Off with a database, the reconciler still runs
	// and cancels every lobby, so a switch turned off never leaves a bet's tiles locked.
	Enabled bool
	// The lobbies, their bets' locks, the rules document, and the outbox of what is told of them.
	Database cppg.Config
	// Where it tells a lobby opened and a battle ended, for the chat.
	Redis cpredis.Config
	// The calls that change a lobby an account and an address may make; cpratelimit's defaults when empty.
	Calls cpratelimit.Config
}

func (c Config) Validate() error {
	if !c.Enabled && !c.drains() {
		return nil
	}
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("lobbies.database: %w", err)
	}
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("lobbies.redis: %w", err)
	}
	return nil
}

// drains: the switch is off, and the database of lobbies it may have left is known.
func (c Config) drains() bool { return !c.Enabled && c.Database.Host != "" }
