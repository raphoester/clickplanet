package xsolla_gateway

import (
	"context"
	//nolint:gosec // Test fixtures must reproduce Xsolla's documented SHA-1 signature.
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const (
	testOrder  = "035f36d3-7710-4ce0-a0cf-88429e933d45"
	testSecret = "test-secret"
)

func testConfig() Config {
	return Config{
		ProjectID: 42, APIKey: "test-key", WebhookSecret: testSecret, ReturnURL: "https://game.example/play?tab=wallet",
		SKUs:           map[uint32]string{50: "cp_shekel_50", 125: "cp_shekel_125", 350: "cp_shekel_350", 1000: "cp_shekel_1000"},
		PaymentMethods: map[wallet.Method]int{wallet.Paysafecard: 57, wallet.PhoneCredit: 1738, wallet.Epin: 3058},
	}
}

func testGateway(t *testing.T, config Config, server *httptest.Server) *Gateway {
	t.Helper()
	g, err := New(config)
	require.NoError(t, err)
	if server != nil {
		g.storeURL, g.client = server.URL, server.Client()
	}
	return g
}

func pack(quantity uint32) wallet.Quote {
	for _, q := range wallet.Packs() {
		if q.Quantity == quantity {
			return q
		}
	}
	panic("unknown pack")
}

func topUp(method wallet.Method, quantity uint32, country wallet.Country) wallet.TopUp {
	return wallet.TopUp{ID: wallet.ID(testOrder), Method: method, Country: country, Quote: pack(quantity)}
}

func TestOpenTopUpAsksForOneSandboxOrderWithTheCountryLocked(t *testing.T) {
	var request map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v3/project/42/admin/payment/token", r.URL.Path)
		user, pass, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "42", user)
		assert.Equal(t, "test-key", pass)
		data, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.NoError(t, json.Unmarshal(data, &request))
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"token":"tok+sandbox","order_id":123}`)
	}))
	defer server.Close()

	page, err := testGateway(t, testConfig(), server).OpenTopUp(t.Context(), topUp(wallet.PhoneCredit, 125, "DE"))
	require.NoError(t, err)

	assert.Equal(t, checkouts.SessionID("xs_test_order_123"), page.Session)
	assert.Equal(t, sandboxPayURL+url.QueryEscape("tok+sandbox"), page.URL)
	assert.Equal(t, true, request["sandbox"])
	assert.Equal(t, map[string]any{
		"id":      map[string]any{"value": testOrder},
		"country": map[string]any{"value": "DE", "allow_modify": false},
	}, request["user"])
	assert.Equal(t, map[string]any{"items": []any{map[string]any{"sku": "cp_shekel_125", "quantity": float64(1)}}}, request["purchase"])
	settings, _ := request["settings"].(map[string]any)
	assert.Equal(t, "EUR", settings["currency"])
	assert.InDelta(t, 1738, settings["payment_method"], 0)
	assert.NotContains(t, settings, "external_id")
	back, err := url.Parse(settings["return_url"].(string))
	require.NoError(t, err)
	assert.Equal(t, url.Values{"tab": {"wallet"}, "shekels": {"paid"}, "order": {testOrder}}, back.Query())
}

func TestOpenTopUpOpensTheLivePageInLiveMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Sandbox bool `json:"sandbox"`
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		assert.False(t, request.Sandbox)
		_, _ = io.WriteString(w, `{"token":"live","order_id":9}`)
	}))
	defer server.Close()
	config := testConfig()
	config.LiveMode = true
	order := topUp(wallet.Paysafecard, 1000, "PL")
	order.LiveMode = true

	page, err := testGateway(t, config, server).OpenTopUp(t.Context(), order)

	require.NoError(t, err)
	assert.Equal(t, livePayURL+"live", page.URL)
}

func TestOpenTopUpRefusesWhatItDoesNotSell(t *testing.T) {
	config := testConfig()
	delete(config.SKUs, 1000)
	g := testGateway(t, config, nil)
	live := topUp(wallet.Paysafecard, 50, "DE")
	live.LiveMode = true
	withSKU := topUp(wallet.Paysafecard, 50, "DE")
	withSKU.SKU = "stripe-sku"
	for name, order := range map[string]wallet.TopUp{
		"card":               topUp(wallet.Card, 50, "DE"),
		"unknown country":    topUp(wallet.Paysafecard, 50, ""),
		"largest pack":       topUp(wallet.Paysafecard, 3000, "DE"),
		"pack without a SKU": topUp(wallet.Paysafecard, 1000, "DE"),
		"other mode":         live,
		"a Stripe SKU":       withSKU,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := g.OpenTopUp(t.Context(), order)
			assert.ErrorIs(t, err, wallet.ErrUnavailable)
		})
	}
}

func TestNewRefusesAnUnsafeConfig(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"no secret":          func(c *Config) { c.WebhookSecret = " " },
		"no project":         func(c *Config) { c.ProjectID = 0 },
		"http in live":       func(c *Config) { c.LiveMode, c.ReturnURL = true, "http://game.example/play" },
		"relative return":    func(c *Config) { c.ReturnURL = "/play" },
		"largest pack":       func(c *Config) { c.SKUs[3000] = "cp_shekel_3000" },
		"same SKU twice":     func(c *Config) { c.SKUs[125] = "cp_shekel_50" },
		"SKU with a space":   func(c *Config) { c.SKUs[50] = "cp shekel" },
		"card method":        func(c *Config) { c.PaymentMethods[wallet.Card] = 1 },
		"method id zero":     func(c *Config) { c.PaymentMethods[wallet.Epin] = 0 },
		"same method id":     func(c *Config) { c.PaymentMethods[wallet.Epin] = 57 },
		"unknown method":     func(c *Config) { c.PaymentMethods["bank"] = 9 },
		"negative method id": func(c *Config) { c.PaymentMethods[wallet.PhoneCredit] = -1 },
	} {
		t.Run(name, func(t *testing.T) {
			config := testConfig()
			change(&config)
			_, err := New(config)
			assert.Error(t, err)
		})
	}
	sandbox := testConfig()
	sandbox.ReturnURL = "http://localhost:5173/play"
	_, err := New(sandbox)
	assert.NoError(t, err)
}

func TestVerifyReadsARealCardPayment(t *testing.T) {
	raw := fixture(t, "order_paid_card_usd.json")

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	require.NoError(t, err)
	assert.Equal(t, wallet.XsollaNotice{
		Kind: wallet.XsollaPaid, Order: wallet.ID(testOrder), Session: "xs_test_order_822146342", Quote: pack(50),
		Transaction: 1000000001,
		PaidAt:      time.Date(2026, 12, 14, 7, 10, 26, 0, time.UTC),
		Settlement: wallet.Settlement{
			Transaction: 1000000001, PaymentMethod: 1380, PaymentMethodName: "Bank card",
			Payment: wallet.Money{Amount: "2.49", Currency: "USD"}, Payout: wallet.Money{Amount: "1.78", Currency: "EUR"},
			XsollaFee: wallet.Money{Amount: "0.12", Currency: "USD"}, MethodFee: wallet.Money{Amount: "0.13", Currency: "USD"},
		},
	}, n)
}

func TestVerifyReadsARealPaysafecardPaymentInZloty(t *testing.T) {
	raw := fixture(t, "order_paid_paysafecard_pln.json")

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	require.NoError(t, err)
	assert.Equal(t, pack(125), n.Quote)
	assert.Equal(t, wallet.Settlement{
		Transaction: 1000000002, PaymentMethod: 57, PaymentMethodName: "paysafecard",
		Payment: wallet.Money{Amount: "19.02", Currency: "PLN"}, Payout: wallet.Money{Amount: "2.72", Currency: "EUR"},
		XsollaFee: wallet.Money{Amount: "0.95", Currency: "PLN"}, MethodFee: wallet.Money{Amount: "1.96", Currency: "PLN"},
	}, n.Settlement)
}

func TestVerifyReadsARealUserValidation(t *testing.T) {
	raw := fixture(t, "user_validation.json")

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	require.NoError(t, err)
	assert.Equal(t, wallet.XsollaNotice{Kind: wallet.XsollaUser, Order: wallet.ID(testOrder)}, n)
}

func TestVerifyRefusesABadSignatureBeforeReadingTheBody(t *testing.T) {
	raw := fixture(t, "order_paid_card_usd.json")
	g := testGateway(t, testConfig(), nil)
	for name, authorization := range map[string]string{
		"other secret":  sign(raw, "other"),
		"no prefix":     sign(raw, testSecret)[len("Signature "):],
		"short":         "Signature deadbeef",
		"empty":         "",
		"other body":    sign(append([]byte(" "), raw...), testSecret),
		"not a hex sum": "Signature " + string(make([]byte, 40)),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := g.Verify(raw, authorization)
			assert.ErrorIs(t, err, wallet.ErrSignature)
		})
	}
	_, err := g.Verify([]byte("not json"), "Signature 00")
	assert.ErrorIs(t, err, wallet.ErrSignature)
}

func TestVerifyRefusesASignedNoticeThatDoesNotMatch(t *testing.T) {
	g := testGateway(t, testConfig(), nil)
	for name, change := range map[string]func(map[string]any){
		"other project":       func(n map[string]any) { at(n, "billing", "settings")["project_id"] = 43 },
		"live order":          func(n map[string]any) { at(n, "order")["mode"] = "default" },
		"live transaction":    func(n map[string]any) { at(n, "billing", "transaction")["dry_run"] = 0 },
		"other price":         func(n map[string]any) { at(n, "order")["amount"] = "2.0100" },
		"other item price":    func(n map[string]any) { item(n)["amount"] = "0.0100" },
		"other currency":      func(n map[string]any) { at(n, "order")["currency"] = "USD" },
		"virtual currency":    func(n map[string]any) { at(n, "order")["currency_type"] = "virtual" },
		"two items":           func(n map[string]any) { n["items"] = append(n["items"].([]any), n["items"].([]any)[0]) },
		"two packs":           func(n map[string]any) { item(n)["quantity"] = 2 },
		"bonus item":          func(n map[string]any) { item(n)["is_bonus"] = true },
		"free item":           func(n map[string]any) { item(n)["is_free"] = true },
		"unknown SKU":         func(n map[string]any) { item(n)["sku"] = "cp_shekel_3000" },
		"other pack":          func(n map[string]any) { item(n)["sku"] = "cp_shekel_125" },
		"no order":            func(n map[string]any) { delete(at(n, "user"), "external_id") },
		"order not a UUID":    func(n map[string]any) { at(n, "user")["external_id"] = "12" },
		"no transaction":      func(n map[string]any) { at(n, "billing", "transaction")["id"] = 0 },
		"no payment date":     func(n map[string]any) { delete(at(n, "billing", "transaction"), "payment_date") },
		"no method":           func(n map[string]any) { delete(at(n, "billing", "transaction"), "payment_method") },
		"payout in exponent":  func(n map[string]any) { at(n, "billing", "payment_details", "payout")["amount"] = json.Number("1e2") },
		"payout without unit": func(n map[string]any) { at(n, "billing", "payment_details", "payout")["currency"] = "" },
	} {
		t.Run(name, func(t *testing.T) {
			notice := decode(t, fixture(t, "order_paid_card_usd.json"))
			change(notice)
			raw := encode(t, notice)
			_, err := g.Verify(raw, sign(raw, testSecret))
			assert.ErrorIs(t, err, wallet.ErrInvalid)
		})
	}
}

func TestALiveGatewayRefusesASandboxNotice(t *testing.T) {
	config := testConfig()
	config.LiveMode = true
	raw := fixture(t, "order_paid_card_usd.json")

	_, err := testGateway(t, config, nil).Verify(raw, sign(raw, testSecret))

	assert.ErrorIs(t, err, wallet.ErrInvalid)
}

func TestVerifyReadsACancellationWithoutPaymentDetails(t *testing.T) {
	raw := []byte(`{"notification_type":"order_canceled","items":[{"sku":"cp_shekel_350","quantity":1,"amount":"9.8000"}],` +
		`"order":{"id":77,"mode":"sandbox","currency_type":"real","currency":"EUR","amount":"9.8000","status":"canceled"},` +
		`"user":{"external_id":"` + testOrder + `"},"billing":{"settings":{"project_id":42}}}`)

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	require.NoError(t, err)
	assert.Equal(t, wallet.XsollaNotice{
		Kind: wallet.XsollaCanceled, Order: wallet.ID(testOrder), Session: "xs_test_order_77", Quote: pack(350),
	}, n)
}

func TestVerifyReadsAFullRefund(t *testing.T) {
	raw := fixture(t, "refund.json")

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	require.NoError(t, err)
	assert.Equal(t, wallet.XsollaNotice{Kind: wallet.XsollaRefunded, Order: wallet.ID(testOrder), Transaction: 1000000002}, n)
}

func TestVerifyReadsAPartialRefundAsAShareOfThePayment(t *testing.T) {
	raw := fixture(t, "partial_refund.json")

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	require.NoError(t, err)
	assert.Equal(t, wallet.XsollaPartialRefund, n.Kind)
	assert.Equal(t, wallet.ID(testOrder), n.Order)
	assert.Equal(t, int64(1000000002), n.Transaction)
	assert.Equal(t, wallet.Money{Amount: "9.51", Currency: "PLN"}, n.Refunded)
	assert.Equal(t, wallet.Money{Amount: "19.02", Currency: "PLN"}, n.Paid)
	assert.Regexp(t, `^xs_partial_1000000002_[0-9a-f]{16}$`, n.RefundID)
}

func TestTwoEqualPartialRefundsAreTwoRefunds(t *testing.T) {
	g := testGateway(t, testConfig(), nil)
	refund := func(change func(map[string]any)) string {
		notice := decode(t, fixture(t, "partial_refund.json"))
		change(notice)
		raw := encode(t, notice)
		n, err := g.Verify(raw, sign(raw, testSecret))
		require.NoError(t, err)
		return n.RefundID
	}
	first := refund(func(map[string]any) {})

	assert.Equal(t, first, refund(func(map[string]any) {}), "a retry of one notice")
	assert.NotEqual(t, first, refund(func(n map[string]any) {
		at(n, "refund_details")["date"] = "2026-12-20T11:00:01+03:00"
	}), "the same amount refunded a second later")
	assert.NotEqual(t, first, refund(func(n map[string]any) {
		at(n, "purchase", "total")["amount"] = json.Number("4.00")
	}), "another amount")
}

func TestAPartialRefundWithoutADateIsKnownByItsOtherFields(t *testing.T) {
	g := testGateway(t, testConfig(), nil)
	dated := fixture(t, "partial_refund.json")
	withDate, err := g.Verify(dated, sign(dated, testSecret))
	require.NoError(t, err)
	refund := func(change func(map[string]any)) wallet.XsollaNotice {
		t.Helper()
		notice := decode(t, fixture(t, "partial_refund.json"))
		delete(at(notice, "refund_details"), "date")
		change(notice)
		raw := encode(t, notice)
		n, err := g.Verify(raw, sign(raw, testSecret))
		require.NoError(t, err)
		return n
	}

	undated := refund(func(map[string]any) {})

	assert.False(t, withDate.Undated)
	assert.True(t, undated.Undated)
	assert.Equal(t, wallet.ID(testOrder), undated.Order)
	assert.Equal(t, withDate.Refunded, undated.Refunded)
	assert.NotEqual(t, withDate.RefundID, undated.RefundID)
	assert.Equal(t, undated.RefundID, refund(func(map[string]any) {}).RefundID, "a retry of one notice")
	assert.NotEqual(t, undated.RefundID, refund(func(n map[string]any) {
		at(n, "purchase", "total")["amount"] = json.Number("4.00")
	}).RefundID, "another amount")
}

func TestALiveGatewayRefusesASandboxRefund(t *testing.T) {
	config := testConfig()
	config.LiveMode = true
	raw := fixture(t, "refund.json")

	_, err := testGateway(t, config, nil).Verify(raw, sign(raw, testSecret))

	assert.ErrorIs(t, err, wallet.ErrInvalid)
}

func TestVerifyCreditsThePaidItemBesideBonusItems(t *testing.T) {
	g := testGateway(t, testConfig(), nil)
	for name, bonus := range map[string]map[string]any{
		"webhook version 1, priced at zero": {"sku": "cp_skin_gift", "quantity": 1, "amount": "0.0000"},
		"webhook version 2, marked bonus":   {"sku": "cp_skin_gift", "quantity": 1, "amount": "0", "is_bonus": true},
		"marked free":                       {"sku": "cp_skin_gift", "quantity": 3, "amount": "0", "is_free": true},
		"another pack as a gift":            {"sku": "cp_shekel_125", "quantity": 1, "amount": "0.0000", "is_bonus": true},
	} {
		t.Run(name, func(t *testing.T) {
			notice := decode(t, fixture(t, "order_paid_card_usd.json"))
			notice["items"] = append([]any{bonus}, notice["items"].([]any)...)
			raw := encode(t, notice)

			n, err := g.Verify(raw, sign(raw, testSecret))

			require.NoError(t, err)
			assert.Equal(t, pack(50), n.Quote)
			assert.Equal(t, int64(1000000001), n.Settlement.Transaction)
		})
	}
}

func TestVerifyRefusesAPaidNoticeWithASecondPricedItem(t *testing.T) {
	notice := decode(t, fixture(t, "order_paid_card_usd.json"))
	notice["items"] = append(notice["items"].([]any), map[string]any{"sku": "cp_skin_gift", "quantity": 1, "amount": "1.0000"})
	raw := encode(t, notice)

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	assert.ErrorIs(t, err, wallet.ErrInvalid)
	assert.Equal(t, wallet.XsollaNotice{
		Kind: wallet.XsollaPaid, Order: wallet.ID(testOrder), Session: "xs_test_order_822146342", Transaction: 1000000001,
	}, n, "a refused payment still names the order and the transaction")
}

func TestVerifyRefusesAChangedPrice(t *testing.T) {
	notice := decode(t, fixture(t, "order_paid_card_usd.json"))
	at(notice, "order")["amount"] = "1.5000"
	item(notice)["amount"] = "1.5000"
	raw := encode(t, notice)

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	assert.ErrorIs(t, err, wallet.ErrInvalid)
	assert.Equal(t, wallet.ID(testOrder), n.Order)
}

func TestARefundNamesShopsOrderWhenXsollaGivesIt(t *testing.T) {
	g := testGateway(t, testConfig(), nil)
	named := []byte(`{"notification_type":"refund","settings":{"project_id":42},"user":{"id":"` + testOrder + `"},` +
		`"transaction":{"id":5,"dry_run":1}}`)
	n, err := g.Verify(named, sign(named, testSecret))
	require.NoError(t, err)
	assert.Equal(t, wallet.ID(testOrder), n.Order)

	stranger := []byte(`{"notification_type":"refund","settings":{"project_id":42},"user":{"id":"player-7"},` +
		`"transaction":{"id":5,"dry_run":1}}`)
	n, err = g.Verify(stranger, sign(stranger, testSecret))
	require.NoError(t, err)
	assert.Empty(t, n.Order)
}

func TestVerifyIgnoresOtherSignedNotices(t *testing.T) {
	raw := []byte(`{"notification_type":"user_search","settings":{"project_id":42}}`)

	n, err := testGateway(t, testConfig(), nil).Verify(raw, sign(raw, testSecret))

	require.NoError(t, err)
	assert.Equal(t, wallet.XsollaIgnored, n.Kind)
}

func TestTopUpResultReadsTheOrderSearch(t *testing.T) {
	paid := wallet.Result{State: wallet.Paid, Intent: "xs_test_payment_123", LiveMode: new(bool)}
	canceled := paid
	canceled.RefundedCents = 400
	for name, tc := range map[string]struct {
		pages []string
		want  wallet.Result
	}{
		"paid on the second page": {
			pages: []string{`{"orders":[{"order_id":5,"status":"paid"}],"has_more":true}`, order("paid")},
			want:  paid,
		},
		"done":     {pages: []string{order("done")}, want: paid},
		"canceled": {pages: []string{order("canceled")}, want: canceled},
		"expired":  {pages: []string{order("expired")}, want: wallet.Result{State: wallet.Expired}},
		"new":      {pages: []string{order("new")}, want: wallet.Result{State: wallet.Pending}},
		"missing":  {pages: []string{`{"orders":[],"has_more":false}`}, want: wallet.Result{State: wallet.Pending}},
	} {
		t.Run(name, func(t *testing.T) {
			server := searchServer(t, tc.pages)
			defer server.Close()
			got, err := testGateway(t, testConfig(), server).TopUpResult(t.Context(), searched())
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestTopUpResultRefusesAnOrderThatDoesNotMatch(t *testing.T) {
	for name, change := range map[string]func(o, item map[string]any){
		"other SKU":       func(_, item map[string]any) { item["sku"] = "cp_shekel_50" },
		"live order":      func(o, _ map[string]any) { o["mode"] = "default" },
		"two packs":       func(_, item map[string]any) { item["quantity"] = 2 },
		"no item":         func(o, _ map[string]any) { o["items"] = []any{} },
		"other status":    func(o, _ map[string]any) { o["status"] = "held" },
		"other buyer":     func(o, _ map[string]any) { o["user"] = map[string]any{"id": "6f1c2b9a-8e4d-4f30-92ab-45cd6f1c2b9a"} },
		"free order":      func(o, _ map[string]any) { o["is_free"] = true },
		"free item":       func(_, item map[string]any) { item["is_free"] = true },
		"bonus item":      func(_, item map[string]any) { item["is_bonus"] = true },
		"discounted item": func(_, item map[string]any) { item["price"] = map[string]any{"amount": "3.0000", "currency": "EUR"} },
		"discounted order": func(o, _ map[string]any) {
			o["price"] = map[string]any{"amount": "3.0000", "currency": "EUR"}
		},
		"other currency": func(_, item map[string]any) { item["price"] = map[string]any{"amount": "4.0000", "currency": "USD"} },
	} {
		t.Run(name, func(t *testing.T) {
			o, item := sandboxOrder(searched(), "paid")
			change(o, item)
			server := searchServer(t, []string{searchAnswer(t, o)})
			defer server.Close()
			_, err := testGateway(t, testConfig(), server).TopUpResult(t.Context(), searched())
			assert.Error(t, err)
		})
	}
	card := searched()
	card.Method = wallet.Card
	_, err := testGateway(t, testConfig(), nil).TopUpResult(t.Context(), card)
	assert.ErrorIs(t, err, wallet.ErrMismatch)
}

func TestTopUpResultIgnoresABonusItem(t *testing.T) {
	o, _ := sandboxOrder(searched(), "paid")
	o["items"] = append(o["items"].([]any), map[string]any{
		"sku": "cp_skin_gift", "quantity": 1, "is_free": false, "is_bonus": true,
		"price": map[string]any{"amount": "0.0000", "currency": "EUR"},
	})
	server := searchServer(t, []string{searchAnswer(t, o)})
	defer server.Close()

	got, err := testGateway(t, testConfig(), server).TopUpResult(t.Context(), searched())

	require.NoError(t, err)
	assert.Equal(t, wallet.Paid, got.State)
}

func TestTopUpResultGivesUpWhenXsollaIsSlow(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer server.Close()
	defer close(release)
	g := testGateway(t, testConfig(), server)
	g.budget = 50 * time.Millisecond
	start := time.Now()

	_, err := g.TopUpResult(t.Context(), searched())

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), 5*time.Second)
}

func TestASandboxGatewayRefusesALiveOrder(t *testing.T) {
	live := searched()
	live.Session = "xs_order_123"

	_, err := testGateway(t, testConfig(), nil).TopUpResult(t.Context(), live)

	assert.ErrorIs(t, err, wallet.ErrMismatch)
}

func searched() wallet.TopUp {
	order := topUp(wallet.Paysafecard, 125, "PL")
	order.Session = "xs_test_order_123"
	order.AgreedAt = time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)
	return order
}

// sandboxOrder is an order as Xsolla's search answered it in the sandbox, for the 125 pack.
func sandboxOrder(o wallet.TopUp, status string) (order, item map[string]any) {
	item = map[string]any{
		"sku": "cp_shekel_125", "quantity": 1, "is_free": false, "is_bonus": false,
		"price": map[string]any{"amount": "4.0000", "currency": "EUR"},
	}
	order = map[string]any{
		"order_id": 123, "status": status, "mode": "sandbox", "is_free": false,
		"user": map[string]any{"id": string(o.ID)}, "items": []any{item},
		"price": map[string]any{"amount": "4.0000", "currency": "EUR"}, "invoice_id": "1000000007",
	}
	return order, item
}

func searchAnswer(t *testing.T, order map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"orders": []any{order}, "has_more": false})
	require.NoError(t, err)
	return string(raw)
}

func order(status string) string {
	o, _ := sandboxOrder(searched(), status)
	raw, _ := json.Marshal(map[string]any{"orders": []any{o}, "has_more": false})
	return string(raw)
}

func searchServer(t *testing.T, pages []string) *httptest.Server {
	t.Helper()
	call := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v3/project/42/admin/order/search", r.URL.Path)
		var body map[string]any
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.InDelta(t, call*searchPage, body["offset"], 0)
		assert.Equal(t, "2026-12-14T06:50:00Z", body["created_date_from"])
		assert.Equal(t, "2026-12-14T09:10:00Z", body["created_date_until"])
		_, _ = io.WriteString(w, pages[call])
		call++
	}))
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", filepath.Base(name)))
	require.NoError(t, err)
	return raw
}

func decode(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var n map[string]any
	require.NoError(t, json.Unmarshal(raw, &n))
	return n
}

func encode(t *testing.T, n map[string]any) []byte {
	t.Helper()
	raw, err := json.Marshal(n)
	require.NoError(t, err)
	return raw
}

func at(n map[string]any, path ...string) map[string]any {
	for _, key := range path {
		n = n[key].(map[string]any)
	}
	return n
}

func item(n map[string]any) map[string]any { return n["items"].([]any)[0].(map[string]any) }

func sign(body []byte, secret string) string {
	//nolint:gosec // Test fixtures must reproduce Xsolla's documented SHA-1 signature.
	digest := sha1.Sum(append(append([]byte(nil), body...), secret...))
	return "Signature " + hex.EncodeToString(digest[:])
}
