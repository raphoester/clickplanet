// Package xsolla_gateway adapts Xsolla Pay Station, sold through the Catalog API, to the wallet.
package xsolla_gateway

import (
	"bytes"
	"context"
	//nolint:gosec // Xsolla signs notifications with SHA-1 over the body and the project secret.
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const (
	storeURL        = "https://store.xsolla.com/api"
	livePayURL      = "https://secure.xsolla.com/paystation4/?token="
	sandboxPayURL   = "https://sandbox-secure.xsolla.com/paystation4/?token="
	maxResponseBody = 1 << 20
	searchPage      = 100
	maxSearchPages  = 20
	searchBudget    = 20 * time.Second
)

var errNotice = fmt.Errorf("invalid Xsolla notice: %w", wallet.ErrInvalid)

type Config struct {
	ProjectID      int
	APIKey         string
	WebhookSecret  string
	LiveMode       bool
	ReturnURL      string
	SKUs           map[uint32]string
	PaymentMethods map[wallet.Method]int
}

type Gateway struct {
	config   Config
	client   *http.Client
	storeURL string
	budget   time.Duration
}

var _ wallet.XsollaGateway = (*Gateway)(nil)

func New(config Config) (*Gateway, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}
	return &Gateway{
		config: config, client: &http.Client{Timeout: 15 * time.Second}, storeURL: storeURL, budget: searchBudget,
	}, nil
}

func (c Config) validate() error {
	if c.ProjectID <= 0 || strings.TrimSpace(c.APIKey) == "" || strings.TrimSpace(c.WebhookSecret) == "" {
		return errors.New("xsolla needs a project id, an API key and a webhook secret")
	}
	if u, err := url.Parse(c.ReturnURL); err != nil || u.Host == "" || (u.Scheme != "https" && (c.LiveMode || u.Scheme != "http")) {
		return errors.New("xsolla needs an absolute return URL, HTTPS in live mode")
	}
	seen := cpcolls.NewSet[string]()
	for quantity, sku := range c.SKUs {
		if !validSKU(sku) || seen.Contains(sku) || !cardFree(quantity) {
			return fmt.Errorf("invalid Xsolla SKU for %d Shekels", quantity)
		}
		seen.Add(sku)
	}
	ids := cpcolls.NewSet[int]()
	for method, id := range c.PaymentMethods {
		if method.Provider() != wallet.Xsolla || id <= 0 || ids.Contains(id) {
			return fmt.Errorf("invalid Xsolla payment method %q", method)
		}
		ids.Add(id)
	}
	return nil
}

func cardFree(quantity uint32) bool {
	for _, pack := range wallet.CardFreePacks() {
		if pack.Quantity == quantity {
			return true
		}
	}
	return false
}

func validSKU(s string) bool {
	if s == "" || len(s) > 255 {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '.' && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// Sells reports whether the operator gave Xsolla a SKU for this pack and an id for this method.
func (g *Gateway) Sells(q wallet.Quote, method wallet.Method) bool {
	return g.config.SKUs[q.Quantity] != "" && g.config.PaymentMethods[method] > 0 &&
		slicesContains(wallet.CardFreePacks(), q)
}

func slicesContains(packs []wallet.Quote, q wallet.Quote) bool {
	for _, p := range packs {
		if p == q {
			return true
		}
	}
	return false
}

func (g *Gateway) quoteOf(sku string) (wallet.Quote, bool) {
	for quantity, known := range g.config.SKUs {
		if known == sku {
			for _, pack := range wallet.CardFreePacks() {
				if pack.Quantity == quantity {
					return pack, true
				}
			}
		}
	}
	return wallet.Quote{}, false
}

type tokenRequest struct {
	Sandbox bool `json:"sandbox"`
	User    struct {
		ID struct {
			Value string `json:"value"`
		} `json:"id"`
		Country struct {
			Value       string `json:"value"`
			AllowModify bool   `json:"allow_modify"`
		} `json:"country"`
	} `json:"user"`
	Purchase struct {
		Items []tokenItem `json:"items"`
	} `json:"purchase"`
	Settings struct {
		ReturnURL     string `json:"return_url"`
		Currency      string `json:"currency"`
		PaymentMethod int    `json:"payment_method"`
	} `json:"settings"`
}

type tokenItem struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

// OpenTopUp creates one Xsolla order for one fixed pack. The buyer's country is fixed, so is the method.
// The optional transaction external id is never sent: Xsolla refuses it (0401-2000) unless a project toggle is on.
func (g *Gateway) OpenTopUp(ctx context.Context, order wallet.TopUp) (checkouts.Page, error) {
	if order.LiveMode != g.config.LiveMode || order.SKU != "" || order.TaxCode != "" || !order.Country.Known() ||
		!g.Sells(order.Quote, order.Method) {
		return checkouts.Page{}, wallet.ErrUnavailable
	}
	returnURL, err := g.returnURL(order.ID)
	if err != nil {
		return checkouts.Page{}, err
	}
	var request tokenRequest
	request.Sandbox = !g.config.LiveMode
	request.User.ID.Value = string(order.ID)
	request.User.Country.Value = string(order.Country)
	request.Purchase.Items = []tokenItem{{SKU: g.config.SKUs[order.Quote.Quantity], Quantity: 1}}
	request.Settings.ReturnURL = returnURL
	request.Settings.Currency = "EUR"
	request.Settings.PaymentMethod = g.config.PaymentMethods[order.Method]
	body, err := json.Marshal(request)
	if err != nil {
		return checkouts.Page{}, fmt.Errorf("encode Xsolla token request: %w", err)
	}
	endpoint := fmt.Sprintf("%s/v3/project/%d/admin/payment/token", g.storeURL, g.config.ProjectID)
	data, status, err := g.do(ctx, endpoint, body)
	if err != nil {
		return checkouts.Page{}, fmt.Errorf("create Xsolla payment token: %w", err)
	}
	if status != http.StatusOK && status != http.StatusCreated {
		return checkouts.Page{}, fmt.Errorf("create Xsolla payment token: status %d", status)
	}
	var answer struct {
		Token   string `json:"token"`
		OrderID int64  `json:"order_id"`
	}
	if err := json.Unmarshal(data, &answer); err != nil || strings.TrimSpace(answer.Token) == "" || answer.OrderID <= 0 {
		return checkouts.Page{}, errors.New("invalid Xsolla payment token answer")
	}
	pay := sandboxPayURL
	if g.config.LiveMode {
		pay = livePayURL
	}
	return checkouts.Page{Session: wallet.XsollaSession(g.config.LiveMode, answer.OrderID), URL: pay + url.QueryEscape(answer.Token)}, nil
}

func (g *Gateway) returnURL(id wallet.ID) (string, error) {
	u, err := url.Parse(g.config.ReturnURL)
	if err != nil {
		return "", fmt.Errorf("parse Xsolla return URL: %w", err)
	}
	q := u.Query()
	q.Set("shekels", "paid")
	q.Set("order", string(id))
	u.RawQuery = q.Encode()
	return u.String(), nil
}

type searchedOrder struct {
	OrderID int64  `json:"order_id"`
	Status  string `json:"status"`
	Mode    string `json:"mode"`
	IsFree  bool   `json:"is_free"`
	User    struct {
		ID string `json:"id"`
	} `json:"user"`
	Items []struct {
		SKU      string      `json:"sku"`
		Quantity int         `json:"quantity"`
		IsFree   bool        `json:"is_free"`
		IsBonus  bool        `json:"is_bonus"`
		Price    searchPrice `json:"price"`
	} `json:"items"`
	Price searchPrice `json:"price"`
}

type line struct {
	SKU      string
	Quantity int
	Amount   json.Number
	Currency string
	Free     bool
}

func paidLine(lines []line) (line, bool) {
	var paid []line
	for _, l := range lines {
		if !l.Free && !euros(l.Amount, 0) {
			paid = append(paid, l)
		}
	}
	if len(paid) != 1 {
		return line{}, false
	}
	return paid[0], true
}

func (g *Gateway) sells(paid line, total json.Number, currency string) (wallet.Quote, bool) {
	quote, ok := g.quoteOf(paid.SKU)
	return quote, ok && paid.Quantity == 1 && paid.Currency == "EUR" && euros(paid.Amount, quote.Cents) &&
		currency == "EUR" && euros(total, quote.Cents)
}

type searchPrice struct {
	Amount   json.Number `json:"amount"`
	Currency string      `json:"currency"`
}

// matches holds the search's order to what a paid notice must show: our order, one paid item, the pack's euros.
func (g *Gateway) matches(found searchedOrder, order wallet.TopUp) bool {
	if found.Mode != g.mode() || found.IsFree || found.User.ID != string(order.ID) {
		return false
	}
	lines := make([]line, 0, len(found.Items))
	for _, item := range found.Items {
		lines = append(lines, line{
			SKU: item.SKU, Quantity: item.Quantity, Amount: item.Price.Amount, Currency: item.Price.Currency,
			Free: item.IsFree || item.IsBonus,
		})
	}
	paid, ok := paidLine(lines)
	if !ok {
		return false
	}
	quote, ok := g.sells(paid, found.Price.Amount, found.Price.Currency)
	return ok && quote == order.Quote
}

// TopUpResult reads the order from Xsolla's order search. Xsolla lists an order there once it is paid.
func (g *Gateway) TopUpResult(ctx context.Context, order wallet.TopUp) (wallet.Result, error) {
	number, ok := wallet.XsollaOrderNumber(order.Session, g.config.LiveMode)
	if order.Method.Provider() != wallet.Xsolla || !ok {
		return wallet.Result{}, wallet.ErrMismatch
	}
	ctx, cancel := context.WithTimeout(ctx, g.budget)
	defer cancel()
	found, err := g.search(ctx, order, number)
	if err != nil {
		return wallet.Result{}, err
	}
	if found.OrderID == 0 {
		return wallet.Result{State: wallet.Pending}, nil
	}
	if !g.matches(found, order) {
		return wallet.Result{}, wallet.ErrMismatch
	}
	live := g.config.LiveMode
	paid := wallet.Result{State: wallet.Paid, Intent: wallet.XsollaPayment(order.Session), LiveMode: &live}
	switch found.Status {
	case "paid", "done":
		return paid, nil
	case "canceled":
		paid.RefundedCents = order.Quote.Cents
		return paid, nil
	case "expired":
		return wallet.Result{State: wallet.Expired}, nil
	case "new":
		return wallet.Result{State: wallet.Pending}, nil
	default:
		return wallet.Result{}, fmt.Errorf("unknown Xsolla order status %q", found.Status)
	}
}

func (g *Gateway) search(ctx context.Context, order wallet.TopUp, want int64) (searchedOrder, error) {
	from := order.AgreedAt.Add(-10 * time.Minute).UTC().Format(time.RFC3339)
	until := order.ExpiresAt().Add(10 * time.Minute).UTC().Format(time.RFC3339)
	endpoint := fmt.Sprintf("%s/v3/project/%d/admin/order/search", g.storeURL, g.config.ProjectID)
	for page := range maxSearchPages {
		body, err := json.Marshal(map[string]any{
			"limit": searchPage, "offset": page * searchPage, "created_date_from": from, "created_date_until": until,
		})
		if err != nil {
			return searchedOrder{}, fmt.Errorf("encode Xsolla order search: %w", err)
		}
		data, status, err := g.do(ctx, endpoint, body)
		if err != nil {
			return searchedOrder{}, fmt.Errorf("search Xsolla orders: %w", err)
		}
		if status != http.StatusOK {
			return searchedOrder{}, fmt.Errorf("search Xsolla orders: status %d", status)
		}
		var answer struct {
			Orders  []searchedOrder `json:"orders"`
			HasMore bool            `json:"has_more"`
		}
		if err := json.Unmarshal(data, &answer); err != nil {
			return searchedOrder{}, fmt.Errorf("read Xsolla order search: %w", err)
		}
		for _, found := range answer.Orders {
			if found.OrderID == want {
				return found, nil
			}
		}
		if !answer.HasMore {
			return searchedOrder{}, nil
		}
	}
	return searchedOrder{}, errors.New("xsolla order search has too many pages")
}

func (g *Gateway) mode() string {
	if g.config.LiveMode {
		return "default"
	}
	return "sandbox"
}

func (g *Gateway) do(ctx context.Context, endpoint string, body []byte) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, 0, fmt.Errorf("make Xsolla request: %w", err)
	}
	req.SetBasicAuth(strconv.Itoa(g.config.ProjectID), g.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("send Xsolla request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody+1))
	if err != nil {
		return nil, 0, fmt.Errorf("read Xsolla answer: %w", err)
	}
	if len(data) > maxResponseBody {
		return nil, 0, errors.New("xsolla answer too large")
	}
	return data, resp.StatusCode, nil
}

type money struct {
	Amount   json.Number `json:"amount"`
	Currency string      `json:"currency"`
}

func (m money) value() (wallet.Money, bool) {
	amount := m.Amount.String()
	if _, err := strconv.ParseFloat(amount, 64); err != nil || strings.ContainsAny(amount, "eE+") || len(m.Currency) != 3 {
		return wallet.Money{}, false
	}
	return wallet.Money{Amount: amount, Currency: strings.ToUpper(m.Currency)}, true
}

type transaction struct {
	ID                int64  `json:"id"`
	PaymentDate       string `json:"payment_date"`
	Date              string `json:"date"`
	PaymentMethod     int    `json:"payment_method"`
	PaymentMethodName string `json:"payment_method_name"`
	DryRun            int    `json:"dry_run"`
}

type notice struct {
	Type     string `json:"notification_type"`
	Settings struct {
		ProjectID int `json:"project_id"`
	} `json:"settings"`
	User struct {
		ID         string `json:"id"`
		ExternalID string `json:"external_id"`
	} `json:"user"`
	Items []struct {
		SKU      string      `json:"sku"`
		Quantity int         `json:"quantity"`
		Amount   json.Number `json:"amount"`
		IsFree   bool        `json:"is_free"`
		IsBonus  bool        `json:"is_bonus"`
	} `json:"items"`
	Order struct {
		ID           int64       `json:"id"`
		Mode         string      `json:"mode"`
		CurrencyType string      `json:"currency_type"`
		Currency     string      `json:"currency"`
		Amount       json.Number `json:"amount"`
	} `json:"order"`
	Billing struct {
		Settings struct {
			ProjectID int `json:"project_id"`
		} `json:"settings"`
		Transaction    transaction `json:"transaction"`
		PaymentDetails struct {
			Payment          money `json:"payment"`
			Payout           money `json:"payout"`
			XsollaFee        money `json:"xsolla_fee"`
			PaymentMethodFee money `json:"payment_method_fee"`
		} `json:"payment_details"`
	} `json:"billing"`
	Transaction transaction `json:"transaction"`
	Purchase    struct {
		Total money `json:"total"`
	} `json:"purchase"`
	PaymentDetails struct {
		Payment money `json:"payment"`
	} `json:"payment_details"`
	RefundDetails struct {
		Code   int    `json:"code"`
		Author string `json:"author"`
		Date   string `json:"date"`
	} `json:"refund_details"`
}

// Verify checks the signature over the exact bytes first, then the project, the mode and the item.
// It names the orders; the wallet compares them with what it sold.
func (g *Gateway) Verify(raw []byte, authorization string) (wallet.XsollaNotice, error) {
	if !g.signed(raw, authorization) {
		return wallet.XsollaNotice{}, wallet.ErrSignature
	}
	var n notice
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&n); err != nil {
		return wallet.XsollaNotice{}, fmt.Errorf("%w: body", errNotice)
	}
	if project := max(n.Settings.ProjectID, n.Billing.Settings.ProjectID); project != g.config.ProjectID {
		return wallet.XsollaNotice{}, fmt.Errorf("%w: project", errNotice)
	}
	switch kind := wallet.XsollaKind(n.Type); kind {
	case wallet.XsollaUser:
		if !validUUID(n.User.ID) {
			return wallet.XsollaNotice{}, fmt.Errorf("%w: user", errNotice)
		}
		return wallet.XsollaNotice{Kind: kind, LiveMode: g.config.LiveMode, Order: wallet.ID(n.User.ID)}, nil
	case wallet.XsollaPaid, wallet.XsollaCanceled:
		return g.orderNotice(kind, n)
	case wallet.XsollaRefunded, wallet.XsollaPartialRefund:
		return g.refundNotice(kind, n)
	default:
		return wallet.XsollaNotice{Kind: wallet.XsollaIgnored}, nil
	}
}

func (g *Gateway) orderNotice(kind wallet.XsollaKind, n notice) (wallet.XsollaNotice, error) {
	out := wallet.XsollaNotice{Kind: kind, LiveMode: n.Order.Mode == "default", Transaction: n.Billing.Transaction.ID}
	if order := n.orderID(); validUUID(order) {
		out.Order = wallet.ID(order)
	}
	if n.Order.ID > 0 {
		out.Session = wallet.XsollaSession(out.LiveMode, n.Order.ID)
	}
	lines := make([]line, 0, len(n.Items))
	for _, item := range n.Items {
		lines = append(lines, line{
			SKU: item.SKU, Quantity: item.Quantity, Amount: item.Amount, Currency: n.Order.Currency,
			Free: item.IsFree || item.IsBonus,
		})
	}
	paid, ok := paidLine(lines)
	if n.Order.ID <= 0 || n.Order.Mode != g.mode() || n.Order.CurrencyType != "real" || !ok {
		return out, fmt.Errorf("%w: order", errNotice)
	}
	quote, ok := g.sells(paid, n.Order.Amount, n.Order.Currency)
	if out.Order == "" || !ok {
		return out, fmt.Errorf("%w: item", errNotice)
	}
	out.Quote = quote
	if kind == wallet.XsollaCanceled {
		return out, nil
	}
	t := n.Billing.Transaction
	paidAt, err := time.Parse(time.RFC3339, t.PaymentDate)
	if err != nil || t.ID <= 0 || (t.DryRun == 1) == g.config.LiveMode {
		return out, fmt.Errorf("%w: transaction", errNotice)
	}
	d := n.Billing.PaymentDetails
	payment, okPayment := d.Payment.value()
	payout, okPayout := d.Payout.value()
	fee, okFee := d.XsollaFee.value()
	methodFee, okMethodFee := d.PaymentMethodFee.value()
	if !okPayment || !okPayout || !okFee || !okMethodFee || t.PaymentMethod <= 0 {
		return out, fmt.Errorf("%w: payment details", errNotice)
	}
	out.PaidAt = paidAt.UTC()
	out.Settlement = wallet.Settlement{
		Transaction: t.ID, PaymentMethod: t.PaymentMethod, PaymentMethodName: strings.TrimSpace(t.PaymentMethodName),
		Payment: payment, Payout: payout, XsollaFee: fee, MethodFee: methodFee,
	}
	return out, nil
}

func (g *Gateway) refundNotice(kind wallet.XsollaKind, n notice) (wallet.XsollaNotice, error) {
	t := n.Transaction
	out := wallet.XsollaNotice{Kind: kind, LiveMode: g.config.LiveMode, Transaction: t.ID}
	if order := n.orderID(); validUUID(order) {
		out.Order = wallet.ID(order)
	}
	if t.ID <= 0 || (t.DryRun == 1) == g.config.LiveMode {
		return out, fmt.Errorf("%w: transaction", errNotice)
	}
	if kind == wallet.XsollaRefunded {
		return out, nil
	}
	refunded, ok := n.Purchase.Total.value()
	if !ok {
		return out, fmt.Errorf("%w: refund amount", errNotice)
	}
	if strings.TrimSpace(n.RefundDetails.Date) == "" {
		return out, fmt.Errorf("%w: refund date", errNotice)
	}
	digest := sha256.Sum256([]byte(strings.Join([]string{
		n.RefundDetails.Date, t.Date, strconv.Itoa(n.RefundDetails.Code), n.RefundDetails.Author,
		refunded.Amount, refunded.Currency,
	}, "|")))
	out.Refunded = refunded
	out.RefundID = fmt.Sprintf("xs_partial_%d_%s", t.ID, hex.EncodeToString(digest[:8]))
	if paid, ok := n.PaymentDetails.Payment.value(); ok {
		out.Paid = paid
	}
	return out, nil
}

// Shop's order is the Xsolla user: Pay Station names it as the user's external id, the older notices as its id.
func (n notice) orderID() string {
	if n.User.ExternalID != "" {
		return n.User.ExternalID
	}
	return n.User.ID
}

func (g *Gateway) signed(raw []byte, authorization string) bool {
	provided, err := hex.DecodeString(strings.TrimSpace(strings.TrimPrefix(authorization, "Signature ")))
	if err != nil || len(provided) != sha1.Size || !strings.HasPrefix(authorization, "Signature ") {
		return false
	}
	//nolint:gosec // Xsolla's documented webhook signature.
	sum := sha1.Sum(append(bytes.Clone(raw), g.config.WebhookSecret...))
	return subtle.ConstantTimeCompare(provided, sum[:]) == 1
}

func euros(amount json.Number, cents uint32) bool {
	whole, fraction, _ := strings.Cut(amount.String(), ".")
	fraction = strings.TrimRight(fraction, "0")
	if len(fraction) > 2 {
		return false
	}
	fraction += strings.Repeat("0", 2-len(fraction))
	w, errWhole := strconv.ParseUint(whole, 10, 32)
	f, errFraction := strconv.ParseUint(fraction, 10, 32)
	return errWhole == nil && errFraction == nil && w*100+f == uint64(cents)
}

func validUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed != uuid.Nil && parsed.String() == value
}
