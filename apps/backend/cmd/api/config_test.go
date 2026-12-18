package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/knadh/koanf/parsers/yaml"
	kfile "github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconfigs"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop"
)

func TestTheExampleConfigStillReachesTheStructs(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	require.True(t, config.AntiBot.Enabled)

	assert.Equal(t, 5*time.Minute, config.Boxes.Offers.ForgetAfter)
	assert.Equal(t, time.Second, config.Boxes.Offers.SweepInterval)
	assert.Equal(t, 5*time.Minute, config.Quizzes.Offers.ForgetAfter)
	assert.Equal(t, time.Second, config.Quizzes.Offers.SweepInterval)
	assert.Equal(t, time.Minute, config.Planet.RateLimiter.SweepInterval)

	assert.False(t, config.Auth.Connector.Enabled, "the example connects nothing")
	assert.False(t, config.MCP.Enabled, "the example connects nothing")
	assert.False(t, config.Arbitration.Evaluations.Enabled, "local reviews never schedule paid calls by default")

	assert.Equal(t, 72*time.Hour, config.Planet.Ledger.Retention)
	assert.Equal(t, 5*time.Minute, config.Planet.Ledger.SweepInterval)
	assert.Equal(t, time.Second, config.Planet.LedgerStorage.FlushInterval)

	assert.Equal(t, "antibot", config.AntiBot.Database.Schema)
	assert.Equal(t, 15*time.Minute, config.AntiBot.Jury.TrackWindow)

	assert.Equal(t, time.Minute, config.AntiBot.Evidence.SaveInterval)
	assert.Equal(t, 72*time.Hour, config.AntiBot.Evidence.Retention)

	assert.Equal(t, 5*time.Minute, config.AntiBot.Retaker.TrackWindow)
	assert.Equal(t, 10*time.Minute, config.AntiBot.Metronome.Stamina.Slice)
	assert.Equal(t, 15*time.Minute, config.AntiBot.Scraper.TrackWindow)
	assert.Equal(t, 44, config.AntiBot.Cohort.V6Bits)

	churner := config.AntiBot.Churner
	assert.Equal(t, 32, churner.Relay.V6Bits)
	assert.Equal(t, time.Hour+2*time.Minute, churner.TrackWindow)

	assert.Equal(t, 15*time.Minute, config.AntiBot.Hopper.TrackWindow)

	assert.Equal(t, 5*time.Minute, config.AntiBot.Rotator.Slot)
}

func TestTheExampleConfigStillCarriesTheRestOfTheFile(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "0.0.0.0:8080", config.HTTPServer.BindAddress)
	assert.Equal(t, time.Minute, config.HTTPServer.StartupTimeout)
	require.NoError(t, config.Planet.Validate())
	assert.Equal(t, time.Second, config.Planet.TilesStorage.FlushInterval)
	assert.Equal(t, "127.0.0.1:8081", config.HTTPServer.ConsoleBindAddress)
	assert.Equal(t, "127.0.0.1:8082", config.HTTPServer.InternalBindAddress)
	assert.Equal(t, "http://localhost:5173", config.HTTPServer.AllowedOrigin)
	assert.Equal(t, time.Hour, config.Auth.TTL)
}

func TestTheLocalStackConfigHasAnInternalListener(t *testing.T) {
	var local Config
	require.NoError(t, cpconfigs.Load(&local, cpconfigs.FromFile("../../../../deploy/backend.yaml")))

	assert.NotEmpty(t, local.HTTPServer.InternalBindAddress, "chat, player and scoring dial it while they are built")
}

// planet's rules are kept in postgres (planet.rule_sets): a rule left in a file would be read by nothing.
func TestEveryPlanetKeyIsOneTheConfigReads(t *testing.T) {
	theirs := reflect.TypeOf(Config{})
	for _, path := range []string{"example.yaml", "../../../../deploy/vps/backend.yaml", "../../../../deploy/backend.yaml"} {
		t.Run(path, func(t *testing.T) {
			file := koanf.New(".")
			require.NoError(t, file.Load(kfile.Provider(path), yaml.Parser()))
			for _, key := range file.MapKeys("") {
				for i := range theirs.NumField() {
					if field := theirs.Field(i); field.Name != "Planet" && strings.EqualFold(field.Name, key) {
						file.Delete(key)
					}
				}
			}

			var config planet.Config
			require.NoError(t, file.UnmarshalWithConf("", &config, koanf.UnmarshalConf{
				DecoderConfig: &mapstructure.DecoderConfig{
					DecodeHook:       mapstructure.StringToTimeDurationHookFunc(),
					ErrorUnused:      true,
					WeaklyTypedInput: true,
					Result:           &config,
				},
			}))
		})
	}
}

func authBlock(t *testing.T, secret string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, fmt.Appendf(nil, `
httpServer:
  bindAddress: 0.0.0.0:8080
  internalBindAddress: 127.0.0.1:8082
  allowedOrigin: https://clickplanet.lol
database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: planet}
redis: {address: localhost:6379}
chat:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: chat}
  redis: {address: localhost:6379}
player:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: player}
  redis: {address: localhost:6379}
progression:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: progression}
  redis: {address: localhost:6379}
scoring:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: scoring}
  redis: {address: localhost:6379}
gamemaster:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: gamemaster}
  redis: {address: localhost:6379}
missions:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: missions}
  redis: {address: localhost:6379}
flagMissions:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: flagmissions}
  redis: {address: localhost:6379}
boxes:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: boxes}
  redis: {address: localhost:6379}
bonuses:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: bonuses}
  redis: {address: localhost:6379}
quizzes:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: quizzes}
  redis: {address: localhost:6379}
coins:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: coins}
  redis: {address: localhost:6379}
support:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: support}
  redis: {address: localhost:6379}
flags:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: flags}
  redis: {address: localhost:6379}
shop:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: shop}
  redis: {address: localhost:6379}
clips:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: clips}
  redis: {address: localhost:6379}
promo:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: promo}
  redis: {address: localhost:6379}
guides:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: guides}
  redis: {address: localhost:6379}
minigames:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: minigames}
announcements:
  redis: {address: localhost:6379}
arbitration:
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: arbitration}
  tasks:
    flagSubmission: {model: claude-haiku-5-5, effort: medium, maxTokens: 4000, timeout: 45s, retries: 1}
    chatReport: {model: claude-haiku-5-5, effort: medium, maxTokens: 4000, timeout: 1m, retries: 1, callsPerHour: 6}
auth:
  enabled: true
  secret: "%s"
  ttl: 2h
  database: {host: localhost, port: "5432", user: postgres, dbName: postgres, sslMode: disable, schema: auth}
  redis: {address: localhost:6379}
`, secret), 0o600))

	return path
}

func TestOnlyAuthReadsTheSeedOutOfTheAuthBlock(t *testing.T) {
	secret, _ := cpsession.TestKeyPair()

	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile(authBlock(t, secret))))

	assert.Equal(t, secret, config.Auth.Secret)
	assert.Equal(t, 2*time.Hour, config.Auth.TTL)
	assert.True(t, config.Planet.Auth.Enabled)

	planetBlock := reflect.TypeOf(config.Planet.Auth)
	for i := range planetBlock.NumField() {
		assert.NotContains(t, strings.ToLower(planetBlock.Field(i).Name), "secret",
			"the planet block must carry nothing that could hold a signing key")
	}
}

func TestASecretThatIsNotASeedIsRefused(t *testing.T) {
	var config Config
	err := cpconfigs.Load(&config, cpconfigs.FromFile(authBlock(t, "not-a-seed")))
	require.ErrorContains(t, err, "auth.secret")
}

func TestTheExampleConfigReachesTheDatabaseBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "localhost", config.Planet.Database.Host)
	assert.Equal(t, "5432", config.Planet.Database.Port)
	assert.Equal(t, "postgres", config.Planet.Database.DBName)
	assert.Equal(t, "disable", config.Planet.Database.SSLMode)
	assert.Equal(t, "planet", config.Planet.Database.Schema)
	require.NotNil(t, config.Planet.Database.Pool.MaxOpenConns)
	assert.Equal(t, 4, *config.Planet.Database.Pool.MaxOpenConns)
}

func TestTheExampleConfigReachesThePlayerBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "player", config.Player.Database.Schema)
	require.NoError(t, config.Player.Database.Validate())
}

func TestTheExampleConfigReachesTheProgressionBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "progression", config.Progression.Database.Schema)
	require.NoError(t, config.Progression.Validate())
}

func TestTheExampleConfigReachesTheMissionsBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "missions", config.Missions.Database.Schema)
	require.NoError(t, config.Missions.Validate())
}

func TestTheExampleConfigReachesTheBonusesBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "bonuses", config.Bonuses.Database.Schema)
	require.NoError(t, config.Bonuses.Validate())
}

func TestTheBonusesModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "bonuses.database")
}

func TestTheExampleConfigReachesTheBoxesBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "boxes", config.Boxes.Database.Schema)
	require.NoError(t, config.Boxes.Validate())
}

func TestTheBoxesModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "boxes.database")
}

func TestTheExampleConfigReachesTheCoinsBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "coins", config.Coins.Database.Schema)
	require.NoError(t, config.Coins.Validate())
}

func TestTheCoinsModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "coins.database")
}

func TestTheExampleConfigReachesTheQuizzesBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "quizzes", config.Quizzes.Database.Schema)
	require.NoError(t, config.Quizzes.Validate())
}

func TestTheQuizzesModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "quizzes.database")
}

func TestTheMissionsModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "missions.database")
}

func TestTheFlagMissionsModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "flagmissions.database")
}

func TestThePlayerModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "player.database")
}

func TestTheProcessRefusesToStartWithoutADatabase(t *testing.T) {
	config := Config{}
	config.HTTPServer.BindAddress = "0.0.0.0:8080"

	require.ErrorContains(t, config.Validate(), "database: [host port user dbName sslMode schema] is empty")
}

func TestTheExampleConfigReachesTheChatDatabaseBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "chat", config.Chat.Database.Schema)
	assert.Equal(t, "localhost", config.Chat.Database.Host)
	assert.Equal(t, 720*time.Hour, config.Chat.Storage.Retention)
	require.NoError(t, config.Chat.Validate())
}

func TestChatWithoutADatabaseIsRefused(t *testing.T) {
	require.ErrorContains(t, Config{}.Validate(), "chat.database: [host port user dbName sslMode schema] is empty")
}

func TestAuthWithoutASecretIsRefused(t *testing.T) {
	config := Config{}
	config.HTTPServer.BindAddress = "0.0.0.0:8080"
	config.Auth.Enabled = true

	require.ErrorContains(t, config.Validate(), "auth.secret is empty")
}

func TestTheExampleConfigReachesTheAuthBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.False(t, config.Auth.Enabled, "the example must ship without auth")
	assert.Equal(t, "auth", config.Auth.Database.Schema)
	assert.Equal(t, 90*24*time.Hour, config.Auth.Sessions.GuestTTL)
	assert.Equal(t, 24*time.Hour, config.Auth.Sessions.ExtendEvery)
	assert.Equal(t, "session", config.Auth.Turnstile.Action)
	assert.Equal(t, 10, config.Auth.RateLimiter.Burst)
	assert.Equal(t, 30*24*time.Hour, config.Auth.Sessions.LinkedTTL)
	assert.False(t, config.Auth.SignIn.Enabled, "the example must ship without sign-in")
	assert.Equal(t, "http://localhost:5173/auth/callback", config.Auth.SignIn.RedirectURL)
	assert.Equal(t, 90*24*time.Hour, config.Auth.Prune.IdleFor)
	assert.Equal(t, time.Hour, config.Auth.Prune.Interval)
}

func TestTheProviderSecretsComeFromTheEnvironment(t *testing.T) {
	t.Setenv("auth.google.clientSecret", "google-secret")
	t.Setenv("auth.discord.clientSecret", "discord-secret")

	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "google-secret", config.Auth.Google.ClientSecret)
	assert.Equal(t, "discord-secret", config.Auth.Discord.ClientSecret)
}

func TestAuthWithoutADatabaseIsRefused(t *testing.T) {
	config := Config{}
	config.Auth.Enabled = true
	config.Auth.Secret = "a-secret"

	require.ErrorContains(t, config.Validate(), "auth.database: [host port user dbName sslMode schema] is empty")
}

func TestTheExampleConfigReachesTheScoringBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "scoring", config.Scoring.Database.Schema)
	require.NoError(t, config.Scoring.Database.Validate())
}

func TestTheScoringModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "scoring.database")
}

func TestTheExampleConfigReachesTheGamemasterBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "gamemaster", config.Gamemaster.Database.Schema)
	assert.Equal(t, 21*time.Hour, config.Gamemaster.DailyCutoff, "the days end at 21:00 UTC")
	require.NoError(t, config.Gamemaster.Validate())
}

func TestTheGamemasterModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "gamemaster.database")
}

func TestTheExampleConfigReachesTheFlagsBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "flags", config.Flags.Database.Schema)
	require.NoError(t, config.Flags.Validate())
}

func TestTheFlagsModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "flags.database")
}

func TestTheExampleConfigKeepsTheShopOff(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "shop", config.Shop.Database.Schema)
	assert.Empty(t, config.Shop.Stripe.SecretKey)
	assert.False(t, config.Shop.Wallet.LocalPayments)
	require.NoError(t, config.Shop.Validate())

	t.Setenv("shop.wallet.localPayments", "true")
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))
	assert.True(t, config.Shop.Wallet.LocalPayments)
	assert.False(t, config.Shop.Wallet.Enabled)
}

func TestTheProductionShopUsesLiveShekelTopUps(t *testing.T) {
	config := productionConfig(t).Shop
	require.NoError(t, config.Validate())
	assert.True(t, config.Sells())
	assert.True(t, config.Wallet.Enabled)
	assert.True(t, config.Wallet.LiveMode)
	assert.Equal(t, "txcd_10000000", config.Wallet.TaxCode)
	assert.Equal(t, "https://clickplanet.lol/play", config.Stripe.ReturnURL)

	// Either rollback switch must pass deployment checks without a matching code change.
	file := loadYAML(t, "../../../../deploy/vps/backend.yaml")
	assert.Equal(t, file.Bool("shop.wallet.pauseTopUps"), config.Wallet.PauseTopUps)
	assert.Equal(t, file.Bool("shop.wallet.localPayments"), config.Wallet.LocalPayments)
	config.Wallet.LocalPayments = !config.Wallet.LocalPayments
	require.NoError(t, config.Validate())
	config.Wallet.PauseTopUps = true
	require.NoError(t, config.Validate())
}

func TestTheProductionShopKeepsTheThreeDirectPlansForEarlierReceipts(t *testing.T) {
	config := productionConfig(t).Shop
	assert.Equal(t, uint32(400), config.Stripe.Plans.Week.Amount)
	assert.Equal(t, uint32(1000), config.Stripe.Plans.Month.Amount)
	assert.Equal(t, uint32(6000), config.Stripe.Plans.Year.Amount)
	config.Wallet.Enabled = false
	require.NoError(t, config.Validate())
}

func TestTheProductionShopKeepsTheBlackFridaySaleForDirectOrders(t *testing.T) {
	config := productionConfig(t)

	assert.Equal(t, shop.SaleConfig{
		Coupon: "BLACKFRIDAY2026", PercentOff: 50,
		From:  time.Date(2026, 11, 26, 17, 15, 0, 0, time.UTC),
		Until: time.Date(2026, 11, 30, 22, 59, 0, 0, time.UTC),
	}, config.Shop.Stripe.Sale)
}

func TestASaleWithNoEndIsRefused(t *testing.T) {
	config := productionConfig(t)
	config.Shop.Wallet.Enabled = false // Only direct checkout uses the flag sale.
	config.Shop.Stripe.Sale.Until = time.Time{}

	assert.ErrorContains(t, config.Shop.Validate(), "shop.stripe: sale")
}

func TestTheShopModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "shop.database")
}

func TestTheExampleConfigReachesTheSupportBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "support", config.Support.Database.Schema)
	assert.Equal(t, 90*24*time.Hour, config.Support.Retention)
	assert.Equal(t, time.Hour, config.Support.PruneInterval)
	assert.InDelta(t, 1.0/60, config.Support.RateLimiter.PerSecond, 1e-4, "one a minute")
	assert.Equal(t, 3, config.Support.RateLimiter.Burst)
	require.NoError(t, config.Support.Validate())
}

func TestTheSupportModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "support.database")
}

func TestTheExampleConfigReachesTheAlertsBlockOff(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.False(t, config.Alerts.Enabled)
	assert.Equal(t, "alerts", config.Alerts.Database.Schema)
	assert.Equal(t, "https://clickplanet.lol/play", config.Alerts.GameURL)
	assert.False(t, config.Auth.Discord.JoinServer, "a sign-in joins no server while the alerts are off")
	require.NoError(t, config.Alerts.Validate())
}

func TestTheExampleConfigReachesTheClipsBlock(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "clips", config.Clips.Database.Schema)
	assert.Equal(t, "localhost:6379", config.Clips.Redis.Address)
	require.NoError(t, config.Clips.Validate())
}

func TestTheClipsModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "clips.database")
}

func TestTheExampleConfigReachesThePromoBlockOff(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.Equal(t, "promo", config.Promo.Database.Schema)
	assert.False(t, config.Promo.Backgrounds.Enabled)
	assert.Equal(t, "https://media.clickplanet.lol", config.Promo.Backgrounds.PublicBaseURL)
	require.NoError(t, config.Promo.Validate())
}

func TestThePromoModuleWithNoDatabaseIsRefused(t *testing.T) {
	assert.ErrorContains(t, Config{}.Validate(), "promo.database")
}

func TestTheProductionBackgroundsShareTheSupportBucketAndItsKey(t *testing.T) {
	config := productionConfig(t)

	backgrounds := config.Promo.Backgrounds
	assert.True(t, backgrounds.Enabled)
	assert.Equal(t, config.Support.Attachments.Bucket, backgrounds.Bucket)
	assert.Equal(t, "https://media.clickplanet.lol", backgrounds.PublicBaseURL)
	require.NoError(t, config.Promo.Validate())

	config.Promo.Backgrounds.Bucket.SecretAccessKey = ""
	require.ErrorContains(t, config.Promo.Validate(), "promo.backgrounds.bucket")
}

func TestTheBackgroundsArePublicOnAnHTTPSOrigin(t *testing.T) {
	config := productionConfig(t)

	for _, base := range []string{
		"", "media.clickplanet.lol", "http://media.clickplanet.lol",
		"https://media.clickplanet.lol/promo", "https://media.clickplanet.lol?x=1", "https://",
	} {
		config.Promo.Backgrounds.PublicBaseURL = base
		require.ErrorContains(t, config.Promo.Validate(), "promo.backgrounds.publicBaseURL", base)
	}
	config.Promo.Backgrounds.PublicBaseURL = "https://media.clickplanet.lol/"
	require.NoError(t, config.Promo.Validate())
}

func TestTheExampleConfigReachesTheAttachments(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	attachments := config.Support.Attachments
	assert.False(t, attachments.Enabled, "the example has no bucket")
	assert.Equal(t, 10, attachments.MaxPerNote)
	assert.Equal(t, int64(50<<20), attachments.MaxBytes)
	assert.Equal(t, 10*time.Minute, attachments.UploadTTL)
	assert.Equal(t, time.Hour, attachments.LinkTTL)
	assert.Equal(t, "auto", attachments.Bucket.Region)
	assert.Equal(t, "clickplanet-media", attachments.Bucket.Name)
}

func productionConfig(t *testing.T) Config {
	t.Helper()

	const production = "../../../../deploy/vps/backend.yaml"
	file, err := os.ReadFile(production)
	require.NoError(t, err)
	seed, _ := cpsession.TestKeyPair()
	for _, anchor := range regexp.MustCompile(`env://([A-Za-z_][A-Za-z0-9_]*)`).FindAllStringSubmatch(string(file), -1) {
		t.Setenv(anchor[1], "a-secret")
	}
	t.Setenv("PUSH_VAPID_PRIVATE_KEY", "zqwh3rAVhw20HDXG1ZDcHypaYhHJ6zuEA_yxf8aq6cg")
	t.Setenv("SESSION_SECRET", seed)
	t.Setenv("MEDIA_BUCKET_SECRET", "the-bucket-secret")
	t.Setenv("MAILROOM_SECRET", "the-mailroom-secret-of-at-least-32-characters")
	t.Setenv("STRIPE_SECRET_KEY", "rk_live_the-shop")
	t.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_the-endpoint")
	t.Setenv("httpServer.allowedOrigin", "https://clickplanet.lol")
	t.Setenv("auth.admin.origin", "https://backoffice.clickplanet.lol")
	t.Setenv("auth.connector.issuer", "https://api.clickplanet.lol")
	t.Setenv("mcp.url", "https://api.clickplanet.lol/mcp")

	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile(production)))
	return config
}

func TestTheProductionConfigAnswersNotesThroughCloudflareAndTakesTheReplies(t *testing.T) {
	config := productionConfig(t)

	assert.Equal(t, "cloudflare", config.Support.Email.Delivery)
	assert.Equal(t, "support@clickplanet.lol", config.Support.Email.From)
	assert.Equal(t, config.Auth.Email.Cloudflare, config.Support.Email.Cloudflare, "auth's token sends both")
	assert.Equal(t, "the-mailroom-secret-of-at-least-32-characters", config.Support.Mailroom.Secret)
}

// The marketing mails go from news@, so a mail marked as spam weighs less on the sign-in codes, with the codes' token.
func TestTheProductionConfigSendsTheMarketingMailsFromNewsThroughCloudflare(t *testing.T) {
	config := productionConfig(t)

	emails := config.Promo.Emails
	assert.Equal(t, "cloudflare", emails.Delivery)
	assert.Equal(t, "news@clickplanet.lol", emails.From)
	assert.Equal(t, "ClickPlanet", emails.FromName)
	assert.Equal(t, "support@clickplanet.lol", emails.ReplyTo)
	assert.Equal(t, "https://api.clickplanet.lol/promo/unsubscribe", emails.OneClickURL)
	assert.Equal(t, config.Auth.Email.Cloudflare, emails.Cloudflare, "auth's token sends them")
	require.NoError(t, config.Promo.Validate())

	config.Promo.Emails.OneClickURL = "http://api.clickplanet.lol/promo/unsubscribe"
	require.ErrorContains(t, config.Promo.Validate(), "promo.emails.oneClickURL")
	config.Promo.Emails.OneClickURL, config.Promo.Emails.ReplyTo = "", "support"
	require.ErrorContains(t, config.Promo.Validate(), "promo.emails.replyTo")
}

func TestTheExampleAndTheLocalStackWriteTheMarketingMailsToTheLog(t *testing.T) {
	for _, path := range []string{"example.yaml", "../../../../deploy/backend.yaml"} {
		var config Config
		require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile(path)))

		assert.Equal(t, "log", config.Promo.Emails.Delivery, path)
		require.NoError(t, config.Promo.Validate(), path)
	}
}

// The antibot's rules are kept in postgres (antibot.rule_sets): a rule left in a file would be read by nothing.
func TestEveryAntibotKeyIsOneTheConfigReads(t *testing.T) {
	for _, path := range []string{"example.yaml", "../../../../deploy/vps/backend.yaml", "../../../../deploy/backend.yaml"} {
		t.Run(path, func(t *testing.T) {
			file := koanf.New(".")
			require.NoError(t, file.Load(kfile.Provider(path), yaml.Parser()))

			var config antibot.Config
			require.NoError(t, file.UnmarshalWithConf("antiBot", &config, koanf.UnmarshalConf{
				DecoderConfig: &mapstructure.DecoderConfig{
					DecodeHook:       mapstructure.StringToTimeDurationHookFunc(),
					ErrorUnused:      true,
					WeaklyTypedInput: true,
					Result:           &config,
				},
			}))
		})
	}
}

func TestTheExampleAndTheLocalStackPostNothing(t *testing.T) {
	for _, path := range []string{"example.yaml", "../../../../deploy/backend.yaml"} {
		var config Config
		require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile(path)))

		assert.Empty(t, config.Publishing.Zernio.APIKey, path)
		require.NoError(t, config.Publishing.Validate(), path)
	}
}

// productionConfig sets every env:// anchor of the file, ZERNIO_API_KEY among them.
func TestTheProductionConfigPostsWithTheRepositorysZernioKey(t *testing.T) {
	config := productionConfig(t)

	assert.Equal(t, "a-secret", config.Publishing.Zernio.APIKey)
	assert.Empty(t, config.Publishing.Zernio.BaseURL, "Zernio's own API")
	require.NoError(t, config.Publishing.Validate())
}

func TestTheProductionConfigTakesFilesInItsBucketAndNeedsItsSecret(t *testing.T) {
	config := productionConfig(t)

	attachments := config.Support.Attachments
	assert.True(t, attachments.Enabled)
	assert.Equal(t, "the-bucket-secret", attachments.Bucket.SecretAccessKey)
	assert.Equal(t, "918067992c114dc8f4fcea4aa7ac7921", attachments.Bucket.AccessKeyID)
	assert.Equal(t, "https://76f6f3883c3a531ae90d1dc4b96bf810.r2.cloudflarestorage.com", attachments.Bucket.Endpoint)
	assert.Equal(t, "clickplanet-media", attachments.Bucket.Name)
	assert.Equal(t, "auto", attachments.Bucket.Region)
	assert.Equal(t, int64(9<<30), attachments.MaxStoredBytes)
	require.NoError(t, config.Support.Validate())

	config.Support.Attachments.Bucket.SecretAccessKey = ""
	require.ErrorContains(t, config.Support.Validate(), "secretAccessKey",
		"a deploy before MEDIA_BUCKET_SECRET is set refuses the boot")
}

func TestTheProductionVideosShareTheSupportBucketAndItsKey(t *testing.T) {
	config := productionConfig(t)

	videos := config.Clips.Videos
	assert.True(t, videos.Enabled)
	assert.Equal(t, config.Support.Attachments.Bucket, videos.Bucket)
	require.NoError(t, config.Clips.Validate())

	config.Clips.Videos.Bucket.SecretAccessKey = ""
	require.ErrorContains(t, config.Clips.Validate(), "clips.videos.bucket")
}

func TestEveryModuleOfProductionTalksToTheSameRedis(t *testing.T) {
	config := productionConfig(t)

	for name, redis := range map[string]cpredis.Config{
		"auth": config.Auth.Redis, "chat": config.Chat.Redis, "announcements": config.Announcements.Redis,
		"player":      config.Player.Redis,
		"progression": config.Progression.Redis,
		"guides":      config.Guides.Redis,
		"scoring":     config.Scoring.Redis, "support": config.Support.Redis, "missions": config.Missions.Redis, "flagMissions": config.FlagMissions.Redis,
		"boxes": config.Boxes.Redis, "bonuses": config.Bonuses.Redis, "quizzes": config.Quizzes.Redis,
		"coins":   config.Coins.Redis,
		"antiBot": config.AntiBot.Redis, "gamemaster": config.Gamemaster.Redis, "clips": config.Clips.Redis,
		"alerts": config.Alerts.Redis, "vandalSquad": config.VandalSquad.Redis, "flags": config.Flags.Redis,
		"promo": config.Promo.Redis, "clashes": config.Clashes.Redis,
	} {
		assert.Equal(t, config.Planet.Redis, redis, "%s.redis is the planet's block", name)
	}
	assert.Equal(t, "redis:6379", config.Planet.Redis.Address)
	assert.Equal(t, "a-secret", config.Planet.Redis.Password, "from REDIS_PASSWORD")
}

func TestTheProductionAlertsAreWhole(t *testing.T) {
	config := productionConfig(t)

	require.True(t, config.Alerts.Enabled)
	assert.Equal(t, "alerts", config.Alerts.Database.Schema)
	assert.True(t, config.Auth.Discord.JoinServer, "a Discord sign-in joins the server")
	assert.Equal(t, "1310907949106860032", config.Alerts.Discord.GuildID, "an id, not a number YAML rounded")
	require.NoError(t, config.Alerts.Validate())
}

func TestTheVandalSquadPatrolsProduction(t *testing.T) {
	config := productionConfig(t)

	require.True(t, config.VandalSquad.Enabled)
	require.NoError(t, config.VandalSquad.Validate())
	assert.Equal(t, "vandalsquad", config.VandalSquad.Database.Schema)
}

func TestTheClashesPlayInProduction(t *testing.T) {
	config := productionConfig(t)

	assert.True(t, config.Clashes.Enabled)
	assert.Equal(t, "clashes", config.Clashes.Database.Schema)
	require.NoError(t, config.Clashes.Validate())
}

func TestTheExampleConfigOpensTheClashes(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.True(t, config.Clashes.Enabled)
	assert.Equal(t, "clashes", config.Clashes.Database.Schema)
	require.NoError(t, config.Clashes.Validate())
}

func TestTheExampleConfigReachesTheVandalSquadOff(t *testing.T) {
	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile("example.yaml")))

	assert.False(t, config.VandalSquad.Enabled)
	assert.Equal(t, time.Hour, config.VandalSquad.Window)
	assert.Equal(t, time.Minute, config.VandalSquad.Interval)
	assert.Equal(t, "https://clickplanet.lol/play", config.VandalSquad.GameURL)
	assert.Equal(t, "vandalsquad", config.VandalSquad.Database.Schema)
	config.VandalSquad.Enabled = true
	require.NoError(t, config.VandalSquad.Validate())
}

func TestTheAntibotKeepsItsKeysOutsideThePlanetsBlock(t *testing.T) {
	config := productionConfig(t)

	require.True(t, config.AntiBot.Enabled)
	assert.Equal(t, "antibot", config.AntiBot.Database.Schema)
	assert.Equal(t, 10*time.Minute, config.AntiBot.Defender.TrackWindow)
	require.NoError(t, config.AntiBot.Validate())
}

func TestTheProductionConfigConnectsClaudeOnTheAPIsDomain(t *testing.T) {
	const production = "../../../../deploy/vps/backend.yaml"
	file, err := os.ReadFile(production)
	require.NoError(t, err)
	seed, _ := cpsession.TestKeyPair()
	for _, anchor := range regexp.MustCompile(`env://([A-Za-z_][A-Za-z0-9_]*)`).FindAllStringSubmatch(string(file), -1) {
		t.Setenv(anchor[1], "a-secret")
	}
	t.Setenv("PUSH_VAPID_PRIVATE_KEY", "zqwh3rAVhw20HDXG1ZDcHypaYhHJ6zuEA_yxf8aq6cg")
	t.Setenv("SESSION_SECRET", seed)
	t.Setenv("MAILROOM_SECRET", "the-mailroom-secret-of-at-least-32-characters")
	t.Setenv("STRIPE_SECRET_KEY", "rk_live_the-shop")
	t.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_the-endpoint")
	t.Setenv("httpServer.allowedOrigin", "https://clickplanet.lol")
	t.Setenv("auth.admin.origin", "https://backoffice.clickplanet.lol")
	t.Setenv("auth.connector.issuer", "https://api.clickplanet.lol")
	t.Setenv("mcp.url", "https://api.clickplanet.lol/mcp")

	var config Config
	require.NoError(t, cpconfigs.Load(&config, cpconfigs.FromFile(production)))

	assert.True(t, config.Auth.Connector.Enabled)
	assert.True(t, config.MCP.Enabled)
	assert.Equal(t, "https://api.clickplanet.lol", config.Auth.Connector.Issuer)
	assert.Equal(t, "https://api.clickplanet.lol/mcp", config.MCP.URL)
	require.NoError(t, config.Auth.Validate())
	require.NoError(t, config.MCP.Validate())
	assert.NotEmpty(t, config.HTTPServer.AdminBindAddress, "the connector is served on the admin listener")
}

func TestProductionEvaluationsFitTheArbitrationBudget(t *testing.T) {
	file := loadYAML(t, "../../../../deploy/vps/backend.yaml")
	var config arbitration.Config
	require.NoError(t, file.UnmarshalWithConf("arbitration.evaluations", &config.Evaluations, koanf.UnmarshalConf{
		DecoderConfig: &mapstructure.DecoderConfig{ErrorUnused: true, Result: &config.Evaluations},
	}))
	c := config.Evaluations
	require.True(t, c.Enabled)
	require.NoError(t, c.Validate())
	assert.InDelta(t, 2, c.MonthlyDollars, 0.0001)
	assert.InDelta(t, 10, c.ArbitrationDollars, 0.0001)
	assert.InDelta(t, 1, c.MaxRunDollars, 0.0001)
	assert.Equal(t, 2, c.AdvicePerHour)
	assert.Equal(t, 1, c.FlagSubmission.DailySample)
	assert.Equal(t, 1, c.ChatReport.DailySample)
	assert.Zero(t, c.CheatingReport.DailySample)
	assert.Equal(t, 3, c.CheatingReport.CalibrationLimit)
}

// The judges' tests prove that arbitration sends the API what the judges sent before it, with these settings: the
// production config must be them, or the model reads something else.
func TestProductionJudgesWithTheSettingsTheJudgesHadBeforeArbitration(t *testing.T) {
	file := koanf.New(".")
	require.NoError(t, file.Load(kfile.Provider("../../../../deploy/vps/backend.yaml"), yaml.Parser()))
	var tasks arbitration.TasksConfig
	require.NoError(t, file.UnmarshalWithConf("arbitration.tasks", &tasks, koanf.UnmarshalConf{
		DecoderConfig: &mapstructure.DecoderConfig{
			DecodeHook: mapstructure.StringToTimeDurationHookFunc(), ErrorUnused: true, Result: &tasks,
		},
	}))

	assert.Equal(t, arbitration.TaskConfig{
		Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: 45 * time.Second, Retries: 1,
	}, tasks.FlagSubmission)
	assert.Equal(t, arbitration.TaskConfig{
		Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute, Retries: 1, CallsPerHour: 6,
	}, tasks.ChatReport)
}
