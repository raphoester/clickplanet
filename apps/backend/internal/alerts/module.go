package alerts

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1/alertsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1/authv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1/playerv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/count_push_sends_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/count_push_sends_handler/push_sends_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_discord_link_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_discord_link_handler/link_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_player_link_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_player_link_handler/player_link_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/get_push_offer_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/link_members_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/open_push_alert_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/subscribe_push_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/unlink_player_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/alertsv1controller/unsubscribe_push_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/discord"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/discord/rest_discord"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/postgres_link_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/rpc_auth_discord_accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/rpc_auth_grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/rpc_planet_allegiance"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/rpc_player_names"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/usecases/follow_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/usecases/forget_link_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/usecases/join_server_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/usecases/link_members_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/usecases/link_members_usecase/log_link_members"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/usecases/name_member_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links/usecases/unlink_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations/postgres_sold_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations/usecases/name_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings/postgres_ping_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings/usecases/announce_start_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings/usecases/hear_take_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings/uuid_ping_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/log_pusher"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/postgres_push_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/follow_pledge_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/forget_browsers_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/open_alert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/send_alerts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/subscribe_push_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/usecases/unsubscribe_push_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/uuid_push_ids"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push/webpush_pusher"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/reviews"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/reviews/postgres_review_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/reviews/usecases/post_review_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/roles"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/roles/postgres_role_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/roles/tidy_roles_runner"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/allegiance_pledged_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/battle_started_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/board_switched_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/discord_join_granted_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/flag_named_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/nickname_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/review_asked_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/season_started_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers/tiles_taken_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "alerts"

const (
	discordTimeout = 10 * time.Second
	pushTimeout    = 5 * time.Second
)

func NewModule(config Config) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: config.Enabled,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			return build(ctx, config.withDefaults(), props)
		},
	}
}

func build(ctx context.Context, config Config, props cpbootstrap.Props) error {
	clock := cptime.SystemClock{}

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("the alerts module asks the planet module the flag a player pledged, the player module its "+
			"name, and the auth module what a Discord sign-in joins with and who signed in with Discord: %w", err)
	}
	planet := planetv1connect.NewInternalServiceClient(internal, baseURL)
	player := playerv1connect.NewInternalServiceClient(internal, baseURL)
	auth := authv1connect.NewInternalServiceClient(internal, baseURL)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the alerts module to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the alerts module to redis: %w", err)
	}
	closeStores := func() {
		_ = streams.Close()
		_ = db.Close()
	}

	// The sold flags heard, read once here: every role, grant and ping asks it, the takes of each batch too.
	nationsCatalog, err := nations.Load(ctx, postgres_sold_store.New(db))
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to load the sold flags the alerts heard: %w", err)
	}
	allegiances := rpc_planet_allegiance.New(planet, nationsCatalog)

	server := rest_discord.New(config.Discord.app(), rest_discord.Production, &http.Client{Timeout: discordTimeout})
	linkStore := postgres_link_store.New(db)
	pingStore := postgres_ping_store.New(db)
	book := roles.NewBook(postgres_role_store.New(db), server, nationsCatalog)
	herald := pings.NewHerald(book, nationsCatalog, server, config.Discord.channels(), config.GameURL)
	nameFlag := name_flag_usecase.New(nationsCatalog, book)
	announce := announce_start_usecase.New(clock, pingStore, herald, db)
	namer := links.NewNamer(linkStore, rpc_player_names.New(player), server)
	nameMember := name_member_usecase.New(namer)
	followFlag := follow_flag_usecase.New(linkStore, book, server)

	pushStore := postgres_push_store.New(db)
	pushed := config.Push.wiring(clock, pushStore, props.Logger)

	subscribes := []func() (cpbootstrap.Runner, error){
		func() (cpbootstrap.Runner, error) {
			return cpredis.SubscribeBatch(ctx, streams, "alerts-attacks", log_subscriber.NewBatch(tiles_taken_subscriber.New(nationsCatalog,
				hear_take_usecase.New(pings.NewWatch(), clock, pingStore, uuid_ping_ids.Provider{}, herald, pushed.subscribers,
					pushed.alerts, db)), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-allegiances", log_subscriber.New(allegiance_pledged_subscriber.New(nationsCatalog,
				followFlag, follow_pledge_usecase.New(pushStore)), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-flags-opened", log_subscriber.New(
				flag_named_subscriber.NewOpened(nameFlag), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-flags-renamed", log_subscriber.New(
				flag_named_subscriber.NewRenamed(nameFlag), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-battles", log_subscriber.New(battle_started_subscriber.New(
				announce), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-seasons", log_subscriber.New(season_started_subscriber.New(
				announce), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-board-switches", log_subscriber.New(board_switched_subscriber.New(
				announce), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-forgotten", log_subscriber.New(player_forgotten_subscriber.New(
				forget_link_usecase.New(linkStore, server), forget_browsers_usecase.New(pushStore, db)), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-joins", log_subscriber.New(discord_join_granted_subscriber.New(
				rpc_auth_grants.New(auth),
				join_server_usecase.New(clock, linkStore, server, allegiances, book),
				nameMember,
				props.Logger), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-names", log_subscriber.New(
				nickname_subscriber.New[*playerv1.PlayerNamed](nameMember, props.Logger), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-names-leaving", log_subscriber.New(
				nickname_subscriber.New[*playerv1.PlayerLeaving](nameMember, props.Logger), props.Logger))
		},
		func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-names-returns", log_subscriber.New(
				nickname_subscriber.New[*playerv1.PlayerReturned](nameMember, props.Logger), props.Logger))
		},
	}
	// The staff's warnings of the flags that wait on a person, while a channel is named for them. With none, the events
	// wait in their stream, and a channel named later is told what it still holds.
	if staff := config.Discord.StaffChannelID; staff != "" {
		desk := reviews.NewDesk(server, discord.ChannelID(staff), config.BackofficeURL)
		post := post_review_usecase.New(clock, postgres_review_store.New(db), desk, db)
		subscribes = append(subscribes, func() (cpbootstrap.Runner, error) {
			return cpredis.Subscribe(ctx, streams, "alerts-reviews", log_subscriber.New(review_asked_subscriber.New(post),
				props.Logger))
		})
	}

	var subscriptions []cpbootstrap.Runner
	for _, subscribe := range subscribes {
		subscription, err := subscribe()
		if err != nil {
			closeStores()
			return fmt.Errorf("failed to subscribe the alerts module: %w", err)
		}
		subscriptions = append(subscriptions, subscription)
	}

	// Not a closer: closers run before the runners stop, and the runners use the pool.
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, cpredis.CloseAfter(streams, props.Logger, subscriptions...)))
	props.Runners.Add(tidy_roles_runner.New(book, props.Logger))

	subscribe := subscribe_push_handler.Off()
	if config.Push.Enabled {
		subscribe = subscribe_push_handler.New(subscribe_push_usecase.New(clock, pushStore, allegiances, uuid_push_ids.Provider{}, db))
	}
	service := alertsv1controller.AlertsService{
		GetDiscordLinkHandler:  get_discord_link_handler.New(link_query.NewPostgresQuery(db), config.Discord.serverURL()),
		GetPushOfferHandler:    get_push_offer_handler.New(pushed.publicKey),
		SubscribePushHandler:   subscribe,
		UnsubscribePushHandler: unsubscribe_push_handler.New(unsubscribe_push_usecase.New(pushStore)),
		OpenPushAlertHandler:   open_push_alert_handler.New(open_alert_usecase.New(clock, pushStore, db)),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return alertsv1connect.NewAlertsServiceHandler(service, options...)
	},
		alertsv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
	); err != nil {
		return fmt.Errorf("failed to mount alerts.v1.AlertsService: %w", err)
	}

	adminService := alertsv1controller.AdminService{
		GetPlayerLinkHandler: get_player_link_handler.New(player_link_query.NewPostgresQuery(db)),
		UnlinkPlayerHandler:  unlink_player_handler.New(unlink_player_usecase.New(linkStore, book, server)),
		LinkMembersHandler: link_members_handler.New(log_link_members.New(link_members_usecase.New(
			clock, linkStore, rpc_auth_discord_accounts.New(auth), server, allegiances, book, followFlag, namer), props.Logger)),
		CountPushSendsHandler: count_push_sends_handler.New(push_sends_query.NewPostgresQuery(db)),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return alertsv1connect.NewAdminServiceHandler(adminService, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount alerts.v1.AdminService: %w", err)
	}

	props.Logger.Info("alerts built",
		slog.String("schema", config.Database.Schema), slog.String("guild", config.Discord.GuildID),
		slog.Bool("staff", config.Discord.StaffChannelID != ""), slog.Bool("push", config.Push.Enabled))

	return nil
}

type Config struct {
	// Off, the service is not served: the game offers no link, a Discord sign-in joins no server, and nobody is
	// pinged. Keep auth.discord.joinServer off with it: nobody would hear the grants auth tells.
	Enabled bool

	Database cppg.Config
	Redis    cpredis.Config

	Discord DiscordConfig
	// The page each ping links to.
	GameURL string
	// The operator's backoffice, where a warning to the staff links to the flag.
	BackofficeURL string

	Push PushConfig
}

// The bot of the game's Discord application, the one players sign in with, in the game's server.
type DiscordConfig struct {
	BotToken string

	GuildID          string
	AlertsChannelID  string
	BattlesChannelID string
	// The staff's private channel, told of each flag that waits on a person. Empty, nobody is told.
	StaffChannelID string
}

// The attack alerts sent to the browsers that subscribed, beside the Discord pings. Off, GetPushOffer offers none,
// SubscribePush is refused, and nothing is sent.
type PushConfig struct {
	Enabled bool
	// The server's VAPID private key, base64url (env://PUSH_VAPID_PRIVATE_KEY): the public key is derived from it.
	VAPIDPrivateKey string
	// Who the push services may write to about the server's sends: an https page, or a mailto address.
	Subject string
}

type pushWiring struct {
	publicKey   get_push_offer_handler.PublicKey
	subscribers hear_take_usecase.Subscribers
	alerts      hear_take_usecase.Alerts
}

type noAlerts struct{}

func (noAlerts) Execute(context.Context, pings.PingID, pings.Attack, push.Subscriptions) error {
	return nil
}

// Validate checked the key.
func (c PushConfig) wiring(clock cptime.Clock, store *postgres_push_store.Store, logger *slog.Logger) pushWiring {
	keys, err := webpush_pusher.VAPIDOf(c.VAPIDPrivateKey)
	if !c.Enabled || err != nil {
		return pushWiring{subscribers: push.Nobody{}, alerts: noAlerts{}}
	}
	pusher := log_pusher.New(webpush_pusher.New(keys, c.subject(), &http.Client{Timeout: pushTimeout}), logger)
	return pushWiring{
		publicKey:   get_push_offer_handler.PublicKey(keys.Public),
		subscribers: store,
		alerts:      send_alerts_usecase.New(clock, store, pusher, uuid_push_ids.Provider{}),
	}
}

const defaultPushSubject = "https://clickplanet.lol"

func (c PushConfig) subject() string {
	if c.Subject == "" {
		return defaultPushSubject
	}
	return c.Subject
}

func (c PushConfig) validate() []error {
	if !c.Enabled {
		return nil
	}
	var errs []error
	if _, err := webpush_pusher.VAPIDOf(c.VAPIDPrivateKey); err != nil {
		errs = append(errs, fmt.Errorf("alerts.push.vapidPrivateKey: %w", err))
	}
	if subject := c.subject(); !isHTTPSPage(subject) && !strings.HasPrefix(subject, "mailto:") {
		errs = append(errs, fmt.Errorf("alerts.push.subject is %q, and must be an https page or a mailto address", subject))
	}
	return errs
}

func (c DiscordConfig) app() rest_discord.App {
	return rest_discord.App{BotToken: c.BotToken, Guild: discord.GuildID(c.GuildID)}
}

func (c DiscordConfig) channels() pings.Channels {
	return pings.Channels{Alerts: discord.ChannelID(c.AlertsChannelID), Battles: discord.ChannelID(c.BattlesChannelID)}
}

func (c DiscordConfig) serverURL() string {
	return "https://discord.com/channels/" + c.GuildID + "/" + c.AlertsChannelID
}

const (
	defaultGameURL       = "https://clickplanet.lol/play"
	defaultBackofficeURL = "https://backoffice.clickplanet.lol"
)

func (c Config) withDefaults() Config {
	if c.GameURL == "" {
		c.GameURL = defaultGameURL
	}
	if c.BackofficeURL == "" {
		c.BackofficeURL = defaultBackofficeURL
	}
	return c
}

func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	var errs []error
	if err := c.Database.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("alerts.database: %w", err))
	}
	if err := c.Redis.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("alerts.redis: %w", err))
	}
	if c.Discord.BotToken == "" {
		errs = append(errs, errors.New("alerts.discord.botToken is empty"))
	}
	for name, id := range map[string]string{
		"guildId": c.Discord.GuildID, "alertsChannelId": c.Discord.AlertsChannelID, "battlesChannelId": c.Discord.BattlesChannelID,
	} {
		if err := discord.ValidID(id); err != nil {
			errs = append(errs, fmt.Errorf("alerts.discord.%s: %w", name, err))
		}
	}
	if staff := c.Discord.StaffChannelID; staff != "" {
		if err := discord.ValidID(staff); err != nil {
			errs = append(errs, fmt.Errorf("alerts.discord.staffChannelId: %w", err))
		}
	}
	if page := c.withDefaults().GameURL; !isHTTPSPage(page) {
		errs = append(errs, fmt.Errorf("alerts.gameUrl is %q, and must be an https page", page))
	}
	if page := c.withDefaults().BackofficeURL; !isHTTPSPage(page) {
		errs = append(errs, fmt.Errorf("alerts.backofficeUrl is %q, and must be an https page", page))
	}
	errs = append(errs, c.Push.validate()...)
	return errors.Join(errs...)
}

func isHTTPSPage(page string) bool {
	parsed, err := url.Parse(page)
	return err == nil && parsed.Scheme == "https" && parsed.Host != ""
}
