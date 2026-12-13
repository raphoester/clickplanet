package shop

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type WalletConfig struct {
	Enabled       bool
	LiveMode      bool
	TaxCode       string
	PauseTopUps   bool
	LocalPayments bool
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
	interceptors := []connect.Interceptor{cpconnect.NewSessionInterceptor(props.Sessions, clock, shopv1controller.ErrNoSession, nil,
		cpconnect.Identified(shopv1connect.WalletServiceGetMyWalletProcedure),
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
