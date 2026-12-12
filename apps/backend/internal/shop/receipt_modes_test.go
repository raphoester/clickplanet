package shop_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
	"google.golang.org/protobuf/proto"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/postgres_payment_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler/report_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/stripe_gateway"
)

func TestReceiptModesAndInvoicePaymentMonthDoNotChangeFlagGrantTime(t *testing.T) {
	ctx := t.Context()
	db := server.OpenNewSchema(t, "shop", migrations.FS)
	endpoint := funnelEndpoint(db)
	store := postgres_payment_store.New(db)
	dec := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	paid := dec.Add(-time.Second)
	invoice := func(id string, mode *bool, at time.Time) {
		t.Helper()
		object := stripe_gateway.Invoice("in_"+id, "sub_1", stripe_gateway.Metadata(founder, submission, "month"))
		if !at.IsZero() {
			object["status_transitions"] = map[string]any{"paid_at": at.Unix()}
		}
		event := map[string]any{
			"object": "event", "id": "evt_" + id, "type": stripe.EventTypeInvoicePaid, "created": dec.Unix(),
			"api_version": stripe.APIVersion, "data": map[string]any{"object": object},
		}
		if mode != nil {
			event["livemode"] = *mode
		}
		raw, err := json.Marshal(event)
		require.NoError(t, err)
		signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
			Payload: raw, Secret: stripe_gateway.TestSecret, Timestamp: time.Now(),
		})
		for range 2 {
			require.Equal(t, http.StatusOK, post(t, endpoint, signed.Payload, signed.Header))
		}
		p, err := store.Payment(ctx, payments.PaymentID("in_"+id))
		require.NoError(t, err)
		assert.Equal(t, mode, p.TakeSnapshot().LiveMode)
		if at.IsZero() {
			at = dec
		}
		assert.Equal(t, at, p.TakeSnapshot().PaidAt)
	}
	invoice("real", proto.Bool(true), paid)
	var payload []byte
	require.NoError(t, db.On(ctx).QueryRowContext(ctx, "SELECT payload FROM outbox").Scan(&payload))
	grant := &shopv1.PaymentTaken{}
	require.NoError(t, proto.Unmarshal(payload, grant))
	assert.Equal(t, dec, grant.GetPaidAt().AsTime(), "grant retains Stripe event time")

	// Older non-live charges by the same buyer prove neither an earlier live purchase nor a renewal.
	invoice("simulated", proto.Bool(false), paid.Add(-time.Hour))
	invoice("legacy", nil, paid.Add(-2*time.Hour))
	invoice("fallback", nil, time.Time{})
	query := report_query.NewPostgresQuery(db, false)
	november, err := query.Report(ctx, dec.AddDate(0, -1, 0))
	require.NoError(t, err)
	require.Len(t, november.GetCurrencies(), 1)
	row := november.GetCurrencies()[0]
	assert.EqualValues(t, 1000, row.GetGross())
	assert.EqualValues(t, 1, row.GetCharges())
	assert.EqualValues(t, 1, row.GetUnclassifiedInvoices())
	assert.EqualValues(t, 1, november.GetPayers())
	assert.Zero(t, november.GetRepeatBuyers())
	assert.EqualValues(t, 1, november.GetExcluded().GetTest())
	assert.EqualValues(t, 1, november.GetExcluded().GetUnknown())
	december, err := query.Report(ctx, dec)
	require.NoError(t, err)
	assert.Empty(t, december.GetCurrencies(), "no live sales or inputs")
	assert.Zero(t, december.GetPayers())
	assert.EqualValues(t, 1, december.GetExcluded().GetUnknown())
}
