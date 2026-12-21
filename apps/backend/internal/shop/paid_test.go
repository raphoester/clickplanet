package shop_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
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
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/grant_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/pay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_refused_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/refund_rejected_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/postgres_renewal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/usecases/hear_renewal_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_paid_time"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripecontroller/receive_notice_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/refused_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/rejected_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/taken_back_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/taken_subscriber"
)

const (
	founder      = "00000000-0000-0000-0000-00000000000a"
	submission   = "00000000-0000-0000-0000-000000000001"
	refusedGrant = "stripe:cs_refused"
)

// One postgres for the package's tests, a database each.
var server cppgtest.Server

func TestMain(m *testing.M) { server.Run(m) }

type asked struct {
	mu    sync.Mutex
	calls []string
}

func (a *asked) GrantTime(
	_ context.Context, req *connect.Request[flagsv1.GrantTimeRequest],
) (*connect.Response[flagsv1.GrantTimeResponse], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls = append(a.calls, "grant "+req.Msg.GetGrantId()+" "+req.Msg.GetPeriod().String()+" "+
		req.Msg.GetTarget().GetSubmissionId())
	if req.Msg.GetGrantId() == refusedGrant {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the flag was removed"))
	}
	return connect.NewResponse(&flagsv1.GrantTimeResponse{}), nil
}

func (a *asked) TakeBackTime(
	_ context.Context, req *connect.Request[flagsv1.TakeBackTimeRequest],
) (*connect.Response[flagsv1.TakeBackTimeResponse], error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls = append(a.calls, "take back "+req.Msg.GetGrantId())
	return connect.NewResponse(&flagsv1.TakeBackTimeResponse{}), nil
}

func (a *asked) all() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.calls)
}

// An invoice's intent, as Stripe's invoice payments would answer it.
type intents struct{}

func (intents) IntentOf(context.Context, payments.PaymentID) (payments.IntentID, error) {
	return "pi_renewal", nil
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

func TestStripesEventsReachTheFlagsModuleAsCallsOnceAndARefusalIsRefunded(t *testing.T) {
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	redis := cpredistest.StartServer(t).Config()
	logger := slog.New(slog.DiscardHandler)
	streams := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, streams.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = streams.Close() })

	paid, renewed, inbox := postgres_payment_store.New(db), postgres_renewal_store.New(db), postgres_inbox.New(db)
	flags, stripeAPI := &asked{}, &refunds{}
	paidTime := rpc_paid_time.New(flags)
	granted, err := cpredis.Subscribe(t.Context(), streams, "shop-grant-time", taken_subscriber.New(
		grant_time_usecase.New(db, paidTime, paid, cpoutbox.New(db), cptime.SystemClock{})))
	require.NoError(t, err)
	takenBack, err := cpredis.Subscribe(t.Context(), streams, "shop-take-back-time",
		taken_back_subscriber.New(take_back_time_usecase.New(paidTime)))
	require.NoError(t, err)
	refused, err := cpredis.Subscribe(t.Context(), streams, "shop-refund-refused",
		refused_subscriber.New(refund_refused_usecase.New(paid, renewed, stripeAPI)))
	require.NoError(t, err)
	running(t, granted, takenBack, refused, cpoutbox.NewRelay("shop-outbox", db, streams, logger))

	endpoint := receive_notice_handler.New(stripe_gateway.NewReader(stripe_gateway.TestSecret),
		receive_notice_usecase.New(
			pay_usecase.New(db, inbox, paid, intents{}, cpoutbox.New(db)),
			take_back_usecase.New(db, inbox, paid, cpoutbox.New(db)),
			hear_renewal_usecase.New(db, inbox, renewed, postgres_checkout_store.New(db), stripeAPI),
			inbox,
		), 1<<20)

	now := time.Now()
	week, signature := stripe_gateway.Signed("evt_week", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_week", "pi_week", stripe_gateway.Metadata(founder, submission, "week")), now)
	assert.Equal(t, http.StatusOK, post(t, endpoint, week, signature))

	renewal, signature := stripe_gateway.Signed("evt_renewal", stripe.EventTypeInvoicePaid,
		stripe_gateway.Invoice("in_renewal", "sub_1", stripe_gateway.Metadata(founder, submission, "month")), now)
	assert.Equal(t, http.StatusOK, post(t, endpoint, renewal, signature))
	assert.Equal(t, http.StatusOK, post(t, endpoint, renewal, signature), "Stripe sends an event again")

	refund, signature := stripe_gateway.Signed("evt_refund", stripe.EventTypeChargeRefunded,
		stripe_gateway.Charge("pi_renewal", true), now)
	assert.Equal(t, http.StatusOK, post(t, endpoint, refund, signature))

	forged, _ := stripe_gateway.Signed("evt_forged", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_forged", "pi_forged", stripe_gateway.Metadata(founder, submission, "year")), now)
	assert.Equal(t, http.StatusBadRequest, post(t, endpoint, forged, "t=1,v1=forged"))

	refusedWeek, signature := stripe_gateway.Signed("evt_refused", stripe.EventTypeCheckoutSessionCompleted,
		stripe_gateway.Session("cs_refused", "pi_refused", stripe_gateway.Metadata(founder, submission, "week")), now)
	assert.Equal(t, http.StatusOK, post(t, endpoint, refusedWeek, signature))

	require.Eventually(t, func() bool {
		refunded, _ := stripeAPI.all()
		return len(flags.all()) == 4 && len(refunded) == 1
	}, 10*time.Second, 20*time.Millisecond)
	assert.ElementsMatch(t, []string{
		"grant stripe:cs_week TIME_PERIOD_WEEK " + submission,
		"grant stripe:in_renewal TIME_PERIOD_MONTH " + submission,
		"take back stripe:in_renewal",
		"grant " + refusedGrant + " TIME_PERIOD_WEEK " + submission,
	}, flags.all())
	refunded, _ := stripeAPI.all()
	assert.Equal(t, []payments.IntentID{"pi_refused"}, refunded, "the payment the flags module refused")
	kept, err := paid.Payment(t.Context(), "cs_refused")
	require.NoError(t, err)
	assert.Equal(t, payments.Refused, kept.TakeSnapshot().State)
}

// refunds keeps what the shop asks Stripe for a rejected flag: never the real Stripe.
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

func TestAFlagRejectedAfterItsPaymentIsRefundedAndItsRenewalCancelled(t *testing.T) {
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	redis := cpredistest.StartServer(t).Config()
	streams := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, streams.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = streams.Close() })
	flags := cpredis.New(redis, prometheus.NewRegistry())
	require.NoError(t, flags.ConnectCtx(t.Context()))
	t.Cleanup(func() { _ = flags.Close() })

	paid, renewed, inbox := postgres_payment_store.New(db), postgres_renewal_store.New(db), postgres_inbox.New(db)
	stripeAPI := &refunds{}
	rejected, err := cpredis.Subscribe(t.Context(), streams, "shop-refund-rejected", rejected_subscriber.Subscriber{
		Refund: refund_rejected_usecase.New(cptime.SystemClock{}, postgres_checkout_store.New(db), paid, renewed, stripeAPI),
	})
	require.NoError(t, err)
	running(t, rejected)
	endpoint := receive_notice_handler.New(stripe_gateway.NewReader(stripe_gateway.TestSecret),
		receive_notice_usecase.New(
			pay_usecase.New(db, inbox, paid, intents{}, cpoutbox.New(db)),
			take_back_usecase.New(db, inbox, paid, cpoutbox.New(db)),
			hear_renewal_usecase.New(db, inbox, renewed, postgres_checkout_store.New(db), stripeAPI),
			inbox,
		), 1<<20)

	now := time.Now()
	month, signature := stripe_gateway.Signed("evt_month", stripe.EventTypeInvoicePaid,
		stripe_gateway.Invoice("in_month", "sub_1", stripe_gateway.Metadata(founder, submission, "month")), now)
	assert.Equal(t, http.StatusOK, post(t, endpoint, month, signature))
	subscription, signature := stripe_gateway.Signed("evt_subscription", stripe.EventTypeCustomerSubscriptionCreated,
		stripe_gateway.Subscription("sub_1", "active", false, now.AddDate(0, 1, 0),
			stripe_gateway.Metadata(founder, submission, "month")), now)
	assert.Equal(t, http.StatusOK, post(t, endpoint, subscription, signature))

	require.NoError(t, flags.Send(t.Context(), &flagsv1.SubmissionRejected{
		SubmissionId: submission, RejectedAt: timestamppb.New(now),
	}))

	require.Eventually(t, func() bool {
		refunded, cancelled := stripeAPI.all()
		return slices.Equal(refunded, []payments.IntentID{"pi_renewal"}) &&
			slices.Equal(cancelled, []renewals.SubscriptionID{"sub_1"})
	}, 10*time.Second, 20*time.Millisecond, "the month refunded, its renewal cancelled")
}
