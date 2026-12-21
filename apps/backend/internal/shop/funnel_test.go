package shop_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/postgres_checkout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/postgres_inbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices/usecases/receive_notice_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/pay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/usecases/take_back_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/postgres_renewal_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals/usecases/hear_renewal_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_source_funnel_handler/funnel_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripecontroller/receive_notice_handler"
)

// Each invoice's own intent, as Stripe's invoice payments would answer it: in_x is paid by pi_x.
type invoiceIntents struct{}

func (invoiceIntents) IntentOf(_ context.Context, invoice payments.PaymentID) (payments.IntentID, error) {
	return payments.IntentID("pi_" + strings.TrimPrefix(invoice.String(), "in_")), nil
}

type event struct {
	id     string
	kind   stripe.EventType
	object map[string]any
}

func funnelEndpoint(db *cppg.Postgres) http.Handler {
	paid, inbox := postgres_payment_store.New(db), postgres_inbox.New(db)
	return receive_notice_handler.New(stripe_gateway.NewReader(stripe_gateway.TestSecret),
		receive_notice_usecase.New(
			pay_usecase.New(db, inbox, paid, invoiceIntents{}, cpoutbox.New(db)),
			take_back_usecase.New(db, inbox, paid, cpoutbox.New(db)),
			hear_renewal_usecase.New(db, inbox, postgres_renewal_store.New(db), postgres_checkout_store.New(db), stripe_gateway.Off{}),
			inbox,
		), 1<<20)
}

// A page opened from a mail is counted paid once, whatever Stripe tells, twice and in whatever order: a week's
// completion and its bank debit's success, each sent again; a month's first invoice before its subscription and its
// session, sent again, then a renewal that pays for no page.
func TestAPagePaidCountsOnceWhateverOrderStripesEventsComeIn(t *testing.T) {
	const week, month = "mail:e1856fcf-a624-4763-b17c-ee36620bafc7", "mail:67a7dec1-69c9-440c-a492-f2b28f6c3a86"
	tagged := func(source string) map[string]any {
		metadata := stripe_gateway.Metadata(founder, submission, "week")
		metadata["source"] = source
		return metadata
	}
	weekPaid := stripe_gateway.Session("cs_week", "pi_week", tagged(week))
	monthMetadata := tagged(month)
	monthMetadata["plan"] = "month"
	monthSession := stripe_gateway.Session("cs_month", "", monthMetadata)
	monthSession["mode"], monthSession["payment_intent"] = "subscription", nil
	firstInvoice := stripe_gateway.Invoice("in_first", "sub_1", monthMetadata)
	firstInvoice["billing_reason"] = "subscription_create"
	renewal := stripe_gateway.Invoice("in_renewal", "sub_1", monthMetadata)
	subscribed := stripe_gateway.Subscription("sub_1", "active", false, time.Now().AddDate(0, 1, 0), monthMetadata)

	for name, told := range map[string][]event{
		"as Stripe tells them": {
			{"evt_1", stripe.EventTypeCheckoutSessionCompleted, weekPaid},
			{"evt_2", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, weekPaid},
			{"evt_3", stripe.EventTypeCustomerSubscriptionCreated, subscribed},
			{"evt_4", stripe.EventTypeInvoicePaid, firstInvoice},
			{"evt_5", stripe.EventTypeCheckoutSessionCompleted, monthSession},
			{"evt_6", stripe.EventTypeInvoicePaid, renewal},
		},
		"the other way, and each again": {
			{"evt_6", stripe.EventTypeInvoicePaid, renewal},
			{"evt_5", stripe.EventTypeCheckoutSessionCompleted, monthSession},
			{"evt_4", stripe.EventTypeInvoicePaid, firstInvoice},
			{"evt_3", stripe.EventTypeCustomerSubscriptionCreated, subscribed},
			{"evt_2", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, weekPaid},
			{"evt_1", stripe.EventTypeCheckoutSessionCompleted, weekPaid},
			{"evt_4", stripe.EventTypeInvoicePaid, firstInvoice},
			{"evt_2", stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded, weekPaid},
			{"evt_6", stripe.EventTypeInvoicePaid, renewal},
		},
		"each told as another event too": {
			{"evt_4", stripe.EventTypeInvoicePaid, firstInvoice},
			{"evt_4b", stripe.EventTypeInvoicePaid, firstInvoice},
			{"evt_1", stripe.EventTypeCheckoutSessionCompleted, weekPaid},
			{"evt_1b", stripe.EventTypeCheckoutSessionCompleted, weekPaid},
		},
	} {
		t.Run(name, func(t *testing.T) {
			db := server.OpenNewSchema(t, "shop", migrations.FS)
			target, err := orders.ParseTarget(submission, "")
			require.NoError(t, err)
			opened := postgres_checkout_store.New(db)
			require.NoError(t, opened.Save(t.Context(), checkouts.Legacy(checkouts.Page{Session: "cs_week"}, target, week,
				time.Now())))
			require.NoError(t, opened.Save(t.Context(), checkouts.Legacy(checkouts.Page{Session: "cs_month"}, target, month,
				time.Now())))
			endpoint := funnelEndpoint(db)

			for _, each := range told {
				payload, signature := stripe_gateway.Signed(each.id, each.kind, each.object, time.Now())
				require.Equal(t, http.StatusOK, post(t, endpoint, payload, signature), each.id)
			}

			read, err := funnel_query.NewPostgresQuery(db, nil).Funnel(t.Context(), []orders.Source{week, month})
			require.NoError(t, err)
			require.Len(t, read.GetFunnels(), 2)
			for _, funnel := range read.GetFunnels() {
				assert.Equal(t, uint32(1), funnel.GetOpened(), funnel.GetSource())
				assert.Equal(t, uint32(1), funnel.GetPaid(), funnel.GetSource())
			}
		})
	}
}
