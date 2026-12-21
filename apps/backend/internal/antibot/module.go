package antibot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"connectrpc.com/connect"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1/antibotv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1/playerv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/acknowledge_notice_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/acknowledge_warning_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/backfill_decision_ids_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/ban_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/freeze_cheating_reports_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_cheating_case_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_cheating_case_handler/cheating_case_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_rule_set_names_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_rule_set_names_handler/rule_set_names_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_rules_handler/rule_sets_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/inspect_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/list_bans_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/list_bans_handler/bans_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/play_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/save_rule_set_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/unban_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/warn_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/ban_history"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/ban_history/usecases/forget_bans_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/ban_history/usecases/prune_ban_history_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/ban_history/usecases/prune_ban_history_usecase/log_prune"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans/outbox_ban_changes"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans/rpc_planet_refusals"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans/rpc_planet_refusals/log_planet_refusals"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/rotation"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/rpc_planet_shared_scope_takes"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/rpc_player_accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/forget_cases_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase/log_freeze_case"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_reports_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_reports_usecase/audit_freeze_reports"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/guard"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/listener"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/notices/inprocess_notice_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/observer"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/postgres_ban_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/postgres_evidence_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/postgres_notice_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/postgres_warning_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/subscribers/ban_changed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/subscribers/ban_history_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/subscribers/player_reported_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/usecases/ban_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/usecases/ban_player_usecase/audit_ban"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/usecases/inspect_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/usecases/listen_for_warnings_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/usecases/unban_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/usecases/unban_player_usecase/audit_unban"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/usecases/warn_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/usecases/warn_player_usecase/audit_warn"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/warnings"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/warnings/inprocess_warning_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	moduleName = "antibot"

	banHistoryRetention     = 90 * 24 * time.Hour
	banHistoryPruneInterval = time.Hour
)

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: config.Enabled,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			clock := cptime.SystemClock{}

			internal, baseURL, err := props.Internal.Dial()
			if err != nil {
				return fmt.Errorf("the antibot tells planet whom to refuse, and asks planet and player about a reported account: %w", err)
			}

			db := cppg.New(config.Database)
			if err := db.ConnectCtx(ctx); err != nil {
				return fmt.Errorf("failed to connect the antibot to postgres: %w", err)
			}
			if err := db.Migrate(ctx, migrations.FS); err != nil {
				_ = db.Close()
				return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
			}

			streams := cpredis.New(config.Redis, props.Metrics)
			if err := streams.ConnectCtx(ctx); err != nil {
				_ = db.Close()
				return fmt.Errorf("failed to connect the antibot to redis: %w", err)
			}
			closeStores := func() {
				_ = streams.Close()
				_ = db.Close()
			}

			planet := planetv1connect.NewInternalServiceClient(internal, baseURL)

			parts := guard.Parts()
			ruleSets := cprules.NewPostgresStore(db, parts)
			inForce := cprules.NewInForce[*antibotv1.Rules](clock)

			history := ban_history.NewPostgresProjection(db)
			book := bans.NewBook(cprules.Reader(inForce, bans.Part), config.Evidence.WithDefaults().Retention, clock,
				postgres_ban_store.NewScopes(db), postgres_ban_store.NewAccounts(db),
				db, outbox_ban_changes.New(cpoutbox.New(db)), history)
			feed := inprocess_warning_feed.New()
			warner := warnings.NewBook(book, clock, postgres_warning_store.New(db), feed)
			noticeFeed := inprocess_notice_feed.New()
			noticer := notices.NewBook(clock, postgres_notice_store.New(db), noticeFeed)

			// The bans running at a deploy reach planet's refused callers with no hand migration.
			players := cprules.NewPlayUseCase(ruleSets, cprules.NewPostgresChoices(db), inForce, book.Restate)
			playRules := cprules.NewLoggedPlay(players, props.Logger,
				cprules.PlayLog{Taken: "antibot rules in force", Failed: "failed to play the antibot rules"})
			if _, _, err := playRules.Execute(ctx); err != nil {
				closeStores()
				return fmt.Errorf("failed to play the antibot rules postgres keeps: %w", err)
			}

			marks := listener.NewMarks()
			watchdogs := guard.New(config.Config, inForce, clock, observer.New(props.Logger, props.Metrics), book, warner,
				noticer, postgres_evidence_store.New(db), marks)
			if err := watchdogs.Load(ctx); err != nil {
				closeStores()
				return fmt.Errorf("failed to load the antibot state: %w", err)
			}
			observer.CountBans(watchdogs, props.Metrics)

			feeds, err := listen(ctx, streams, listener.New(watchdogs, marks))
			if err != nil {
				closeStores()
				return err
			}

			bansChanged, err := cpredis.Subscribe(ctx, streams, "antibot-bans-to-planet", ban_changed_subscriber.New(
				log_planet_refusals.New(rpc_planet_refusals.New(planet), props.Logger)))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the antibot to antibot.v1.BanChanged: %w", err)
			}

			cases := cheating_cases.NewPostgresProjection(db)
			freezeCase := log_freeze_case.New(freeze_case_usecase.New(cases,
				rpc_planet_shared_scope_takes.New(planet),
				rpc_player_accounts.New(playerv1connect.NewInternalServiceClient(internal, baseURL)),
				config.CheatingCases, clock), props.Logger)
			arbitration := arbitrationv1connect.NewInternalServiceClient(internal, baseURL)
			reader := cheating_case_query.NewPostgresQuery(db)
			advisor := rotation.Advisor{Client: arbitration, Cases: reader, DB: db}
			reports, err := cpredis.Subscribe(ctx, streams, "antibot-cheating-reports",
				player_reported_subscriber.New(freezeCase, advisor))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the cheating cases to support.v1.PlayerReported: %w", err)
			}
			forgotten, err := cpredis.Subscribe(ctx, streams, "antibot-cheating-cases-forgotten",
				player_forgotten_subscriber.New(forget_cases_usecase.New(cases)))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the cheating cases to player.v1.PlayerForgotten: %w", err)
			}
			forgottenBans, err := cpredis.Subscribe(ctx, streams, "antibot-ban-history-forgotten",
				ban_history_forgotten_subscriber.New(forget_bans_usecase.New(history)))
			if err != nil {
				closeStores()
				return fmt.Errorf("failed to subscribe the ban history to player.v1.PlayerForgotten: %w", err)
			}

			prune := prune_ban_history_usecase.NewRunner(banHistoryPruneInterval, log_prune.New(
				prune_ban_history_usecase.New(banHistoryRetention, clock, history), props.Logger))

			// Not closers: the evidence and the outbox keep being written until the last fact is handled.
			props.Runners.Add(cppg.CloseAfter(db, props.Logger, prune, cpredis.CloseAfter(streams, props.Logger,
				watchdogs.Hearing(feeds...), bansChanged, cpoutbox.NewRelay(moduleName, db, streams, props.Logger),
				reports, forgotten, forgottenBans)))

			admin := antibotv1controller.AdminService{
				BackfillHandler: backfill_decision_ids_handler.BackfillHandler{DB: db, Client: arbitration},
				BanPlayerHandler: ban_player_handler.New(
					audit_ban.New(ban_player_usecase.New(watchdogs), props.Logger)),
				UnbanPlayerHandler: unban_player_handler.New(
					audit_unban.New(unban_player_usecase.New(watchdogs), props.Logger)),
				WarnPlayerHandler: warn_player_handler.New(
					audit_warn.New(warn_player_usecase.New(watchdogs), props.Logger)),
				InspectPlayerHandler: inspect_player_handler.New(inspect_player_usecase.New(watchdogs)),
				ListBansHandler:      list_bans_handler.New(bans_query.NewPostgresQuery(db)),
				GetRulesHandler:      get_rules_handler.New(rule_sets_query.NewPostgresQuery(db), inForce),
				SaveRuleSetHandler: save_rule_set_handler.New(
					cprules.NewAuditedSave(cprules.NewSaveUseCase(db, ruleSets, parts, playRules), props.Logger,
						cprules.SaveLog{Saved: "admin antibot rule set saved", Refused: "admin antibot rule set refused"})),
				GetCheatingCaseHandler: get_cheating_case_handler.New(reader),
				FreezeCheatingReportsHandler: freeze_cheating_reports_handler.New(
					audit_freeze_reports.New(freeze_reports_usecase.New(freezeCase), props.Logger)),
			}

			if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
				return antibotv1connect.NewAdminServiceHandler(admin, options...)
			}); err != nil {
				return fmt.Errorf("failed to mount antibot.v1.AdminService: %w", err)
			}

			antibotService := antibotv1controller.AntibotService{
				ListenForEventsHandler: listen_for_events_handler.New(
					listen_for_warnings_usecase.New(feed, warner, noticeFeed, noticer, props.Server.StreamHeartbeat)),
				AcknowledgeWarningHandler: acknowledge_warning_handler.New(warner),
				AcknowledgeNoticeHandler:  acknowledge_notice_handler.New(noticer),
			}
			if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
				return antibotv1connect.NewAntibotServiceHandler(antibotService, options...)
			}, antibotv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
				antibotv1controller.NewStreamSessionReader(props.Sessions, clock)); err != nil {
				return fmt.Errorf("failed to mount antibot.v1.AntibotService: %w", err)
			}

			internalService := antibotv1controller.InternalService{
				PlayRuleSetHandler:     play_rule_set_handler.New(playRules),
				GetRuleSetNamesHandler: get_rule_set_names_handler.New(rule_set_names_query.NewPostgresQuery(db)),
			}
			if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
				return antibotv1connect.NewInternalServiceHandler(internalService, options...)
			}); err != nil {
				return fmt.Errorf("failed to mount antibot.v1.InternalService: %w", err)
			}

			return nil
		},
	}
}

func listen(ctx context.Context, streams *cpredis.Streams, heard *listener.Listener) ([]cpbootstrap.Runner, error) {
	var (
		feeds []cpbootstrap.Runner
		errs  []error
	)
	keep := func(feed cpbootstrap.Runner, err error) {
		feeds, errs = append(feeds, feed), append(errs, err)
	}

	keep(cpredis.Subscribe(ctx, streams, "antibot-clicks", heard.ClickTried()))
	keep(cpredis.Subscribe(ctx, streams, "antibot-map-reads", heard.MapRead()))
	keep(cpredis.Subscribe(ctx, streams, "antibot-streams", heard.StreamOpened()))
	// The box facts are the boxes' since 2026-11-15: each group handles what the bonuses module's stream of the fact held
	// first.
	keep(cpredis.SubscribeMoved(ctx, streams, "bonuses.v1.BoxCaught", "antibot-boxes-caught", heard.BoxCaught()))
	keep(cpredis.SubscribeMoved(ctx, streams, "bonuses.v1.BoxLapsed", "antibot-boxes-lapsed", heard.BoxLapsed()))
	keep(cpredis.SubscribeMoved(ctx, streams, "bonuses.v1.ForeignBoxClaimed", "antibot-boxes-foreign",
		heard.ForeignBoxClaimed()))

	if err := errors.Join(errs...); err != nil {
		return nil, fmt.Errorf("failed to listen to planet and the boxes: %w", err)
	}
	return feeds, nil
}
