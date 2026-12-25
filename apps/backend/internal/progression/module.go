package progression

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1/bonusesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1/playerv1connect"
	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1/scoringv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts/rpc_player_accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/departures/postgres_departure_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/departures/usecases/decide_departure_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/departures/usecases/forget_departure_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales/postgres_fight_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales/rpc_scoring_finales"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales/usecases/forget_fights_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales/usecases/record_finale_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/inprocess_level_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/outbox_level_events"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/postgres_level_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/rpc_bonuses_levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/rpc_bonuses_levels/log_bonuses_levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/usecases/forget_level_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/usecases/raise_level_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/usecases/reconcile_levels_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/usecases/reconcile_levels_usecase/audit_reconcile_levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/nameplates/postgres_nameplate_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/nameplates/usecases/forget_nameplate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/nameplates/usecases/keep_nameplate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/admin_get_progress_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/admin_get_progress_handler/admin_progress_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/backfill_days_played_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/backfill_takes_by_country_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/forgive_missed_day_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_badges_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_badges_handler/badges_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_level_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_level_handler/level_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_progress_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_progress_handler/progress_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_rules_handler/rule_sets_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_stats_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_stats_handler/stats_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_takes_by_country_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_takes_by_country_handler/takes_by_country_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_titles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_titles_handler/titles_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/grant_freezes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/grant_season_top_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/inprocess_level_scale"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/inprocess_title_catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_days_played_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_days_played_handler/days_played_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_level_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_level_handler/level_kept_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_streak_repair_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_streak_repair_handler/streak_repair_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_grant_freezes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_repair_streak_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/reconcile_levels_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/reconcile_titles_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/save_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/wear_title_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/postgres_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/rpc_planet_play_days"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/backfill_days_played_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/backfill_days_played_usecase/audit_backfill_days_played"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/forget_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/forgive_missed_day_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/forgive_missed_day_usecase/audit_forgive_missed_day"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase/audit_grant_freezes"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/repair_streak_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/bomb_landed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/box_claimed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/fortified_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/kinds_unlocked_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/level_raised_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/message_sent_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/missions_done_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/missions_paid_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/player_created_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/player_leaving_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/player_returned_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/quiz_answered_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/season_ended_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/stats_changed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/takes_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/tiles_taken_by_country_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/tiles_taken_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/void_played_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/void_struck_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/rpc_planet_account_takes"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/backfill_takes_by_country_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/backfill_takes_by_country_usecase/audit_backfill_takes_by_country"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/forget_takes_by_country_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/inprocess_title_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/postgres_title_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/award_titles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/award_titles_usecase/notifying_award_titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/forget_titles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/grant_season_top_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/grant_season_top_usecase/audit_grant_season_top"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/reconcile_titles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/reconcile_titles_usecase/audit_reconcile_titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/wearing"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/wearing/postgres_worn_title_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/wearing/usecases/forget_worn_title_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/wearing/usecases/wear_title_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "progression"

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
		return fmt.Errorf("the progression module asks player about accounts, planet about takes and days played, scoring about finales and the bonuses to keep unlocks and pay level-ups: %w", err)
	}
	accounts := rpc_player_accounts.New(playerv1connect.NewInternalServiceClient(internal, baseURL))
	planet := planetv1connect.NewInternalServiceClient(internal, baseURL)
	playDays := rpc_planet_play_days.New(planet)
	scoring := rpc_scoring_finales.New(scoringv1connect.NewInternalServiceClient(internal, baseURL))
	bonuses := log_bonuses_levels.New(rpc_bonuses_levels.New(bonusesv1connect.NewInternalServiceClient(internal, baseURL)), props.Logger)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the progression module to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the progression module to redis: %w", err)
	}

	ruleParts := cprules.Parts[*progressionv1.Rules]{stats.Part}
	ruleSets := cprules.NewPostgresStore(db, ruleParts)
	inForce := cprules.NewInForce[*progressionv1.Rules](clock)
	playRules := cprules.NewLoggedPlay(cprules.NewPlayUseCase(ruleSets, cprules.NewPostgresChoices(db), inForce, nil),
		props.Logger, cprules.PlayLog{Taken: "progression rules in force", Failed: "failed to play the progression rules"})
	if _, _, err := playRules.Execute(ctx); err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("failed to play the progression rules postgres keeps: %w", err)
	}

	statsStore := postgres_stats_store.New(db)
	fightStore := postgres_fight_store.New(db)
	titleStore := postgres_title_store.New(db)
	wornTitleStore := postgres_worn_title_store.New(db)
	nameplateStore := postgres_nameplate_store.New(db)
	departureStore := postgres_departure_store.New(db)
	levelStore := postgres_level_store.New(db)
	takesByCountry := takes_by_country.NewPostgresProjection(db)
	takesByCountryRead := takes_by_country_query.NewPostgresQuery(db)
	levelBook := levels.NewBook(db, levelStore, outbox_level_events.New(cpoutbox.New(db)))

	careers := titles.NewCareers(accounts, fightStore)
	catalog := titles.NewCatalog()
	titleBook := titles.NewBook(titleStore, catalog)
	titleFeed := inprocess_title_feed.New()
	award := notifying_award_titles.New(award_titles_usecase.New(statsStore, careers, titleBook, clock), titleFeed)
	wardrobe := wearing.NewWardrobe(wornTitleStore, titleBook, catalog)
	titleCards := inprocess_title_catalog.New(catalog)
	levelBars := inprocess_level_scale.New(levels.Scale{})
	levelFeed := inprocess_level_feed.New()
	recordStats := record_stats_usecase.New(statsStore, streams)
	decideDeparture := decide_departure_usecase.New(departureStore)
	raiseLevel := raise_level_usecase.New(statsStore, accounts, levelBook, levelFeed, clock)

	var subscribeErr error
	subscribed := func(runner cpbootstrap.Runner, err error) cpbootstrap.Runner {
		subscribeErr = errors.Join(subscribeErr, err)
		return runner
	}
	runners := []cpbootstrap.Runner{
		subscribed(cpredis.SubscribeBatch(ctx, streams, "player-stats", log_subscriber.NewBatch(tiles_taken_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "player-stats-messages", log_subscriber.New(message_sent_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "player-stats-bombs", log_subscriber.New(bomb_landed_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "player-stats-fortifies", log_subscriber.New(fortified_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-stats-void", log_subscriber.New(void_struck_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-stats-void-days", log_subscriber.New(void_played_subscriber.New(recordStats), props.Logger))),
		// The boxes tell catches since 2026-11-15, and the quizzes answers since 2026-11-13: each group handles what the
		// bonuses module's stream held first.
		subscribed(cpredis.SubscribeMoved(ctx, streams, "bonuses.v1.BonusClaimed", "player-stats-bonuses",
			log_subscriber.New(box_claimed_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.SubscribeMoved(ctx, streams, "bonuses.v1.QuizAnswered", "player-stats-quizzes",
			log_subscriber.New(quiz_answered_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "player-stats-missions", log_subscriber.New(missions_paid_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-stats-missions-done", log_subscriber.New(missions_done_subscriber.New(recordStats), props.Logger))),
		subscribed(cpredis.SubscribeBatch(ctx, streams, "progression-takes-by-country", log_subscriber.NewBatch(tiles_taken_by_country_subscriber.New(takesByCountry), props.Logger))),
		subscribed(cpredis.SubscribeBatch(ctx, streams, "progression-takes-by-country-reverts", log_subscriber.NewBatch(takes_forgotten_subscriber.New(takesByCountry), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "player-titles", log_subscriber.New(stats_changed_subscriber.New(award), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-levels", log_subscriber.New(stats_changed_subscriber.New(raiseLevel), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "player-finale-fights", log_subscriber.New(season_ended_subscriber.New(record_finale_usecase.New(scoring, fightStore, award)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-nameplates", log_subscriber.New(player_created_subscriber.New(keep_nameplate_usecase.New(nameplateStore)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-departures-leaving", log_subscriber.New(player_leaving_subscriber.New(decideDeparture), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-departures-returns", log_subscriber.New(player_returned_subscriber.New(decideDeparture), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-stats-forgotten", log_subscriber.New(player_forgotten_subscriber.New(forget_stats_usecase.New(statsStore)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-titles-forgotten", log_subscriber.New(player_forgotten_subscriber.New(forget_titles_usecase.New(titleStore)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-wearing-forgotten", log_subscriber.New(player_forgotten_subscriber.New(forget_worn_title_usecase.New(wornTitleStore)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-finales-forgotten", log_subscriber.New(player_forgotten_subscriber.New(forget_fights_usecase.New(fightStore)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-nameplates-forgotten", log_subscriber.New(player_forgotten_subscriber.New(forget_nameplate_usecase.New(nameplateStore)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-departures-forgotten", log_subscriber.New(player_forgotten_subscriber.New(forget_departure_usecase.New(departureStore)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-takes-by-country-forgotten", log_subscriber.New(player_forgotten_subscriber.New(forget_takes_by_country_usecase.New(takesByCountry)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-levels-forgotten", log_subscriber.New(player_forgotten_subscriber.New(forget_level_usecase.New(levelStore)), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-unlocks-to-bonuses", log_subscriber.New(kinds_unlocked_subscriber.New(bonuses), props.Logger))),
		subscribed(cpredis.Subscribe(ctx, streams, "progression-level-ups-to-bonuses", log_subscriber.New(level_raised_subscriber.New(bonuses), props.Logger))),
		cpoutbox.NewRelay("progression-outbox", db, streams, props.Logger),
	}
	if subscribeErr != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe the progression module: %w", subscribeErr)
	}
	// Not closers: closers run before the runners stop, and the runners use both.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, cpredis.CloseAfter(streams, props.Logger, runners...)))

	freezeRules := cprules.Reader(inForce, stats.Part)
	progressionService := progressionv1controller.ProgressionService{
		GetTitlesHandler:         get_titles_handler.New(titles_query.NewPostgresQuery(db, titleCards, clock)),
		WearTitleHandler:         wear_title_handler.New(wear_title_usecase.New(wardrobe, clock)),
		GetTakesByCountryHandler: get_takes_by_country_handler.New(takesByCountryRead),
		GetBadgesHandler:         get_badges_handler.New(badges_query.NewPostgresQuery(db, titleCards, clock)),
		GetProgressHandler: get_progress_handler.New(progress_query.NewPostgresQuery(
			db, titleCards, levelBars, takesByCountryRead, func() uint32 { return freezeRules().Held }, clock,
		)),
		GetLevelHandler: get_level_handler.New(level_query.NewPostgresQuery(db, levelBars)),
		GetStatsHandler: get_stats_handler.New(stats_query.NewPostgresQuery(db, clock)),
		ListenForEventsHandler: listen_for_events_handler.New(
			listen_for_events_usecase.New(titleFeed, catalog, levelFeed, statsStore, props.Server.StreamHeartbeat),
		),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return progressionv1connect.NewProgressionServiceHandler(progressionService, options...)
	}, progressionv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
		progressionv1controller.NewStreamSessionReader(props.Sessions, clock)); err != nil {
		return fmt.Errorf("failed to mount progression.v1.ProgressionService: %w", err)
	}

	adminService := progressionv1controller.AdminService{
		ReconcileTitlesHandler: reconcile_titles_handler.New(audit_reconcile_titles.New(
			reconcile_titles_usecase.New(statsStore, careers, titleStore, catalog, clock), props.Logger,
		)),
		AdminGetProgressHandler: admin_get_progress_handler.New(
			admin_progress_query.NewPostgresQuery(db, titleCards, levelBars, takesByCountryRead, clock),
		),
		BackfillDaysPlayedHandler: backfill_days_played_handler.New(audit_backfill_days_played.New(
			backfill_days_played_usecase.New(statsStore, playDays), props.Logger,
		)),
		BackfillTakesByCountryHandler: backfill_takes_by_country_handler.New(audit_backfill_takes_by_country.New(
			backfill_takes_by_country_usecase.New(statsStore, takesByCountry, rpc_planet_account_takes.New(planet)), props.Logger,
		)),
		ForgiveMissedDayHandler: forgive_missed_day_handler.New(audit_forgive_missed_day.New(
			forgive_missed_day_usecase.New(statsStore, playDays, recordStats, clock), props.Logger,
		)),
		ReconcileLevelsHandler: reconcile_levels_handler.New(audit_reconcile_levels.New(
			reconcile_levels_usecase.New(statsStore, accounts, levelBook, clock), props.Logger,
		)),
		GrantSeasonTopHandler: grant_season_top_handler.New(audit_grant_season_top.New(
			grant_season_top_usecase.New(accounts, titleStore, titleFeed, clock), props.Logger,
		)),
		GrantFreezesHandler: grant_freezes_handler.New(audit_grant_freezes.New(
			grant_freezes_usecase.New(statsStore, recordStats, freezeRules), props.Logger,
		)),
		GetRulesHandler: get_rules_handler.New(rule_sets_query.NewPostgresQuery(db), inForce),
		SaveRuleSetHandler: save_rule_set_handler.New(
			cprules.NewAuditedSave(cprules.NewSaveUseCase(db, ruleSets, ruleParts, playRules), props.Logger,
				cprules.SaveLog{Saved: "admin progression rule set saved", Refused: "admin progression rule set refused"})),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return progressionv1connect.NewAdminServiceHandler(adminService, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount progression.v1.AdminService: %w", err)
	}

	internalService := progressionv1controller.InternalService{
		GetDaysPlayedHandler:   internal_get_days_played_handler.New(days_played_query.NewPostgresQuery(db)),
		GetLevelHandler:        internal_get_level_handler.New(level_kept_query.NewPostgresQuery(db)),
		GetStreakRepairHandler: internal_get_streak_repair_handler.New(streak_repair_query.NewPostgresQuery(db, clock)),
		RepairStreakHandler:    internal_repair_streak_handler.New(repair_streak_usecase.New(statsStore, streams, clock)),
		GrantFreezesHandler: internal_grant_freezes_handler.New(
			grant_freezes_usecase.New(statsStore, recordStats, freezeRules).WithPaidGrants(statsStore)),
	}
	if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return progressionv1connect.NewInternalServiceHandler(internalService, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount progression.v1.InternalService: %w", err)
	}

	props.Logger.Info("progression built", slog.String("schema", config.Database.Schema))

	return nil
}

type Config struct {
	Database cppg.Config
	Redis    cpredis.Config
}

func (c Config) Validate() error {
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("progression.database: %w", err)
	}
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("progression.redis: %w", err)
	}
	return nil
}
