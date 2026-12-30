package shop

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
	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1/chatv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1/flagsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/postgres_checkout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/usecases/check_expiry_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/usecases/stop_sales_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce/postgres_inputs"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce/usecases/save_inputs_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics/postgres_cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys/postgres_journey_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/postgres_inbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/usecases/receive_notice_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/usecases/receive_notice_usecase/log_receive_notice"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/grant_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/grant_time_usecase/log_grant_time"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/pay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_refused_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_refused_usecase/log_refund_refused"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_rejected_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_rejected_usecase/log_refund_rejected"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_time_usecase/log_take_back_time"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/postgres_renewal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/usecases/hear_renewal_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/usecases/stop_renewal_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_paid_time"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_payables"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler/report_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_journey_funnel_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_journey_funnel_handler/journey_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_checkout_handler/checkout_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_sale_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_source_funnel_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_source_funnel_handler/funnel_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/list_my_renewals_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/list_my_renewals_handler/renewals_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/list_plans_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/save_commerce_inputs_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/stop_renewal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/use_credit_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripecontroller/receive_notice_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/refused_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/rejected_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/removed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/taken_back_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/taken_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/fulfillment"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/postgres_wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/xsollacallback"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/xsollacallback/log_receive_xsolla"
)

const moduleName = "shop"

const (
	stripeTimeout = 15 * time.Second
	// A Stripe event is a few kilobytes; an invoice with its lines, a few tens.
	maxNoticeBytes = 1 << 20
)

func NewModule(config Config) cpbootstrap.Module {
	return newModule(config, provider)
}

func newModule(config Config, makeGateway func(Config) (gateway, error)) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name:    moduleName,
		Enabled: true,
		DiSequence: func(ctx context.Context, props cpbootstrap.Props) error {
			stripeAPI, err := makeGateway(config)
			if err != nil {
				return fmt.Errorf("shop provider: %w", err)
			}
			return build(ctx, config, props, stripeAPI)
		},
	}
}

// Stripe's API, in the shop's words.
type gateway interface {
	cosmetics.Gateway
	wallet.Gateway
	create_checkout_usecase.Pages
	stop_renewal_usecase.Subscriptions
	pay_usecase.Intents
	refund_rejected_usecase.Refunder
}

func build(ctx context.Context, config Config, props cpbootstrap.Props, stripeAPI gateway) error {
	clock := cptime.SystemClock{}
	catalog, err := config.directPlans()
	if err != nil {
		return fmt.Errorf("shop.stripe: %w", err)
	}
	decorationCatalog, err := config.cosmeticCatalog()
	if err != nil {
		return fmt.Errorf("shop.cosmetics: %w", err)
	}
	xsolla, routes, err := config.xsollaGateway()
	if err != nil {
		return fmt.Errorf("shop.wallet.xsolla: %w", err)
	}
	pricing, err := config.Wallet.pricing()
	if err != nil {
		return fmt.Errorf("shop.wallet: %w", err)
	}
	walletLive := config.walletLiveMode()

	internal, baseURL, err := props.Internal.Dial()
	if err != nil {
		return fmt.Errorf("dial the shop's internal services: %w", err)
	}
	flags := flagsv1connect.NewInternalServiceClient(internal, baseURL)

	db := cppg.New(config.Database)
	if err := db.ConnectCtx(ctx); err != nil {
		return fmt.Errorf("failed to connect the shop to postgres: %w", err)
	}
	if err := db.Migrate(ctx, migrations.FS); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to migrate the %s schema: %w", config.Database.Schema, err)
	}
	collection := postgres_cosmetics.New(db).InMode(config.Cosmetics.LiveMode)
	if err := collection.CheckMode(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("shop.cosmetics: %w", err)
	}
	walletStore := postgres_wallet.New(db).InMode(walletLive)
	needsWallet, err := config.needsWallet(ctx, walletStore)
	if err != nil {
		_ = db.Close()
		return fmt.Errorf("shop.wallet: %w", err)
	}
	streams := cpredis.New(config.Redis, props.Metrics)
	if err := streams.ConnectCtx(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("failed to connect the shop to redis: %w", err)
	}
	paid, renewed, opened := postgres_payment_store.New(db), postgres_renewal_store.New(db), postgres_checkout_store.New(db)
	salesStop := removed_subscriber.Subscriber{
		Removals: opened,
		Stop:     stop_sales_usecase.UseCase{Clock: clock, Pages: opened, Renewals: renewed, Gateway: stripeAPI},
	}
	removed, err := cpredis.Subscribe(ctx, streams, "shop-stop-removed-flags", salesStop)
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("subscribe to removed flags: %w", err)
	}
	_, modeKnown := config.Stripe.keyMode()
	returns := fulfillment.Withdrawn{
		Returns: wallet.FlagReturns{Tx: db, Payments: paid, Store: walletStore, Live: walletLive, ModeKnown: modeKnown},
	}
	withdrawn, err := cpredis.Subscribe(ctx, streams, "shop-return-withdrawn-flags", returns)
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("subscribe to withdrawn flag approvals: %w", err)
	}
	// A flag rejected after it was paid for is refunded, and its renewal cancelled.
	rejected, err := cpredis.Subscribe(ctx, streams, "shop-refund-rejected", rejected_subscriber.Subscriber{
		Refund: log_refund_rejected.New(refund_rejected_usecase.New(clock, opened, paid, renewed, stripeAPI), props.Logger),
		Sales:  salesStop, Returns: returns,
	})
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe to flags.v1.SubmissionRejected: %w", err)
	}
	// Each payment asks the flags module for its time, and a refund or a dispute lost asks it back.
	paidTime := rpc_paid_time.New(flags)
	granted, err := cpredis.Subscribe(ctx, streams, "shop-grant-time", taken_subscriber.New(log_grant_time.New(
		grant_time_usecase.New(db, paidTime, paid, cpoutbox.New(db), clock), props.Logger)))
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe to shop.v1.PaymentTaken: %w", err)
	}
	takenBack, err := cpredis.Subscribe(ctx, streams, "shop-take-back-time", taken_back_subscriber.New(
		log_take_back_time.New(take_back_time_usecase.New(paidTime), props.Logger)))
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe to shop.v1.PaymentTakenBack: %w", err)
	}
	// A payment the flags module refused bought nothing: it is refunded, and its renewal cancelled.
	refused, err := cpredis.Subscribe(ctx, streams, "shop-refund-refused", refused_subscriber.New(
		log_refund_refused.New(refund_refused_usecase.New(paid, renewed, stripeAPI), props.Logger)))
	if err != nil {
		_ = streams.Close()
		_ = db.Close()
		return fmt.Errorf("failed to subscribe to shop.v1.PaymentRefused: %w", err)
	}
	checkout := create_checkout_usecase.New(clock, catalog, rpc_payables.New(flags),
		create_checkout_usecase.Stores{DB: db, Renewals: renewed, Checkouts: opened}, stripeAPI)
	sales := cosmetics.New(clock, config.directCosmetics(decorationCatalog), collection, stripeAPI)
	reports := postgres_journey_store.New(db, clock, props.Logger)
	subscribers := []cpbootstrap.Runner{removed, withdrawn, rejected, granted, takenBack, refused, cpoutbox.NewRelay("shop-outbox", db, streams, props.Logger)}
	var shekels *wallet.Service
	if needsWallet {
		checkout.CheckPendingWith(walletStore)
		delivery := fulfillment.New(checkout, flags, progressionv1connect.NewInternalServiceClient(internal, baseURL))
		var topUps wallet.Gateway
		if config.Stripe.on() {
			topUps = stripeAPI
		}
		shekels = wallet.New(clock, decorationCatalog, walletStore, topUps, delivery).
			InMode(walletLive).WithTaxCode(config.Wallet.TaxCode).WithLocalPayments(config.Wallet.LocalPayments).
			WithPricing(pricing)
		switch {
		case xsolla != nil && config.Wallet.Xsolla.Enabled:
			shekels.WithXsolla(xsolla, routes)
		case xsolla != nil:
			shekels.WithoutNewXsollaOrders(xsolla)
		}
		restore, err := cpredis.Subscribe(ctx, streams, "shop-restore-shekels", fulfillment.Rejected(shekels))
		if err != nil {
			_ = streams.Close()
			_ = db.Close()
			return fmt.Errorf("subscribe to rejected flag purchases: %w", err)
		}
		subscribers = append(subscribers, restore)
	}
	// Not a closer: closers run before the runners stop, and the relay uses the pool.
	runners := []cpbootstrap.Runner{reports, cpredis.CloseAfter(streams, props.Logger, subscribers...)}
	if shekels != nil {
		runners = append(runners, wallet.Recovery{Service: shekels, Logger: props.Logger})
	}
	if config.acceptsCosmetics() {
		runners = append(runners, cosmetics.Recovery{Sales: sales, Logger: props.Logger})
	}
	props.Runners.Add(cppg.CloseAfter(db, props.Logger, runners...))

	if err := mountCosmetics(props, clock, db, decorationCatalog, sales, chatv1connect.NewInternalServiceClient(internal, baseURL)); err != nil {
		return fmt.Errorf("failed to mount shop.v1.CosmeticService: %w", err)
	}
	if err := mountWallet(props, clock, config.Wallet, shekels); err != nil {
		return fmt.Errorf("failed to mount shop.v1.WalletService: %w", err)
	}
	if err := mountJourneys(props, clock, config.Sells(), reports); err != nil {
		return err
	}
	plansListed := list_plans_handler.New(catalog, clock)
	receipts := checkout_query.NewPostgresQuery(db)
	if config.Stripe.on() {
		probes := cpratelimit.New("shop-checkout-expiry", cpratelimit.Config{Burst: 1, PerSecond: 1.0 / 15}, clock)
		props.Runners.Add(probes)
		receipts = receipts.WithExpiryCheck(check_expiry_usecase.New(clock, stripeAPI, opened), probes)
	}
	if err := props.RPC.Mount(
		func(options ...connect.HandlerOption) (string, http.Handler) {
			return shopv1connect.NewShopServiceHandler(shopv1controller.ShopService{
				ListPlansHandler:      plansListed,
				CreateCheckoutHandler: create_checkout_handler.New(checkout),
				UseCreditHandler:      use_credit_handler.New(checkout),
				GetMyCheckoutHandler:  get_my_checkout_handler.New(receipts),
				ListMyRenewalsHandler: list_my_renewals_handler.New(renewals_query.NewPostgresQuery(db)),
				StopRenewalHandler:    stop_renewal_handler.New(stop_renewal_usecase.New(clock, renewed, stripeAPI)),
			}, options...)
		},
		shopv1controller.NewSessionInterceptor(props.Sessions, clock, props.Metrics),
	); err != nil {
		return fmt.Errorf("failed to mount shop.v1.ShopService: %w", err)
	}
	// Startup verified the mode against any earlier orders, including paused wallets.
	// Direct-only reports need no wallet tables.
	var reportWalletLive *bool
	if needsWallet {
		reportWalletLive = &walletLive
	}
	if err := props.InternalRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return shopv1connect.NewInternalServiceHandler(shopv1controller.InternalService{
			GetSaleHandler:         get_sale_handler.New(plansListed),
			GetSourceFunnelHandler: get_source_funnel_handler.New(funnel_query.NewPostgresQuery(db, reportWalletLive)),
		}, options...)
	}); err != nil {
		return fmt.Errorf("failed to mount shop.v1.InternalService: %w", err)
	}

	commerceLimiter := cpratelimit.New("commerce-limiter", cpratelimit.Config{Burst: 8, PerSecond: 1}, clock)
	props.Runners.Add(commerceLimiter)
	if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return shopv1connect.NewAdminServiceHandler(shopv1controller.AdminService{
			GetCommerceReportHandler:  get_commerce_report_handler.New(report_query.NewPostgresQuery(db, reportWalletLive), clock),
			GetJourneyFunnelHandler:   get_journey_funnel_handler.New(journey_query.NewPostgresQuery(db, clock, reportWalletLive)),
			SaveCommerceInputsHandler: save_commerce_inputs_handler.New(save_inputs_usecase.New(postgres_inputs.New(db), clock)),
		}, append(options, connect.WithReadMaxBytes(16<<10))...)
	}, shopv1controller.NewOperatorInterceptor(), shopv1controller.NewAdminRateLimitInterceptor(commerceLimiter)); err != nil {
		return fmt.Errorf("failed to mount shop.v1.AdminService: %w", err)
	}

	// No secret, no notice: a request nobody can sign is never served.
	if config.Stripe.on() {
		inbox := postgres_inbox.New(db)
		planNotices := receive_notice_usecase.New(
			pay_usecase.New(db, inbox, paid, stripeAPI, cpoutbox.New(db)),
			take_back_usecase.New(db, inbox, paid, cpoutbox.New(db)),
			hear_renewal_usecase.New(db, inbox, renewed, opened, stripeAPI),
			inbox,
		)
		var receiver log_receive_notice.Executor = planNotices
		if config.acceptsCosmetics() {
			receiver = receive_notice_usecase.WithCosmetics{Sales: sales, Plans: planNotices}
		}
		if shekels != nil {
			receiver = receive_notice_usecase.WithWallet{Next: receiver, Wallet: shekels}
		}
		receive := log_receive_notice.New(receiver, props.Logger)
		reader := stripe_gateway.NewReader(config.Stripe.WebhookSecret)
		if live, known := config.Stripe.keyMode(); known {
			reader = reader.WithMode(live)
		}
		if err := props.AdminHTTP.Handle("POST "+receive_notice_handler.Path, receive_notice_handler.New(
			reader, receive, maxNoticeBytes,
		)); err != nil {
			return fmt.Errorf("failed to mount Stripe's webhook endpoint: %w", err)
		}
	}

	// No credentials, no route: a notice nobody can sign is never served.
	if xsolla != nil && shekels != nil {
		if err := props.AdminHTTP.Handle("POST "+xsollacallback.Path, xsollacallback.New(
			log_receive_xsolla.New(shekels, props.Logger), maxNoticeBytes,
		)); err != nil {
			return fmt.Errorf("failed to mount Xsolla's webhook endpoint: %w", err)
		}
	}

	props.Logger.Info("shop built", slog.String("schema", config.Database.Schema), slog.Bool("on", config.Stripe.on()))
	return nil
}

type Config struct {
	// What the shop sold, and the outbox of what it tells of its payments.
	Database cppg.Config
	// Where it tells of its payments and hears them, and hears the flags rejected.
	Redis     cpredis.Config
	Stripe    StripeConfig
	Cosmetics CosmeticsConfig
	Wallet    WalletConfig
}

// The shop is off with no key or no webhook secret: no plan is on sale and no Stripe event is read.
type StripeConfig struct {
	// A restricted key (rk_) or a secret key (sk_), with the rights the shop uses: Checkout Sessions, Subscriptions and
	// Refunds written, Invoices and Invoice Payments read. Top-ups also read Payment Intents, Charges,
	// Refunds and Disputes.
	SecretKey string
	// The webhook endpoint's signing secret (whsec_).
	WebhookSecret string
	// The game's page Stripe sends the buyer back to, with a navigation hint and the checkout reference.
	ReturnURL string
	Plans     PlansConfig
	// None: no sale.
	Sale SaleConfig
}

// A Stripe coupon taken off every plan's first payment, from one moment until another.
type SaleConfig struct {
	// Made by the owner in Stripe, limited to the flags' products, redeemable until Until.
	Coupon string
	// What the coupon takes off, as the page shows it: 50 is half.
	PercentOff uint32
	From       time.Time
	// The end, excluded: the coupon's redeem_by.
	Until time.Time
}

// Each plan's Stripe price, and what it charges, taxes included, as the page shows it.
type PlansConfig struct {
	Week  PriceConfig
	Month PriceConfig
	Year  PriceConfig
}

type PriceConfig struct {
	PriceID string
	// In the currency's smallest unit: 400 is 4.00 EUR.
	Amount   uint32
	Currency string
}

// Sells is true while the shop is on: a flag is then paid for before its review.
func (c Config) Sells() bool {
	return c.Stripe.on()
}

func (c StripeConfig) keyMode() (live, known bool) {
	for _, prefix := range []string{"sk_", "rk_"} {
		if strings.HasPrefix(c.SecretKey, prefix+"live_") && len(c.SecretKey) > len(prefix+"live_") {
			return true, true
		}
		if strings.HasPrefix(c.SecretKey, prefix+"test_") && len(c.SecretKey) > len(prefix+"test_") {
			return false, true
		}
	}
	return false, false
}

func (c StripeConfig) on() bool {
	return c.SecretKey != "" && c.WebhookSecret != ""
}

func (c StripeConfig) catalog() (plans.Catalog, error) {
	if !c.on() {
		return plans.Catalog{}, nil
	}
	sale, err := c.Sale.sale()
	if err != nil {
		return plans.Catalog{}, fmt.Errorf("sale: %w", err)
	}
	catalog, err := plans.NewCatalog(
		sale,
		plans.Price{
			Plan: plans.Week, ID: plans.PriceID(c.Plans.Week.PriceID), Amount: c.Plans.Week.Amount,
			Currency: c.Plans.Week.Currency,
		},
		plans.Price{
			Plan: plans.Month, ID: plans.PriceID(c.Plans.Month.PriceID), Amount: c.Plans.Month.Amount,
			Currency: c.Plans.Month.Currency,
		},
		plans.Price{
			Plan: plans.Year, ID: plans.PriceID(c.Plans.Year.PriceID), Amount: c.Plans.Year.Amount,
			Currency: c.Plans.Year.Currency,
		},
	)
	if err != nil {
		return plans.Catalog{}, fmt.Errorf("plans: %w", err)
	}
	return catalog, nil
}

func (c SaleConfig) sale() (plans.Sale, error) {
	if c == (SaleConfig{}) {
		return plans.Sale{}, nil
	}
	return plans.SaleSnapshot{ //nolint:wrapcheck // the sale names what is wrong.
		Coupon: plans.CouponID(c.Coupon), PercentOff: c.PercentOff, From: c.From, Until: c.Until,
	}.Restore()
}

func (c Config) Validate() error {
	var errs []error
	if err := c.Database.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("shop.database: %w", err))
	}
	if err := c.Redis.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("shop.redis: %w", err))
	}
	if _, err := c.cosmeticCatalog(); err != nil {
		errs = append(errs, fmt.Errorf("shop.cosmetics: %w", err))
	}
	if _, err := c.directPlans(); err != nil {
		errs = append(errs, fmt.Errorf("shop.stripe: %w", err))
	}
	if _, _, err := c.xsollaGateway(); err != nil {
		errs = append(errs, fmt.Errorf("shop.wallet.xsolla: %w", err))
	}
	if _, err := c.Wallet.pricing(); err != nil {
		errs = append(errs, fmt.Errorf("shop.wallet: %w", err))
	}
	stripeConfig := c.Stripe
	if (stripeConfig.SecretKey == "") != (stripeConfig.WebhookSecret == "") {
		errs = append(errs, errors.New("shop.stripe: give both secretKey and webhookSecret, or neither to keep the "+
			"shop off"))
	}
	if !stripeConfig.on() {
		return errors.Join(errs...)
	}
	if !strings.HasPrefix(stripeConfig.SecretKey, "sk_") && !strings.HasPrefix(stripeConfig.SecretKey, "rk_") {
		errs = append(errs, errors.New("shop.stripe.secretKey is no Stripe key: sk_ or rk_"))
	}
	if !strings.HasPrefix(stripeConfig.WebhookSecret, "whsec_") {
		errs = append(errs, errors.New("shop.stripe.webhookSecret is no webhook secret: whsec_"))
	}
	if back, err := url.Parse(stripeConfig.ReturnURL); err != nil || back.Host == "" ||
		(back.Scheme != "https" && back.Hostname() != "localhost") {
		errs = append(errs, fmt.Errorf("shop.stripe.returnURL is %q, and must be the game's page, such as "+
			"https://clickplanet.lol/play", stripeConfig.ReturnURL))
	}
	return errors.Join(errs...)
}

func provider(config Config) (gateway, error) {
	walletLive := config.walletLiveMode()
	var stripeAPI gateway = stripe_gateway.Off{}
	if config.Stripe.on() {
		returnURL, err := url.Parse(config.Stripe.ReturnURL)
		if err != nil {
			return stripeAPI, fmt.Errorf("shop.stripe.returnURL: %w", err)
		}
		stripeAPI = stripe_gateway.New(stripe.NewClient(config.Stripe.SecretKey, stripe.WithBackends(
			stripe.NewBackendsWithConfig(&stripe.BackendConfig{HTTPClient: &http.Client{Timeout: stripeTimeout}}),
		)), returnURL).WithCosmeticMode(config.Cosmetics.LiveMode).
			WithTopUps(config.Stripe.SecretKey, walletLive)
	}
	return stripeAPI, nil
}
