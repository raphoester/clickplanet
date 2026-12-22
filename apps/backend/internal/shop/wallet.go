package shop

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/margins"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/packsale"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/xsolla_gateway"
)

type WalletConfig struct {
	Enabled       bool
	LiveMode      bool
	TaxCode       string
	PauseTopUps   bool
	LocalPayments bool
	Xsolla        XsollaConfig
	// None: no sale.
	Sale PackSaleConfig
	Fees FeesConfig
}

// PackSaleConfig takes the same percent off the euro price of every pack, from one moment until another.
type PackSaleConfig struct {
	// sale, black_friday, christmas, new_year or season_start: the page's title.
	Name       string
	PercentOff uint32
	From       time.Time
	// The end, excluded.
	Until time.Time
}

// FeesConfig is the worst case a charge must survive. A field left at zero takes the default from Stripe's price
// list for an account in Bulgaria (stripe.com/en-bg/pricing).
type FeesConfig struct {
	// Stripe's fixed fee per charge: €0.26 for BLIK and MB WAY, €0.25 for cards.
	FixedCents uint32
	// The dearest percent: an international card 3.15%, its conversion 2%, Stripe Tax 0.5%.
	PercentBasisPoints uint32
	// The highest VAT in the EU: Hungary's 27%.
	VATPercent uint32
	// Stripe's smallest EUR charge.
	MinimumCents uint32
}

func (f FeesConfig) rule() (margins.Rule, error) {
	pick := func(value, fallback uint32) uint32 {
		if value == 0 {
			return fallback
		}
		return value
	}
	return margins.Snapshot{ //nolint:wrapcheck // the caller names the config block.
		FixedCents: pick(f.FixedCents, 26), PercentBasisPoints: pick(f.PercentBasisPoints, 565),
		VATPercent: pick(f.VATPercent, 27), MinimumCents: pick(f.MinimumCents, 50),
	}.Restore()
}

func (c PackSaleConfig) sale() (packsale.Sale, error) {
	if c == (PackSaleConfig{}) {
		return packsale.Sale{}, nil
	}
	return packsale.Snapshot{ //nolint:wrapcheck // the sale names what is wrong.
		Name: packsale.Name(c.Name), PercentOff: c.PercentOff, From: c.From, Until: c.Until,
	}.Restore()
}

// Xsolla sells at fixed item prices, so a sale would make the euro price differ by method.
func (c WalletConfig) pricing() (wallet.Pricing, error) {
	sale, err := c.Sale.sale()
	if err != nil {
		return wallet.Pricing{}, fmt.Errorf("sale: %w", err)
	}
	if sale.On() && c.Xsolla.Enabled {
		return wallet.Pricing{}, errors.New("sale: a sale needs xsolla.enabled false")
	}
	rule, err := c.Fees.rule()
	if err != nil {
		return wallet.Pricing{}, fmt.Errorf("fees: %w", err)
	}
	pricing, err := wallet.NewPricing(sale, rule)
	if err != nil {
		return wallet.Pricing{}, fmt.Errorf("prices: %w", err)
	}
	return pricing, nil
}

// XsollaConfig sells fixed packs for card-free methods. Xsolla is the seller: it collects, refunds and pays out.
// Its mode follows the wallet's, and a notice of the other mode is refused.
type XsollaConfig struct {
	// New orders. Off keeps the notifications and the recovery of earlier orders while credentials are set.
	Enabled       bool
	ProjectID     int
	APIKey        string
	WebhookSecret string
	// One Pay Station catalog item per pack, all priced in euros as the wallet's pack.
	Items   []XsollaItem
	Methods []XsollaMethod
}

type XsollaItem struct {
	Shekels uint32
	SKU     string
}

// XsollaMethod offers one card-free method in the listed countries, for the listed packs.
type XsollaMethod struct {
	Method string
	// Xsolla's id for the method, from its Pay Station settings.
	PaymentMethodID int
	Countries       []string
	Packs           []uint32
}

func (x XsollaConfig) configured() bool {
	return x.ProjectID != 0 || x.APIKey != "" || x.WebhookSecret != ""
}

// The gateway is built while credentials are set, for earlier orders. Only Enabled offers the methods to new ones.
func (c Config) xsollaGateway() (*xsolla_gateway.Gateway, wallet.Routes, error) {
	x := c.Wallet.Xsolla
	if !x.configured() {
		if x.Enabled {
			return nil, wallet.Routes{}, errors.New("enabled requires a project id, an API key and a webhook secret")
		}
		return nil, wallet.Routes{}, nil
	}
	if x.Enabled && !c.Wallet.Enabled {
		return nil, wallet.Routes{}, errors.New("enabled requires shop.wallet.enabled")
	}
	skus := make(map[uint32]string, len(x.Items))
	for _, item := range x.Items {
		if _, seen := skus[item.Shekels]; seen {
			return nil, wallet.Routes{}, fmt.Errorf("two items for %d Shekels", item.Shekels)
		}
		skus[item.Shekels] = item.SKU
	}
	ids := make(map[wallet.Method]int, len(x.Methods))
	routes := make([]wallet.Route, 0, len(x.Methods))
	for _, m := range x.Methods {
		method := wallet.Method(m.Method)
		route := wallet.Route{Method: method, Packs: m.Packs}
		for _, country := range m.Countries {
			route.Countries = append(route.Countries, wallet.Country(country))
		}
		for _, pack := range m.Packs {
			if skus[pack] == "" {
				return nil, wallet.Routes{}, fmt.Errorf("%s sells %d Shekels, which has no item", m.Method, pack)
			}
		}
		ids[method] = m.PaymentMethodID
		routes = append(routes, route)
	}
	table, err := wallet.NewRoutes(routes)
	if err != nil {
		return nil, wallet.Routes{}, fmt.Errorf("methods: %w", err)
	}
	gateway, err := xsolla_gateway.New(xsolla_gateway.Config{
		ProjectID: x.ProjectID, APIKey: x.APIKey, WebhookSecret: x.WebhookSecret, LiveMode: c.walletLiveMode(),
		ReturnURL: c.Stripe.ReturnURL, SKUs: skus, PaymentMethods: ids,
	})
	if err != nil {
		return nil, wallet.Routes{}, err //nolint:wrapcheck // the caller names the config block.
	}
	return gateway, table, nil
}

func (c Config) directPlans() (plans.Catalog, error) {
	if !c.Wallet.Enabled {
		return c.Stripe.catalog() //nolint:wrapcheck // the caller names the config block.
	}
	live := c.Wallet.LiveMode
	if !c.matchesWalletMode(live) {
		return plans.Catalog{}, errors.New("shop.wallet requires a webhook and matching Stripe key, wallet and cosmetics modes")
	}
	if (live || c.Wallet.TaxCode != "") && !stripe_gateway.ValidTaxCode(c.Wallet.TaxCode) {
		return plans.Catalog{}, errors.New("shop.wallet.taxCode requires a Stripe product tax code")
	}
	if live {
		back, err := url.Parse(c.Stripe.ReturnURL)
		if err != nil || back.Scheme != "https" || back.Hostname() == "" || back.User != nil {
			return plans.Catalog{}, errors.New("shop.wallet requires an HTTPS return URL in live mode")
		}
	}
	// The empty catalog refuses both a new order and a resume before any Stripe call.
	return plans.Catalog{}, nil
}

func (c Config) matchesWalletMode(mode bool) bool {
	live, known := c.Stripe.keyMode()
	secret, ok := strings.CutPrefix(c.Stripe.WebhookSecret, "whsec_")
	return known && live == mode && c.Cosmetics.LiveMode == mode && ok && secret != "" &&
		!strings.ContainsAny(c.Stripe.SecretKey+secret, " \t\r\n")
}

func (c Config) directCosmetics(listed cosmetics.Catalog) cosmetics.Catalog {
	if c.Wallet.Enabled {
		// Earlier direct purchases still need signed confirmations and refunds in their original mode.
		return cosmetics.Catalog{LiveMode: listed.LiveMode}
	}
	return listed
}

// Turning off the wallet restores direct sales. Recovery then follows the Stripe key
// and the stored orders, even if the entire wallet block was removed.
func (c Config) walletLiveMode() bool {
	if c.Wallet.Enabled {
		return c.Wallet.LiveMode
	}
	live, _ := c.Stripe.keyMode()
	return live
}

type walletHistory interface {
	HasOrders(context.Context) (bool, error)
	CheckMode(context.Context, bool) error
}

// On a direct-only installation one existence check at boot avoids a wallet query on every credit or checkout.
// A paused wallet still needs confirmations, delivery, refunds and the guard against overlapping purchases.
func (c Config) needsWallet(ctx context.Context, store walletHistory) (bool, error) {
	if !c.Wallet.Enabled {
		hasOrders, err := store.HasOrders(ctx)
		if err != nil {
			return false, fmt.Errorf("read wallet history: %w", err)
		}
		if !hasOrders {
			return false, nil
		}
	}
	mode := c.walletLiveMode()
	if (c.Wallet.Enabled || c.Stripe.on() || c.Cosmetics.LiveMode) && !c.matchesWalletMode(mode) {
		return false, fmt.Errorf("%w: mismatched wallet, cosmetics or Stripe configuration", wallet.ErrUnavailable)
	}
	if err := store.CheckMode(ctx, mode); err != nil {
		return false, fmt.Errorf("check wallet environment: %w", err)
	}
	return true, nil
}

func mountWallet(props cpbootstrap.Props, clock cptime.Clock, config WalletConfig, service *wallet.Service) error {
	var handlers shopv1controller.WalletService
	interceptors := []connect.Interceptor{cpconnect.NewSessionInterceptor(
		props.Sessions, clock, shopv1controller.ErrNoSession, nil,
		cpconnect.Identified(shopv1connect.WalletServiceGetMyWalletProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceGetMyStreakRepairProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceCreateTopUpProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceGetMyTopUpProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceSpendShekelsProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceGetMySpendProcedure),
	)}
	if service != nil {
		handlers.Catalog = service
		handlers.Enabled = config.Enabled
		handlers.TopUpsPaused = config.Enabled && config.PauseTopUps
		handlers.GetMyWalletHandler.Query = service
		handlers.GetMyTopUpHandler.Query = service
		handlers.GetMySpendHandler.Query = service
		if config.Enabled {
			handlers.GetMyStreakRepairHandler.Query = service
			if !config.PauseTopUps {
				handlers.Checkout = service
			}
			handlers.Purchases = service
		}
		limiter := cpratelimit.New("shop-wallet-limiter", cpratelimit.Config{Burst: 8, PerSecond: 1}, clock)
		props.Runners.Add(limiter)
		interceptors = append(interceptors, cpconnect.NewRateLimitInterceptor(limiter, errors.New("too many wallet requests"),
			shopv1connect.WalletServiceCreateTopUpProcedure, shopv1connect.WalletServiceGetMyTopUpProcedure,
			shopv1connect.WalletServiceSpendShekelsProcedure))
	}
	return props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return shopv1connect.NewWalletServiceHandler(handlers, append(options, connect.WithReadMaxBytes(4096))...)
	}, interceptors...)
}
