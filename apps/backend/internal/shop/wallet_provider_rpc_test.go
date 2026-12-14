package shop_test

import (
	"context"
	"crypto/sha1" //nolint:gosec // Reproduce Pay Station's webhook format.
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/postgres_wallet"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/xsolla_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/xsollacallback"
)

const xsollaSecret = "test-secret"

// Only the calls to Xsolla are stubbed. Notices go through the real adapter.
type payStation struct {
	*xsolla_gateway.Gateway
	opened []wallet.TopUp
}

func (g *payStation) OpenTopUp(_ context.Context, o wallet.TopUp) (checkouts.Page, error) {
	g.opened = append(g.opened, o)
	return checkouts.Page{Session: "xs_test_order_123", URL: "https://sandbox-secure.xsolla.com/paystation4/?token=test"}, nil
}

func (*payStation) TopUpResult(context.Context, wallet.TopUp) (wallet.Result, error) {
	return wallet.Result{State: wallet.Pending}, nil
}

const (
	wireCard    = shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD
	wireVoucher = shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PAYSAFECARD
	wirePhone   = shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PHONE_CREDIT
)

type xsollaShop struct {
	clock    *cptime.FixedClock
	service  *wallet.Service
	gateway  *payStation
	callback http.Handler
}

func newXsollaShop(t *testing.T) xsollaShop {
	t.Helper()
	clock := cptime.NewFixedClock(time.Now().UTC().Truncate(time.Second))
	store := postgres_wallet.New(server.OpenNewSchema(t, "shop", migrations.FS))
	service := wallet.New(clock, cosmetics.Catalog{}, store, &walletProvider{}, nil).WithTaxCode("txcd_10000000")
	adapter, err := xsolla_gateway.New(xsolla_gateway.Config{
		ProjectID: 42, APIKey: "test-key", WebhookSecret: xsollaSecret, ReturnURL: "https://example.test/play",
		SKUs:           map[uint32]string{50: "cp_shekel_50", 125: "cp_shekel_125"},
		PaymentMethods: map[wallet.Method]int{wallet.Paysafecard: 57, wallet.PhoneCredit: 1738},
	})
	require.NoError(t, err)
	routes, err := wallet.NewRoutes([]wallet.Route{
		{Method: wallet.Paysafecard, Countries: []wallet.Country{"DE", "PL"}, Packs: []uint32{50, 125}},
		{Method: wallet.PhoneCredit, Countries: []wallet.Country{"DE"}, Packs: []uint32{50}},
	})
	require.NoError(t, err)
	gateway := &payStation{Gateway: adapter}
	service.WithXsolla(gateway, routes)
	return xsollaShop{clock: clock, service: service, gateway: gateway, callback: xsollacallback.New(service, 1<<16)}
}

func (s xsollaShop) send(t *testing.T, body string, want int) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, xsollacallback.Path, strings.NewReader(body))
	r.Header.Set("Authorization", fmt.Sprintf("Signature %x", sha1.Sum([]byte(body+xsollaSecret)))) //nolint:gosec // Xsolla's format.
	w := httptest.NewRecorder()
	s.callback.ServeHTTP(w, r)
	require.Equal(t, want, w.Code, w.Body.String())
}

func from[T any](country string, message *T) *connect.Request[T] {
	r := asWalletBuyer("buyer", message)
	if country != "" {
		r.Header().Set("Cf-Ipcountry", country)
	}
	return r
}

func TestTheCatalogOffersCardFreeMethodsByCountry(t *testing.T) {
	s := newXsollaShop(t)
	methods := func(config shop.WalletConfig, country string) map[uint32][]shopv1.WalletPaymentMethod {
		t.Helper()
		client := walletClient(t, s.clock, config, s.service)
		catalog, err := client.GetWalletCatalog(t.Context(), from(country, &shopv1.GetWalletCatalogRequest{}))
		require.NoError(t, err)
		out := map[uint32][]shopv1.WalletPaymentMethod{}
		for _, pack := range catalog.Msg.GetPacks() {
			if len(pack.GetMethods()) > 0 {
				out[pack.GetQuantity()] = pack.GetMethods()
			}
		}
		return out
	}
	on := shop.WalletConfig{Enabled: true}

	assert.Equal(t, map[uint32][]shopv1.WalletPaymentMethod{
		50:  {wireCard, wireVoucher, wirePhone},
		125: {wireCard, wireVoucher},
	}, methods(on, "DE"))
	assert.Equal(t, map[uint32][]shopv1.WalletPaymentMethod{
		50: {wireCard, wireVoucher}, 125: {wireCard, wireVoucher},
	}, methods(on, "PL"))
	assert.Empty(t, methods(on, "TR"))
	assert.Empty(t, methods(on, "XX"))
	assert.Empty(t, methods(on, ""))
	assert.Empty(t, methods(shop.WalletConfig{Enabled: true, PauseTopUps: true}, "DE"))
}

func TestCreateTopUpTakesTheCountryCloudflareSaw(t *testing.T) {
	s := newXsollaShop(t)
	client := walletClient(t, s.clock, shop.WalletConfig{Enabled: true}, s.service)
	start := func(method shopv1.WalletPaymentMethod) *shopv1.CreateTopUpRequest {
		return &shopv1.CreateTopUpRequest{
			Quantity: 50, ExpectedCents: 200, OperationId: uuid.NewString(), StartsNow: true, Method: method,
		}
	}

	_, err := client.CreateTopUp(t.Context(), from("DE", start(99)))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	_, err = client.CreateTopUp(t.Context(), from("PL", start(wirePhone)))
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	_, err = client.CreateTopUp(t.Context(), from("", start(wireVoucher)))
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))

	request := start(wirePhone)
	page, err := client.CreateTopUp(t.Context(), from("DE", request))
	require.NoError(t, err)
	assert.Equal(t, wirePhone, page.Msg.GetMethod())
	assert.NotEmpty(t, page.Msg.GetUrl())
	require.Len(t, s.gateway.opened, 1)
	assert.Equal(t, wallet.Country("DE"), s.gateway.opened[0].Country)

	again, err := client.CreateTopUp(t.Context(), from("DE", request))
	require.NoError(t, err)
	assert.Equal(t, page.Msg.GetId(), again.Msg.GetId())
	assert.Empty(t, again.Msg.GetUrl())
	request.Method = wireVoucher
	_, err = client.CreateTopUp(t.Context(), from("DE", request))
	assert.Equal(t, connect.CodeAlreadyExists, connect.CodeOf(err))
	assert.Len(t, s.gateway.opened, 1)
}

func TestCreateTopUpRefusesCardFreeMethodsWhileTheSwitchIsOff(t *testing.T) {
	s := newXsollaShop(t)
	s.service.WithoutNewXsollaOrders(s.gateway)
	client := walletClient(t, s.clock, shop.WalletConfig{Enabled: true}, s.service)

	_, err := client.CreateTopUp(t.Context(), from("DE", &shopv1.CreateTopUpRequest{
		Quantity: 50, ExpectedCents: 200, OperationId: uuid.NewString(), StartsNow: true, Method: wireVoucher,
	}))

	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	assert.Empty(t, s.gateway.opened)
}

func TestAnXsollaPaymentCreditsOnceThenARefundTakesItBack(t *testing.T) {
	s := newXsollaShop(t)
	client := walletClient(t, s.clock, shop.WalletConfig{Enabled: true}, s.service)
	page, err := client.CreateTopUp(t.Context(), from("DE", &shopv1.CreateTopUpRequest{
		Quantity: 50, ExpectedCents: 200, OperationId: uuid.NewString(), StartsNow: true, Method: wireVoucher,
	}))
	require.NoError(t, err)
	id := page.Msg.GetId()
	check := func(state shopv1.WalletState, balance int64) {
		t.Helper()
		receipt, err := client.GetMyTopUp(t.Context(), from("DE", &shopv1.GetMyTopUpRequest{Id: id}))
		require.NoError(t, err)
		assert.Equal(t, state, receipt.Msg.GetState())
		assert.Equal(t, balance, receipt.Msg.GetBalance())
		assert.Equal(t, wireVoucher, receipt.Msg.GetMethod())
	}

	s.send(t, `{"notification_type":"user_validation","settings":{"project_id":42},"user":{"id":"`+id+`"}}`, http.StatusNoContent)
	s.send(t, `{"notification_type":"user_validation","settings":{"project_id":42},"user":{"id":"`+uuid.NewString()+`"}}`,
		http.StatusBadRequest)
	check(shopv1.WalletState_WALLET_STATE_PENDING, 0)

	paid := paidNotice(id, s.clock.Now())
	s.send(t, paid, http.StatusNoContent)
	s.send(t, paid, http.StatusNoContent)
	check(shopv1.WalletState_WALLET_STATE_PAID, 50)
	s.send(t, strings.Replace(paid, `"amount":"2.0000"`, `"amount":"0.0100"`, 1), http.StatusBadRequest)

	s.send(t, `{"notification_type":"refund","settings":{"project_id":42},"transaction":{"id":456,"dry_run":1}}`,
		http.StatusNoContent)
	s.send(t, paid, http.StatusNoContent)
	check(shopv1.WalletState_WALLET_STATE_REVERSED, 0)
}

func paidNotice(order string, at time.Time) string {
	return `{"notification_type":"order_paid","user":{"external_id":"` + order + `","country":"DE"},` +
		`"items":[{"sku":"cp_shekel_50","quantity":1,"type":"virtual_good","amount":"2.0000"}],` +
		`"order":{"id":123,"status":"paid","mode":"sandbox","currency_type":"real","currency":"EUR","amount":"2.0000"},` +
		`"billing":{"settings":{"project_id":42},"transaction":{"id":456,"dry_run":1,"payment_method":57,` +
		`"payment_date":"` + at.Format(time.RFC3339) + `"},"payment_details":{` +
		`"payment":{"currency":"EUR","amount":2},"payout":{"currency":"EUR","amount":1.37},` +
		`"xsolla_fee":{"currency":"EUR","amount":0.1},"payment_method_fee":{"currency":"EUR","amount":0.2}}}}`
}
