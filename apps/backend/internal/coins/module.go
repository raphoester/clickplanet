package coins

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1/bonusesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1/coinsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1/flagsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/adjust_coins_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/buy_bonus_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/buy_flag_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_balance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_balance_handler/balance_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_coins_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_coins_handler/coins_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_offers_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_offers_handler/offers_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_rules_handler/rules_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/save_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/commands/keep_days_played_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	flagtime_purchases "github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/postgres_purchase_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/postgres_sale_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/rpc_flags_credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/usecases/buy_flag_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/usecases/deliver_flag_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/usecases/forget_flag_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers/postgres_offers_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers/rpc_bonuses_unlocks"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played/postgres_played_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played/usecases/forget_days_played_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played/usecases/keep_days_played_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/postgres_purchase_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/rpc_planet_grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/buy_bonus_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/deliver_purchase_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/forget_purchases_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates/postgres_rates_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rules/save_rules_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rules/save_rules_usecase/audit_save_rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/bonus_bought_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/flag_time_bought_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/log_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/missions_done_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/postgres_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/adjust_coins_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/adjust_coins_usecase/audit_adjust_coins"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/forget_wallet_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/pay_missions_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const moduleName = "coins"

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

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the coins to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}

	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the coins to redis: %w", err)
	}
	closeStores := func() {
		_ = streams.Close()
		_ = db.Close()
	}

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		closeStores()
		return fmt.Errorf("failed to dial the other modules: %w", err)
	}
	planet := planetv1connect.NewInternalServiceClient(internal, baseURL)
	bonuses := bonusesv1connect.NewInternalServiceClient(internal, baseURL)
	flags := flagsv1connect.NewInternalServiceClient(internal, baseURL)

	coinRates := postgres_rates_store.New(db)
	onSale := postgres_offers_store.New(db)
	store := postgres_wallet_store.New(db)
	bought := postgres_purchase_store.New(db)
	flagTimeSale := postgres_sale_store.New(db)
	flagTimeBought := flagtime_purchases.New(db)
	daysPlayed := postgres_played_store.New(db)
	missionsDone, missionsErr := cpredis.Subscribe(ctx, streams, "coins-missions-done",
		log_subscriber.New(missions_done_subscriber.New(pay_missions_usecase.New(db, store, coinRates, clock)), props.Logger))
	forgotten, forgottenErr := cpredis.Subscribe(ctx, streams, "coins-forgotten",
		log_subscriber.New(player_forgotten_subscriber.New(forget_wallet_usecase.New(store)), props.Logger))
	purchasesForgotten, purchasesForgottenErr := cpredis.Subscribe(ctx, streams, "coins-purchases-forgotten",
		log_subscriber.New(player_forgotten_subscriber.New(forget_purchases_usecase.New(bought)), props.Logger))
	bonusesBought, bonusesBoughtErr := cpredis.Subscribe(ctx, streams, "coins-bonuses-bought",
		log_subscriber.New(bonus_bought_subscriber.New(deliver_purchase_usecase.New(
			db, rpc_planet_grants.New(planet), store, bought, clock)), props.Logger))
	flagTimeForgotten, flagTimeForgottenErr := cpredis.Subscribe(ctx, streams, "coins-flag-time-forgotten",
		log_subscriber.New(player_forgotten_subscriber.New(forget_flag_time_usecase.New(flagTimeBought)), props.Logger))
	daysForgotten, daysForgottenErr := cpredis.Subscribe(ctx, streams, "coins-days-played-forgotten",
		log_subscriber.New(player_forgotten_subscriber.New(forget_days_played_usecase.New(daysPlayed)), props.Logger))
	// Flag time is held by the flags module: the coins ask it, in its words, from their own fact.
	flagTimeHeld, flagTimeHeldErr := cpredis.Subscribe(ctx, streams, "coins-flag-time-bought",
		log_subscriber.New(flag_time_bought_subscriber.New(deliver_flag_time_usecase.New(
			db, rpc_flags_credits.New(flags), store, flagTimeBought, clock)), props.Logger))
	// Progression tells the days each account played, in the coins' words: nothing asks progression.
	daysKept, daysKeptErr := cpredis.Handle(ctx, streams, log_subscriber.New(keep_days_played_handler.New(
		keep_days_played_usecase.New(db, daysPlayed)), props.Logger))
	if err := errors.Join(missionsErr, forgottenErr, purchasesForgottenErr, bonusesBoughtErr, flagTimeForgottenErr,
		daysForgottenErr, flagTimeHeldErr, daysKeptErr); err != nil {
		closeStores()
		return fmt.Errorf("failed to subscribe the coins module: %w", err)
	}
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, cpredis.CloseAfter(streams, props.Logger,
		missionsDone, forgotten, purchasesForgotten, bonusesBought, flagTimeForgotten, daysForgotten, flagTimeHeld, daysKept,
		cpoutbox.NewRelay("coins-outbox", db, streams, props.Logger))))

	service := coinsv1controller.CoinService{
		GetBalanceHandler: get_balance_handler.New(balance_query.NewPostgresQuery(db)),
		GetOffersHandler:  get_offers_handler.New(offers_query.NewPostgresQuery(db)),
		BuyBonusHandler: buy_bonus_handler.New(buy_bonus_usecase.New(
			db, store, bought, offers.NewShelf(onSale, rpc_bonuses_unlocks.New(bonuses)), cpoutbox.New(db), clock)),
		BuyFlagTimeHandler: buy_flag_time_handler.New(buy_flag_time_usecase.New(
			db, store, flagTimeBought, flagtime.NewShelf(flagTimeSale, daysPlayed), cpoutbox.New(db), clock)),
	}
	if err := props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return coinsv1connect.NewCoinServiceHandler(service, options...)
	}, coinsv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics)); err != nil {
		return fmt.Errorf("failed to mount coins.v1.CoinService: %w", err)
	}

	admin := coinsv1controller.AdminService{
		GetRulesHandler: get_rules_handler.New(rules_query.NewPostgresQuery(db)),
		SaveRulesHandler: save_rules_handler.New(
			audit_save_rules.New(save_rules_usecase.New(db, coinRates, onSale, flagTimeSale), props.Logger)),
		GetCoinsHandler: get_coins_handler.New(coins_query.NewPostgresQuery(db)),
		AdjustCoinsHandler: adjust_coins_handler.New(
			audit_adjust_coins.New(adjust_coins_usecase.New(db, store, clock), props.Logger)),
	}
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return coinsv1connect.NewAdminServiceHandler(admin, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount coins.v1.AdminService: %w", err)
	}

	return nil
}
