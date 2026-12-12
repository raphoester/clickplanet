package shop

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type WalletConfig struct {
	Enabled bool
}

func (c Config) directPlans() (plans.Catalog, error) {
	if !c.Wallet.Enabled {
		return c.Stripe.catalog() //nolint:wrapcheck // the caller names the config block.
	}
	live, known := c.Stripe.keyMode()
	if !known || live || c.Cosmetics.LiveMode || !c.Stripe.on() ||
		!strings.HasPrefix(c.Stripe.WebhookSecret, "whsec_") || len(c.Stripe.WebhookSecret) == len("whsec_") {
		return plans.Catalog{}, errors.New("shop.wallet requires a test Stripe key, webhook secret and sandbox cosmetics")
	}
	// The empty catalog refuses both a new order and a resume before any Stripe call.
	return plans.Catalog{}, nil
}

func (c Config) directCosmetics(listed cosmetics.Catalog) cosmetics.Catalog {
	if c.Wallet.Enabled {
		return cosmetics.Catalog{}
	}
	return listed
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
	live, known := c.Stripe.keyMode()
	if err := store.CheckMode(ctx, c.Cosmetics.LiveMode || live || (c.Stripe.on() && !known)); err != nil {
		return false, fmt.Errorf("check wallet environment: %w", err)
	}
	return true, nil
}

func mountWallet(props cpbootstrap.Props, clock cptime.Clock, enabled bool, service *wallet.Service) error {
	var handlers shopv1controller.WalletService
	interceptors := []connect.Interceptor{cpconnect.NewSessionInterceptor(props.Sessions, clock, shopv1controller.ErrNoSession, nil,
		cpconnect.Identified(shopv1connect.WalletServiceGetMyWalletProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceCreateTopUpProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceGetMyTopUpProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceSpendShekelsProcedure),
		cpconnect.Identified(shopv1connect.WalletServiceGetMySpendProcedure),
	)}
	if service != nil {
		handlers.GetMyWalletHandler.Query = service
		handlers.GetMyTopUpHandler.Query = service
		handlers.GetMySpendHandler.Query = service
		if enabled {
			handlers.Catalog = service
			handlers.Checkout = service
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
