package promo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1/bonusesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/boxes/v1/boxesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1/flagsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1/playerv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1/promov1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/publishing/v1/publishingv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/quizzes/v1/quizzesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1/scoringv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences/rpc_flags_waiting"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/backgrounds"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/backgrounds/postgres_background_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/backgrounds/s3_background_bucket"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/backgrounds/usecases/create_upload_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/backgrounds/usecases/keep_background_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/backgrounds/usecases/remove_background_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/backgrounds/uuid_id_provider"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces/postgres_bounce_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces/usecases/forget_bounces_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/cards/postgres_card_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/cards/rpc_rule_sets"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/cards/usecases/save_cards_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/postgres_departure_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/rpc_player_leaving"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/usecases/decide_departure_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/usecases/forget_departure_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/postgres_key_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/usecases/draw_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/usecases/forget_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings/postgres_mailing_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings/usecases/click_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings/usecases/forget_mailings_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/rpc_player"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/send_test_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/write_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/uuid_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/postgres_optout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/forget_optout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/set_emails_by_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/set_emails_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/placeholders/rpc_scoring_points"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/create_background_upload_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_cards_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_cards_handler/cards_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_emails_handler/emails_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_teaser_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_teaser_handler/teaser_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_teaser_handler/teaser_query/rpc_gamemaster_battles"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/keep_background_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_backgrounds_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_backgrounds_handler/backgrounds_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_due_mails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_due_teasers_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_due_teasers_handler/due_teasers_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_mailings_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_mailings_handler/mailings_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_mailings_handler/mailings_query/rpc_shop_funnel"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_scenarios_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_scenarios_handler/scenarios_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_teasers_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_teasers_handler/teasers_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_teasers_handler/teasers_query/rpc_gamemaster_timeline"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/mail_clicked_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/post_teaser_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/preview_mail_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/remove_background_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/resume_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/save_cards_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/save_scenario_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/send_test_mail_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/set_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/stop_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds/usecases/list_due_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds/usecases/run_round_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales/rpc_shop_sale"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/postgres_scenario_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/usecases/save_scenario_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences/postgres_sequence_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences/usecases/forget_sequences_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/subscribers/player_leaving_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/subscribers/player_returned_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/teasers"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/teasers/listed_battles"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/teasers/rpc_publishing"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/teasers/usecases/post_teaser_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/teasers/usecases/post_teaser_usecase/log_post_teaser"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/unsubscribecontroller/one_click_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "promo"

// What the game shows of a battle before it starts: the teaser's cards of each rule set, over backgrounds the operator
// uploads, with words the set's values fill when a player reads them. And the marketing emails: each signed-in
// account's no, the key of its Unsubscribe link, whether its player asked it deleted, and the scenarios a round sends
// every 10 minutes.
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
	config = config.withDefaults()

	files, err := cps3.New(config.Backgrounds.bucket(), clock, &http.Client{Timeout: bucketTimeout})
	if err != nil {
		return fmt.Errorf("failed to build the bucket of the backgrounds: %w", err)
	}
	bucket := s3_background_bucket.New(files, config.Backgrounds.UploadTTL, config.Backgrounds.PublicBaseURL)
	rules := backgrounds.Rules{MaxBytes: config.Backgrounds.MaxBytes}

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("the promo module asks planet what each set plays, the gamemaster what a battle plays, "+
			"scoring what its ranks score, publishing for the teasers' posts, and flags, the shop and player for "+
			"the marketing mails: %w", err)
	}
	planet := rpc_rule_sets.New(planetv1connect.NewInternalServiceClient(internal, baseURL),
		bonusesv1connect.NewInternalServiceClient(internal, baseURL), boxesv1connect.NewInternalServiceClient(internal, baseURL),
		quizzesv1connect.NewInternalServiceClient(internal, baseURL))
	gamemaster := gamemasterv1connect.NewInternalServiceClient(internal, baseURL)
	battles := rpc_gamemaster_battles.New(gamemaster)
	points := rpc_scoring_points.New(scoringv1connect.NewInternalServiceClient(internal, baseURL))
	publishing := rpc_publishing.New(publishingv1connect.NewInternalServiceClient(internal, baseURL))
	flags := flagsv1connect.NewInternalServiceClient(internal, baseURL)
	shop := shopv1connect.NewInternalServiceClient(internal, baseURL)
	player := playerv1connect.NewInternalServiceClient(internal, baseURL)

	mailer, err := cpmail.New(config.Emails.Config, props.Logger, &http.Client{Timeout: mailTimeout})
	if err != nil {
		return fmt.Errorf("failed to build the marketing mails' sender: %w", err)
	}
	if config.Emails.Delivery == cpmail.DeliveryLog {
		props.Logger.Warn("promo.emails.delivery is log: the marketing mails are written to the log, not sent")
	}

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the promo module to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the promo module to redis: %w", err)
	}
	optOuts := postgres_optout_store.New(db)
	subscriptions, err := subscribe(ctx, streams, db, props)
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return err
	}

	links := mails.Links{Page: props.Server.AllowedOrigin, OneClick: config.Emails.OneClickURL}
	from, replyTo := config.Emails.Sender(), cpmail.Address(config.Emails.ReplyTo)
	scenarioStore, sequenceStore := postgres_scenario_store.New(db), postgres_sequence_store.New(db)
	mailingStore := postgres_mailing_store.New(db)
	sale := rpc_shop_sale.New(shop)
	addressees := rpc_player.New(player)
	drawn := draw_key_usecase.New(postgres_key_store.New(db), clock)
	audienceOf := map[audiences.Name]audiences.Audience{
		audiences.FlagWaiting: rpc_flags_waiting.New(flags, props.Server.AllowedOrigin),
	}
	round := run_round_usecase.New(run_round_usecase.Ports{
		Scenarios: scenarioStore, Audiences: audienceOf, Sale: sale, Sequences: sequenceStore, Mailings: mailingStore,
		Bounces: postgres_bounce_store.New(db), OptOuts: optOuts,
		Leavers:    departures.Either(postgres_departure_store.New(db), rpc_player_leaving.New(player)),
		Addressees: addressees, Keys: drawn, Mailer: mailer,
	}, run_round_usecase.Letterhead{From: from, ReplyTo: replyTo, Links: links}, db, uuid_ids.Provider{}, clock,
		props.Logger)
	writer := write_mail_usecase.New(scenarioStore, audienceOf, sale, drawn, uuid_ids.Provider{}, links, clock)

	// Not closers: closers run before the runners stop, and the runners use both.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, cpredis.CloseAfter(streams, props.Logger, subscriptions...),
		run_round_usecase.NewRunner(config.Emails.Interval, round, props.Logger)))

	library := postgres_background_store.New(db)
	teaser := teaser_query.NewPostgresQuery(db, battles, points, planet, bucket, props.Logger)
	listed := teasers_query.New(rpc_gamemaster_timeline.New(gamemaster), teaser, clock)
	admin := promov1controller.AdminService{
		CreateBackgroundUploadHandler: create_background_upload_handler.New(
			create_upload_usecase.New(uuid_id_provider.Provider{}, rules, bucket)),
		KeepBackgroundHandler:   keep_background_handler.New(keep_background_usecase.New(bucket, library, rules, clock)),
		ListBackgroundsHandler:  list_backgrounds_handler.New(backgrounds_query.NewPostgresQuery(db, bucket)),
		RemoveBackgroundHandler: remove_background_handler.New(remove_background_usecase.New(bucket, library)),
		GetCardsHandler:         get_cards_handler.New(cards_query.NewPostgresQuery(db, planet, points, bucket)),
		SaveCardsHandler:        save_cards_handler.New(save_cards_usecase.New(planet, postgres_card_store.New(db), db)),
		ListTeasersHandler:      list_teasers_handler.New(listed),
		ListDueTeasersHandler:   list_due_teasers_handler.New(due_teasers_query.New(listed, publishing, clock)),
		PostTeaserHandler: post_teaser_handler.New(log_post_teaser.New(post_teaser_usecase.New(
			listed_battles.New(listed), publishing, teasers.NewPoster(publishing), clock,
		), props.Logger)),
		ListScenariosHandler: list_scenarios_handler.New(scenarios_query.NewPostgresQuery(db, audienceNames())),
		SaveScenarioHandler: save_scenario_handler.New(
			save_scenario_usecase.New(scenarioStore, sequenceStore, clock)),
		PreviewMailHandler: preview_mail_handler.New(writer),
		SendTestMailHandler: send_test_mail_handler.New(
			send_test_mail_usecase.New(writer, addressees, mailer, from, replyTo)),
		ListMailingsHandler: list_mailings_handler.New(mailings_query.NewPostgresQuery(db, rpc_shop_funnel.New(shop))),
		ListDueMailsHandler: list_due_mails_handler.New(list_due_usecase.New(scenarioStore, sequenceStore, sale, clock)),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return promov1connect.NewAdminServiceHandler(admin, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount promo.v1.AdminService: %w", err)
	}

	public := promov1controller.PromoService{
		GetTeaserHandler: get_teaser_handler.New(teaser),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return promov1connect.NewPromoServiceHandler(public, options...)
	}, promov1controller.NewCacheInterceptor()); err != nil {
		return fmt.Errorf("failed to mount promo.v1.PromoService: %w", err)
	}

	byKey := set_emails_by_key_usecase.New(postgres_key_store.New(db), optOuts, clock)
	emails := promov1controller.EmailService{
		GetEmailsHandler:    get_emails_handler.New(emails_query.NewPostgresQuery(db)),
		SetEmailsHandler:    set_emails_handler.New(set_emails_usecase.New(optOuts, clock)),
		StopEmailsHandler:   stop_emails_handler.New(byKey),
		ResumeEmailsHandler: resume_emails_handler.New(byKey),
		MailClickedHandler:  mail_clicked_handler.New(click_mail_usecase.New(mailingStore, clock)),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return promov1connect.NewEmailServiceHandler(emails, options...)
	}, promov1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics)); err != nil {
		return fmt.Errorf("failed to mount promo.v1.EmailService: %w", err)
	}

	if err := props.HTTP.Handle(one_click_handler.Path,
		one_click_handler.New(byKey, props.Server.AllowedOrigin+emailsPage, props.Logger)); err != nil {
		return fmt.Errorf("failed to mount the one-click unsubscribe: %w", err)
	}

	props.Logger.Info("promo built", slog.String("schema", config.Database.Schema),
		slog.Bool("backgrounds", config.Backgrounds.Enabled), slog.String("mails", config.Emails.Delivery),
		slog.Duration("round", config.Emails.Interval))
	return nil
}

func audienceNames() []string {
	names := make([]string, 0, len(audiences.Names()))
	for _, name := range audiences.Names() {
		names = append(names, string(name))
	}
	return names
}

// The page a mail's Unsubscribe link opens, on the frontend's origin.
const emailsPage = "/emails"

// Promo hears what player tells of an account's departure: a player who asked its account deleted gets no marketing
// mail, and a forgotten account leaves nothing behind: its no, its key, its departure, its sequences, the mails it was
// sent and its address that bounced.
func subscribe(ctx context.Context, streams *cpredis.Streams, db *cppg.Postgres, props cpbootstrap.Props) ([]cpbootstrap.Runner, error) {
	departureStore := postgres_departure_store.New(db)
	decide := decide_departure_usecase.New(departureStore)

	leaving, err := cpredis.Subscribe(ctx, streams, "promo-departures-leaving",
		log_subscriber.New(player_leaving_subscriber.New(decide), props.Logger))
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe the departures to player.v1.PlayerLeaving: %w", err)
	}
	returns, err := cpredis.Subscribe(ctx, streams, "promo-departures-returns",
		log_subscriber.New(player_returned_subscriber.New(decide), props.Logger))
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe the departures to player.v1.PlayerReturned: %w", err)
	}
	forgotten := func(name string, useCase player_forgotten_subscriber.UseCase) (cpbootstrap.Runner, error) {
		runner, err := cpredis.Subscribe[*playerv1.PlayerForgotten](ctx, streams, name,
			log_subscriber.New(player_forgotten_subscriber.New(useCase), props.Logger))
		if err != nil {
			return nil, fmt.Errorf("failed to subscribe %s to player.v1.PlayerForgotten: %w", name, err)
		}
		return runner, nil
	}
	forgottenOptOuts, err := forgotten("promo-optouts-forgotten", forget_optout_usecase.New(postgres_optout_store.New(db)))
	if err != nil {
		return nil, err
	}
	forgottenKeys, err := forgotten("promo-keys-forgotten", forget_key_usecase.New(postgres_key_store.New(db)))
	if err != nil {
		return nil, err
	}
	forgottenDepartures, err := forgotten("promo-departures-forgotten", forget_departure_usecase.New(departureStore))
	if err != nil {
		return nil, err
	}
	forgottenSequences, err := forgotten("promo-sequences-forgotten",
		forget_sequences_usecase.New(postgres_sequence_store.New(db)))
	if err != nil {
		return nil, err
	}
	forgottenMailings, err := forgotten("promo-mailings-forgotten",
		forget_mailings_usecase.New(postgres_mailing_store.New(db)))
	if err != nil {
		return nil, err
	}
	forgottenBounces, err := forgotten("promo-bounces-forgotten", forget_bounces_usecase.New(postgres_bounce_store.New(db)))
	if err != nil {
		return nil, err
	}
	return []cpbootstrap.Runner{
		leaving, returns, forgottenOptOuts, forgottenKeys, forgottenDepartures, forgottenSequences, forgottenMailings,
		forgottenBounces,
	}, nil
}

type Config struct {
	Database cppg.Config
	// Player's facts of an account's departure.
	Redis       cpredis.Config
	Backgrounds BackgroundsConfig
	Emails      EmailsConfig
}

// EmailsConfig is the marketing mails' sender, as support.email: from news@clickplanet.lol, so a mail marked as spam
// weighs less on the sign-in codes, through Cloudflare. Unset, every mail is written to the log.
type EmailsConfig struct {
	cpmail.Config `koanf:",squash"`
	// Where a reply goes: support@, whose stray mail the mailroom forwards to the operator.
	ReplyTo string
	// The one-click unsubscribe on the public listener, as Gmail's and Yahoo's servers reach it.
	OneClickURL string
	// How often a round runs.
	Interval time.Duration
}

// The teasers' backgrounds, in the support module's bucket under promo/backgrounds/, which Cloudflare serves alone on
// the public domain.
type BackgroundsConfig struct {
	Enabled  bool
	MaxBytes int64
	// The backoffice asks for a link right before it sends the file.
	UploadTTL time.Duration
	// The public domain's origin, such as https://media.clickplanet.lol: a card's background is read from it.
	PublicBaseURL string
	Bucket        cps3.Config
}

// Off, the bucket block is not read, and every background call is FailedPrecondition: no card can be saved, so no
// battle is teased.
func (c BackgroundsConfig) bucket() cps3.Config {
	if !c.Enabled {
		return cps3.Config{}
	}
	return c.Bucket
}

const (
	bucketTimeout = 10 * time.Second
	mailTimeout   = 10 * time.Second

	defaultEmailsFrom     = "news@clickplanet.lol"
	defaultEmailsFromName = "ClickPlanet"
	defaultEmailsReplyTo  = "support@clickplanet.lol"
	defaultOneClickURL    = "https://api.clickplanet.lol" + one_click_handler.Path
	defaultRoundInterval  = 10 * time.Minute

	defaultMaxBackgroundBytes = 2 << 20
	defaultUploadTTL          = 10 * time.Minute

	// A bucket refuses a link signed for longer.
	maxLinkTTL = 7 * 24 * time.Hour
)

func (c Config) withDefaults() Config {
	if c.Backgrounds.MaxBytes <= 0 {
		c.Backgrounds.MaxBytes = defaultMaxBackgroundBytes
	}
	if c.Backgrounds.UploadTTL <= 0 {
		c.Backgrounds.UploadTTL = defaultUploadTTL
	}
	if c.Emails.Delivery == "" {
		c.Emails.Delivery = cpmail.DeliveryLog
	}
	if c.Emails.From == "" {
		c.Emails.From = defaultEmailsFrom
	}
	if c.Emails.FromName == "" {
		c.Emails.FromName = defaultEmailsFromName
	}
	if c.Emails.ReplyTo == "" {
		c.Emails.ReplyTo = defaultEmailsReplyTo
	}
	if c.Emails.OneClickURL == "" {
		c.Emails.OneClickURL = defaultOneClickURL
	}
	if c.Emails.Interval <= 0 {
		c.Emails.Interval = defaultRoundInterval
	}
	return c
}

func (c Config) Validate() error {
	var errs []error
	if err := c.Database.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("promo.database: %w", err))
	}
	if err := c.Redis.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("promo.redis: %w", err))
	}
	emails := c.withDefaults().Emails
	if err := emails.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("promo.emails: %w", err))
	}
	if _, err := cpmail.AddressOf(emails.ReplyTo); err != nil {
		errs = append(errs, fmt.Errorf("promo.emails.replyTo %q: %w", emails.ReplyTo, err))
	}
	if link, err := url.Parse(emails.OneClickURL); err != nil || link.Scheme != "https" || link.Host == "" ||
		link.RawQuery != "" {
		errs = append(errs, fmt.Errorf("promo.emails.oneClickURL is %q, and must be an https address with no query, "+
			"such as https://api.clickplanet.lol/promo/unsubscribe", emails.OneClickURL))
	}
	if !c.Backgrounds.Enabled {
		return errors.Join(errs...)
	}
	if err := c.Backgrounds.Bucket.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("promo.backgrounds.bucket: %w", err))
	}
	if base, err := url.Parse(c.Backgrounds.PublicBaseURL); err != nil || base.Scheme != "https" || base.Host == "" ||
		(base.Path != "" && base.Path != "/") || base.RawQuery != "" {
		errs = append(errs, fmt.Errorf("promo.backgrounds.publicBaseURL is %q, and must be an https origin such as "+
			"https://media.clickplanet.lol", c.Backgrounds.PublicBaseURL))
	}
	if c.Backgrounds.UploadTTL > maxLinkTTL {
		errs = append(errs, fmt.Errorf("promo.backgrounds.uploadTTL is %s, and a bucket takes %s at most",
			c.Backgrounds.UploadTTL, maxLinkTTL))
	}
	return errors.Join(errs...)
}
