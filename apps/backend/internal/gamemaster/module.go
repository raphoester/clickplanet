package gamemaster

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1/antibotv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1/bonusesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/boxes/v1/boxesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1/missionsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/quizzes/v1/quizzesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1/scoringv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/arena_finished_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/postgres_arena_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/rpc_planet_arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/end_finished_battle_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/end_finished_battle_usecase/log_end_finished_battle"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/judge_battles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/judge_battles_usecase/log_judge_battles"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/play_arenas_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/play_arenas_usecase/log_play_arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/add_entry_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/add_season_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/delete_entry_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/delete_season_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/edit_entry_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/edit_season_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_battle_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_battle_handler/battle_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_battle_status_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_schedule_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_schedule_handler/schedule_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_replay_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_replay_handler/season_replay_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_totals_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_totals_handler/season_totals_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_seasons_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_seasons_handler/seasons_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_timeline_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_turn_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_turn_handler/turn_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/listen_for_events_handler/inprocess_turn_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/listen_for_events_handler/inprocess_turn_feed/log_turn_reader"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/moves_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/outbox_moment_events"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/postgres_moment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/rpc_scoring_books"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/usecases/play_maps_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/usecases/play_plan_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/usecases/play_plan_usecase/log_play_plan"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/usecases/play_scoring_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/usecases/play_scoring_usecase/log_play_scoring"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/usecases/tell_starts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments/usecases/tell_starts_usecase/log_tell_starts"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/postgres_replay_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/rpc_planet_histories"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/s3_replay_bucket"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/usecases/build_replays_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/usecases/build_replays_usecase/log_build_replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/postgres_entry_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_antibot_rule_sets"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_bonuses_rule_sets"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_boxes_rule_sets"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_missions_rule_sets"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_planet_rule_sets"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_quizzes_rule_sets"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_rule_set_plays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_rule_set_plays/log_rule_set_plays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/add_entry_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/add_entry_usecase/audit_add_entry"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/delete_entry_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/delete_entry_usecase/audit_delete_entry"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/edit_entry_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/edit_entry_usecase/audit_edit_entry"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/play_schedule_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/usecases/play_schedule_usecase/log_play_schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/uuid_id_provider"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/postgres_season_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/rpc_planet_resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/usecases/add_season_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/usecases/add_season_usecase/audit_add_season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/usecases/delete_season_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/usecases/delete_season_usecase/audit_delete_season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/usecases/edit_season_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/usecases/edit_season_usecase/audit_edit_season"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/usecases/play_resets_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season/usecases/play_resets_usecase/log_play_resets"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/totals/postgres_totals_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/totals/rpc_planet_totals"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/totals/usecases/keep_totals_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/totals/usecases/keep_totals_usecase/log_keep_totals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	moduleName    = "gamemaster"
	scheduleCheck = time.Second
	// callAgain is how long a call that got no answer waits before it is made again.
	callAgain = time.Minute
	// Each build reads a season of planet's ledger: one that failed is tried again this much later.
	replaysCheck  = 10 * time.Minute
	bucketTimeout = 10 * time.Second

	defaultArenaFinishGrace = 30 * time.Second
)

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config.withDefaults(), props)
		},
	}
}

func build(ctx context.Context, config Config, props cpbootstrap.Props) error {
	clock := cptime.SystemClock{}
	cutoff := season.Cutoff(config.DailyCutoff)

	files, err := cps3.New(config.Replays.bucket(), clock, bucketClient())
	if err != nil {
		return fmt.Errorf("failed to build the bucket of the season replays: %w", err)
	}
	snapshots := s3_replay_bucket.New(files)

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("the gamemaster module calls planet, the antibot, the boxes, the bonuses, the quizzes, the missions and scoring: %w",
			err)
	}
	planet := planetv1connect.NewInternalServiceClient(internal, baseURL)
	antibot := antibotv1connect.NewInternalServiceClient(internal, baseURL)
	boxes := boxesv1connect.NewInternalServiceClient(internal, baseURL)
	bonuses := bonusesv1connect.NewInternalServiceClient(internal, baseURL)
	quizzes := quizzesv1connect.NewInternalServiceClient(internal, baseURL)
	missions := missionsv1connect.NewInternalServiceClient(internal, baseURL)
	keepers := []schedule.Keeper{
		rpc_planet_rule_sets.New(planet), rpc_antibot_rule_sets.New(antibot), rpc_bonuses_rule_sets.New(bonuses),
		rpc_quizzes_rule_sets.New(quizzes), rpc_boxes_rule_sets.New(boxes), rpc_missions_rule_sets.New(missions),
	}

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the gamemaster module to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the gamemaster module to redis: %w", err)
	}

	// Every schedule change (including an arena finishing early) shares this lock.
	edits := &sync.RWMutex{}
	entries := postgres_entry_store.New(db, edits)
	seasons := postgres_season_store.New(db, edits)
	heard := postgres_moment_store.New(db)
	judged := postgres_arena_store.New(db)
	planner := moments.NewPlanner(seasons, entries, heard, judged, cutoff, clock)
	ruleSchedule := play_schedule_usecase.NewRunner(scheduleCheck, log_play_schedule.New(
		play_schedule_usecase.New(entries, seasons, planner,
			log_rule_set_plays.New(rpc_rule_set_plays.New(planet, antibot, boxes, bonuses, quizzes, missions), props.Logger), clock, callAgain),
		props.Logger))
	told := outbox_moment_events.New(cpoutbox.New(db))
	scoring := rpc_scoring_books.New(scoringv1connect.NewInternalServiceClient(internal, baseURL))
	arenas := rpc_planet_arenas.New(planet)
	planPlay := play_plan_usecase.NewRunner("gamemaster-plan", scheduleCheck, log_play_plan.New(play_plan_usecase.New(planner,
		log_judge_battles.New(judge_battles_usecase.New(judged, arenas, clock), props.Logger),
		log_play_scoring.New(play_scoring_usecase.New(heard, scoring, told, db, clock, callAgain), props.Logger),
		log_tell_starts.New(tell_starts_usecase.New(heard, told, db, clock), props.Logger),
	), props.Logger))
	mapsPlay := play_plan_usecase.NewRunner("gamemaster-maps", scheduleCheck, log_play_plan.New(play_maps_usecase.New(planner,
		log_play_resets.New(play_resets_usecase.New(heard, rpc_planet_resets.New(planet), clock, callAgain), props.Logger),
		log_play_arenas.New(play_arenas_usecase.New(judged, arenas, clock, callAgain), props.Logger),
	), props.Logger))

	finishes, err := cpredis.Subscribe(ctx, streams, "gamemaster-arena-finishes", arena_finished_subscriber.New(
		log_end_finished_battle.New(end_finished_battle_usecase.New(planner, entries, clock, config.ArenaFinishGrace), props.Logger)))
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe to planet.v1.ArenaFinished: %w", err)
	}

	turns := turn_query.NewPostgresQuery(db, clock, cutoff)
	turnFeed := inprocess_turn_feed.New(log_turn_reader.New(turns, props.Logger))
	runners := []cpbootstrap.Runner{turnFeed, cpredis.CloseAfter(streams, props.Logger,
		ruleSchedule, planPlay, mapsPlay, cpoutbox.NewRelay("gamemaster-outbox", db, streams, props.Logger), finishes)}
	runners = append(runners, keep_totals_usecase.NewRunner(replaysCheck, log_keep_totals.New(keep_totals_usecase.New(
		planner, postgres_totals_store.New(db), rpc_planet_totals.New(planet)), props.Logger)))
	if config.Replays.Enabled {
		runners = append(runners, build_replays_usecase.NewRunner(replaysCheck, log_build_replays.New(build_replays_usecase.New(
			planner, postgres_replay_store.New(db), rpc_planet_histories.New(planet), snapshots), props.Logger)))
	}
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, runners...))

	admin := gamemasterv1controller.AdminService{
		GetScheduleHandler: get_schedule_handler.New(schedule_query.NewPostgresQuery(db, clock)),
		AddEntryHandler: add_entry_handler.New(audit_add_entry.New(
			add_entry_usecase.New(entries, planner, keepers, uuid_id_provider.Provider{}, clock), props.Logger)),
		EditEntryHandler: edit_entry_handler.New(audit_edit_entry.New(
			edit_entry_usecase.New(entries, planner, keepers, clock), props.Logger)),
		DeleteEntryHandler: delete_entry_handler.New(audit_delete_entry.New(
			delete_entry_usecase.New(entries, clock), props.Logger)),
		GetSeasonsHandler: get_seasons_handler.New(seasons_query.NewPostgresQuery(db, clock, cutoff)),
		AddSeasonHandler: add_season_handler.New(audit_add_season.New(
			add_season_usecase.New(seasons, entries, keepers, cutoff, clock), props.Logger)),
		EditSeasonHandler: edit_season_handler.New(audit_edit_season.New(
			edit_season_usecase.New(seasons, entries, keepers, cutoff, clock), props.Logger)),
		DeleteSeasonHandler: delete_season_handler.New(audit_delete_season.New(
			delete_season_usecase.New(seasons, clock), props.Logger)),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return gamemasterv1connect.NewAdminServiceHandler(admin, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount gamemaster.v1.AdminService: %w", err)
	}

	internalService := gamemasterv1controller.InternalService{
		GetBattleHandler:       get_battle_handler.New(battle_query.NewPostgresQuery(db)),
		GetBattleStatusHandler: get_battle_status_handler.New(turns),
		GetTimelineHandler:     get_timeline_handler.New(turns),
	}
	if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return gamemasterv1connect.NewInternalServiceHandler(internalService, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount gamemaster.v1.InternalService: %w", err)
	}

	public := gamemasterv1controller.GamemasterService{
		MovesHandler:           moves_handler.New(planner, planet, clock, edits),
		GetTurnHandler:         get_turn_handler.New(turns),
		ListenForEventsHandler: listen_for_events_handler.New(turnFeed, props.Server.StreamHeartbeat),
		GetSeasonTotalsHandler: get_season_totals_handler.New(season_totals_query.NewPostgresQuery(db, seasons, planet, clock)),
		GetSeasonReplayHandler: get_season_replay_handler.New(
			season_replay_query.NewPostgresQuery(db, snapshots), props.Logger),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return gamemasterv1controller.NewGamemasterServiceHandler(public, options...)
	}, gamemasterv1controller.NewCacheInterceptor(), moves_handler.Sessions(props.Sessions, clock)); err != nil {
		return fmt.Errorf("failed to mount gamemaster.v1.GamemasterService: %w", err)
	}

	props.Logger.Info("gamemaster built", slog.Duration("daily_cutoff", config.DailyCutoff),
		slog.String("schema", config.Database.Schema))

	return nil
}

type Config struct {
	// DailyCutoff is the time of day, UTC, every day of a season ends at.
	DailyCutoff time.Duration
	// ArenaFinishGrace is how long a battle runs on after its arena finished (30s when unset).
	ArenaFinishGrace time.Duration
	Database         cppg.Config
	Redis            cpredis.Config
	Replays          ReplaysConfig
}

// ReplaysConfig is off: no replay is built, and GetSeasonReplay answers NotFound.
type ReplaysConfig struct {
	Enabled bool
	Bucket  cps3.Config
}

func (c ReplaysConfig) bucket() cps3.Config {
	if !c.Enabled {
		return cps3.Config{}
	}
	return c.Bucket
}

// A snapshot goes out as fast as its caller reads it: no limit on the whole call, only on the bucket's first answer.
func bucketClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone() //nolint:forcetypeassert // net/http's own.
	transport.ResponseHeaderTimeout = bucketTimeout
	return &http.Client{Transport: transport}
}

func (c Config) withDefaults() Config {
	if c.ArenaFinishGrace <= 0 {
		c.ArenaFinishGrace = defaultArenaFinishGrace
	}
	return c
}

func (c Config) Validate() error {
	if err := season.Cutoff(c.DailyCutoff).Check(); err != nil {
		return fmt.Errorf("gamemaster.dailyCutoff: %w", err)
	}
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("gamemaster.database: %w", err)
	}
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("gamemaster.redis: %w", err)
	}
	if c.Replays.Enabled {
		if err := c.Replays.Bucket.Validate(); err != nil {
			return fmt.Errorf("gamemaster.replays.bucket: %w", err)
		}
	}
	return nil
}
