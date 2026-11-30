package shop_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1/flagsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis/cpredistest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/postgres_checkout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/postgres_inbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/usecases/receive_notice_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/redis_outbox_sender"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/deliver_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/pay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/recall_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_refused_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_rejected_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refuse_payment_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/postgres_renewal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/usecases/hear_renewal_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripecontroller/receive_notice_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/payment_refused_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/received_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/rejected_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/taken_back_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/time_refused_subscriber"
)

const (
	founder    = "00000000-0000-0000-0000-00000000000a"
	submission = "00000000-0000-0000-0000-000000000001"
)

// flagsModule answers the shop's calls as the flags module would, the same each time a payment is asked: a grant id it
// refuses is FailedPrecondition, with why.
type flagsModule struct {
	flagsv1connect.UnimplementedInternalServiceHandler

	refuses map[string]string
	mu      sync.Mutex
	heard   []string
}

func (f *flagsModule) GrantTime(
	_ context.Context, req *connect.Request[flagsv1.GrantTimeRequest],
) (*connect.Response[flagsv1.GrantTimeResponse], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	heard := "grant " + req.Msg.GetGrantId() + " " + req.Msg.GetPeriod().String()
	if until := req.Msg.GetOpenAtLeastUntil(); until != nil {
		heard += " until " + until.AsTime().Format(time.RFC3339)
	}
	f.heard = append(f.heard, heard)
	if why, ok := f.refuses[req.Msg.GetGrantId()]; ok {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New(why))
	}
	return connect.NewResponse(&flagsv1.GrantTimeResponse{}), nil
}

func (f *flagsModule) TakeBackTime(
	_ context.Context, req *connect.Request[flagsv1.TakeBackTimeRequest],
) (*connect.Response[flagsv1.TakeBackTimeResponse], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.heard = append(f.heard, "take back "+req.Msg.GetGrantId())
	return connect.NewResponse(&flagsv1.TakeBackTimeResponse{}), nil
}

func (f *flagsModule) all() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.heard)
}

// serve is the flags module's InternalService, on a listener of its own, as the shop dials it.
func serve(t *testing.T, flags *flagsModule) flagsv1connect.InternalServiceClient {
	t.Helper()
	path, handler := flagsv1connect.NewInternalServiceHandler(flags)
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return flagsv1connect.NewInternalServiceClient(server.Client(), server.URL)
}

// An invoice's intent, as Stripe's invoice payments would answer it: in_x is paid by pi_x.
type intents struct{}

func (intents) IntentOf(_ context.Context, invoice payments.PaymentID) (payments.IntentID, error) {
	return payments.IntentID("pi_" + strings.TrimPrefix(invoice.String(), "in_")), nil
}

func running(t *testing.T, runners ...cpbootstrap.Runner) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for _, runner := range runners {
		wg.Go(func() { runner.Run(ctx) })
	}
	t.Cleanup(func() {
		cancel()
		wg.Wait()
	})
}

func post(t *testing.T, endpoint http.Handler, payload []byte, signature string) int {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, receive_notice_handler.Path,
		bytes.NewReader(payload))
	request.Header.Set(receive_notice_handler.SignatureHeader, signature)
	recorder := httptest.NewRecorder()
	endpoint.ServeHTTP(recorder, request)
	return recorder.Code
}

// refunds keeps what the shop asks Stripe: never the real Stripe.
type refunds struct {
	mu        sync.Mutex
	expired   []checkouts.SessionID
	refunded  []payments.IntentID
	cancelled []renewals.SubscriptionID
}

func (r *refunds) Expire(_ context.Context, id checkouts.SessionID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.expired = append(r.expired, id)
	return nil
}

func (r *refunds) Refund(_ context.Context, intent payments.IntentID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refunded = append(r.refunded, intent)
	return nil
}

func (r *refunds) Cancel(_ context.Context, id renewals.SubscriptionID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cancelled = append(r.cancelled, id)
	return nil
}

func (r *refunds) all() ([]payments.IntentID, []renewals.SubscriptionID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.refunded), slices.Clone(r.cancelled)
}

// shop is the shop's payments, as module.go wires them: Stripe's endpoint, the outbox and its relay, and the shop's
// own subscribers, which call the flags module and refund what it refused.
type shop struct {
	db       *cppg.Postgres
	streams  *cpredis.Streams
	endpoint http.Handler
	paid     *postgres_payment_store.Store
}

func newShop(t *testing.T, flags *flagsModule, stripeAPI *refunds) shop {
	t.Helper()
	db := cppgtest.StartServer(t).OpenSchema(t, "shop", migrations.FS)
	redis := cpredistest.StartServer(t).Config()
	logger := slog.New(slog.DiscardHandler)
	streams := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, streams.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = streams.Close() })

	clock := cptime.SystemClock{}
	paid, renewed, inbox := postgres_payment_store.New(db), postgres_renewal_store.New(db), postgres_inbox.New(db)
	grants := rpc_grants.New(serve(t, flags))
	refuse := refuse_payment_usecase.New(db, paid, cpoutbox.New(db))
	delivered, err := cpredis.Subscribe(t.Context(), streams, "shop-grants",
		received_subscriber.New(deliver_time_usecase.New(clock, grants, refuse)))
	require.NoError(t, err)
	recalled, err := cpredis.Subscribe(t.Context(), streams, "shop-take-backs",
		taken_back_subscriber.New(recall_time_usecase.New(grants)))
	require.NoError(t, err)
	refused, err := cpredis.Subscribe(t.Context(), streams, "shop-refund-refused", time_refused_subscriber.New(refuse))
	require.NoError(t, err)
	refunded, err := cpredis.Subscribe(t.Context(), streams, "shop-refunds",
		payment_refused_subscriber.New(refund_refused_usecase.New(paid, renewed, stripeAPI)))
	require.NoError(t, err)
	rejected, err := cpredis.Subscribe(t.Context(), streams, "shop-refund-rejected", rejected_subscriber.New(
		refund_rejected_usecase.New(clock, postgres_checkout_store.New(db), paid, renewed, stripeAPI)))
	require.NoError(t, err)
	running(t, delivered, recalled, refused, refunded, rejected,
		cpoutbox.NewRelay("shop-outbox", db, redis_outbox_sender.New(streams, streams.Commands()), logger))

	endpoint := receive_notice_handler.New(stripe_gateway.NewReader(stripe_gateway.TestSecret),
		receive_notice_usecase.New(
			pay_usecase.New(db, inbox, paid, intents{}, cpoutbox.New(db)),
			take_back_usecase.New(db, inbox, paid, cpoutbox.New(db)),
			hear_renewal_usecase.New(db, inbox, renewed),
		), 1<<20)
	return shop{db: db, streams: streams, endpoint: endpoint, paid: paid}
}

func (s shop) tell(t *testing.T, event string, kind stripe.EventType, object map[string]any, at time.Time) {
	t.Helper()
	payload, signature := stripe_gateway.Signed(event, kind, object, at)
	assert.Equal(t, http.StatusOK, post(t, s.endpoint, payload, signature), event)
}

func (s shop) state(t *testing.T, id payments.PaymentID) payments.State {
	t.Helper()
	payment, err := s.paid.Payment(t.Context(), id)
	require.NoError(t, err)
	return payment.TakeSnapshot().State
}

// Stripe's signed events reach the flags module as calls, from the shop's own subscribers to its own facts: a week
// paid; a renewal told twice, called once, with the end of the period it paid for and its grace; its refund; a forged
// event refused; a refund told before its payment, which then buys nothing; and a payment the flags module refuses,
// kept refused, refunded, and its subscription cancelled though the shop never heard it.
func TestStripesEventsReachTheFlagsModuleAsCallsOnce(t *testing.T) {
	flags := &flagsModule{refuses: map[string]string{"stripe:in_refused": "r-0000000001: held by another account"}}
	stripeAPI := &refunds{}
	shop := newShop(t, flags, stripeAPI)
	now := time.Now().UTC().Truncate(time.Second)
	periodEnd := now.AddDate(0, 1, 0)
	month := stripe_gateway.Metadata(founder, submission, "month")

	shop.tell(t, "evt_week", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_week", "pi_week", stripe_gateway.Metadata(founder, submission, "week")), now)
	shop.tell(t, "evt_renewal", stripe.EventTypeInvoicePaid,
		stripe_gateway.Invoice("in_renewal", "sub_1", periodEnd, month), now)
	shop.tell(t, "evt_renewal", stripe.EventTypeInvoicePaid,
		stripe_gateway.Invoice("in_renewal", "sub_1", periodEnd, month), now)
	shop.tell(t, "evt_refund", stripe.EventTypeChargeRefunded, stripe_gateway.Charge("pi_renewal", true), now)
	forged, _ := stripe_gateway.Signed("evt_forged", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_forged", "pi_forged", stripe_gateway.Metadata(founder, submission, "year")), now)
	assert.Equal(t, http.StatusBadRequest, post(t, shop.endpoint, forged, "t=1,v1=forged"))

	shop.tell(t, "evt_early_refund", stripe.EventTypeChargeRefunded, stripe_gateway.Charge("pi_early", true), now)
	shop.tell(t, "evt_early", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_early", "pi_early", stripe_gateway.Metadata(founder, submission, "week")), now)

	shop.tell(t, "evt_refused", stripe.EventTypeInvoicePaid,
		stripe_gateway.Invoice("in_refused", "sub_refused", periodEnd, month), now)

	grace := periodEnd.Add(payments.RenewalGrace).Format(time.RFC3339)
	require.Eventually(t, func() bool { return len(flags.all()) == 4 }, 10*time.Second, 20*time.Millisecond)
	assert.ElementsMatch(t, []string{
		"grant stripe:cs_week TIME_PERIOD_WEEK",
		"grant stripe:in_renewal TIME_PERIOD_MONTH until " + grace,
		"take back stripe:in_renewal",
		"grant stripe:in_refused TIME_PERIOD_MONTH until " + grace,
	}, flags.all(), "the refund told before its payment asks nothing, and its payment neither")
	assert.Equal(t, payments.TakenBack, shop.state(t, "cs_early"))

	require.Eventually(t, func() bool {
		refunded, cancelled := stripeAPI.all()
		return slices.Equal(refunded, []payments.IntentID{"pi_refused"}) &&
			slices.Equal(cancelled, []renewals.SubscriptionID{"sub_refused"})
	}, 10*time.Second, 20*time.Millisecond, "refunded, and its subscription cancelled with no renewal kept")
	assert.Equal(t, payments.Refused, shop.state(t, "in_refused"))

	// The flags module tells the refusal too, as its own fact: the payment is refused already, and nothing more is done.
	require.NoError(t, shop.streams.Send(t.Context(), &flagsv1.TimeRefused{
		GrantId: "stripe:in_refused", RefusedAt: timestamppb.New(now), Why: "r-0000000001: held by another account",
	}))
	time.Sleep(time.Second)
	refunded, _ := stripeAPI.all()
	assert.Equal(t, []payments.IntentID{"pi_refused"}, refunded, "refunded once")
}

// Time held for a review, then refused at the approval, is told by the flags module's own TimeRefused: the shop keeps
// the payment refused, refunds it and cancels its subscription, as for a call refused.
func TestAPaymentTheFlagsTellRefusedAtTheApprovalIsRefunded(t *testing.T) {
	flags := &flagsModule{}
	stripeAPI := &refunds{}
	shop := newShop(t, flags, stripeAPI)
	now := time.Now().UTC().Truncate(time.Second)

	shop.tell(t, "evt_held", stripe.EventTypeInvoicePaid, stripe_gateway.Invoice("in_held", "sub_held",
		now.AddDate(0, 1, 0), stripe_gateway.Metadata(founder, submission, "month")), now)
	require.Eventually(t, func() bool { return len(flags.all()) == 1 }, 10*time.Second, 20*time.Millisecond,
		"held: the flags module answered OK")

	for range 2 {
		require.NoError(t, shop.streams.Send(t.Context(), &flagsv1.TimeRefused{
			GrantId: "stripe:in_held", RefusedAt: timestamppb.New(now.Add(time.Hour)), Why: "the name is taken",
		}))
	}

	require.Eventually(t, func() bool {
		refunded, cancelled := stripeAPI.all()
		return slices.Equal(refunded, []payments.IntentID{"pi_held"}) &&
			slices.Equal(cancelled, []renewals.SubscriptionID{"sub_held"})
	}, 10*time.Second, 20*time.Millisecond, "told twice, refunded once")
	assert.Equal(t, payments.Refused, shop.state(t, "in_held"))
}

// The flags' commands the shop kept before it called the flags module, left in its outbox at the deploy, are still sent
// to the flags' command streams by the one relay, which sends each row by its type.
func TestTheFlagsCommandsLeftInTheOutboxAtTheDeployAreStillSent(t *testing.T) {
	shop := newShop(t, &flagsModule{}, &refunds{})
	handled := make(chan string, 2)
	granted, err := cpredis.Handle[*flagsv1.GrantTime](t.Context(), shop.streams,
		commandHandler[*flagsv1.GrantTime](func(c *flagsv1.GrantTime) { handled <- "grant " + c.GetGrantId() }))
	require.NoError(t, err)
	takenBack, err := cpredis.Handle[*flagsv1.TakeBackTime](t.Context(), shop.streams,
		commandHandler[*flagsv1.TakeBackTime](func(c *flagsv1.TakeBackTime) { handled <- "take back " + c.GetGrantId() }))
	require.NoError(t, err)
	running(t, granted, takenBack)

	require.NoError(t, shop.db.InTx(t.Context(), func(ctx context.Context) error {
		return cpoutbox.New(shop.db).Record(ctx, &flagsv1.GrantTime{GrantId: "stripe:in_old"},
			&flagsv1.TakeBackTime{GrantId: "stripe:cs_old"})
	}))

	got := []string{<-handled, <-handled}
	assert.ElementsMatch(t, []string{"grant stripe:in_old", "take back stripe:cs_old"}, got)
}

// commandHandler is the flags' old command handler, as far as the shop's relay can tell.
type commandHandler[T proto.Message] func(T)

func (h commandHandler[T]) Handle(_ context.Context, command T) error {
	h(command)
	return nil
}

func TestAFlagRejectedAfterItsPaymentIsRefundedAndItsRenewalCancelled(t *testing.T) {
	stripeAPI := &refunds{}
	shop := newShop(t, &flagsModule{}, stripeAPI)
	now := time.Now().UTC().Truncate(time.Second)
	month := stripe_gateway.Metadata(founder, submission, "month")

	shop.tell(t, "evt_month", stripe.EventTypeInvoicePaid,
		stripe_gateway.Invoice("in_month", "sub_1", now.AddDate(0, 1, 0), month), now)
	shop.tell(t, "evt_subscription", stripe.EventTypeCustomerSubscriptionCreated,
		stripe_gateway.Subscription("sub_1", "active", false, now.AddDate(0, 1, 0), month), now)

	require.NoError(t, shop.streams.Send(t.Context(), &flagsv1.SubmissionRejected{
		SubmissionId: submission, RejectedAt: timestamppb.New(now),
	}))

	require.Eventually(t, func() bool {
		refunded, cancelled := stripeAPI.all()
		return slices.Equal(refunded, []payments.IntentID{"pi_month"}) &&
			slices.Equal(cancelled, []renewals.SubscriptionID{"sub_1"})
	}, 10*time.Second, 20*time.Millisecond, "the month refunded, its renewal cancelled")
}
