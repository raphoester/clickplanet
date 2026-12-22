package record_journey_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/record_journey_handler"
)

type recorder struct {
	account uuid.UUID
	linked  bool
	calls   int
	err     error
}

func (r *recorder) Record(_ context.Context, account uuid.UUID, linked bool, _ time.Time, _ *shopv1.RecordJourneyRequest) error {
	r.account, r.linked = account, linked
	r.calls++
	return r.err
}

func TestOnlyKnownObservationsFromAnAccountWhileSelling(t *testing.T) {
	id := uuid.New()
	guest := cpctx.AddAccountToContext(t.Context(), id.String())
	player := cpctx.AddLinkedToContext(guest)
	store := &recorder{}
	on := record_journey_handler.New(store, true)
	off := record_journey_handler.New(store, false)
	report := func() *shopv1.RecordJourneyRequest {
		return &shopv1.RecordJourneyRequest{EventId: uuid.NewString(), JourneyId: uuid.NewString(), Event: "preview", Product: "supporter.12", Device: "desktop", Source: "unknown"}
	}
	_, err := on.RecordJourney(t.Context(), connect.NewRequest(report()))
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	_, err = off.RecordJourney(guest, connect.NewRequest(report()))
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	for _, change := range []func(*shopv1.RecordJourneyRequest){
		func(r *shopv1.RecordJourneyRequest) { r.Event = "paid" },
		func(r *shopv1.RecordJourneyRequest) { r.Event = "auth_return" },
		func(r *shopv1.RecordJourneyRequest) { r.Event = "eligible" },
		func(r *shopv1.RecordJourneyRequest) { r.Product = "supporter.4294967296" },
		func(r *shopv1.RecordJourneyRequest) { r.Product = "supporter.01" },
		func(r *shopv1.RecordJourneyRequest) { r.Product = "pack.unknown" },
		func(r *shopv1.RecordJourneyRequest) { r.Entry = "https://example.test/" },
		func(r *shopv1.RecordJourneyRequest) { r.Source = "mail:private" },
		func(r *shopv1.RecordJourneyRequest) { r.Experiment = "player@example.test" },
		func(r *shopv1.RecordJourneyRequest) { r.Device = "Mozilla/5.0" },
		func(r *shopv1.RecordJourneyRequest) { r.JourneyId = "player" },
		func(r *shopv1.RecordJourneyRequest) { r.EventId = uuid.Nil.String() },
	} {
		r := report()
		change(r)
		_, err = on.RecordJourney(guest, connect.NewRequest(r))
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	}
	require.Zero(t, store.calls)
	_, err = on.RecordJourney(guest, connect.NewRequest(report()))
	require.NoError(t, err)
	assert.Equal(t, id, store.account)
	assert.False(t, store.linked)
	for _, product := range []string{"pack.pl", "pack.pw", "pack.void"} {
		r := report()
		r.Event = "auth_return"
		r.Product = product
		_, err = on.RecordJourney(player, connect.NewRequest(r))
		require.NoError(t, err)
		assert.True(t, store.linked)
	}
	store.err = journeys.ErrFull
	_, err = on.RecordJourney(guest, connect.NewRequest(report()))
	assert.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
}

func TestAMethodIsKeptOnlyOnAShekelsCheckout(t *testing.T) {
	player := cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), uuid.NewString()))
	store := &recorder{}
	h := record_journey_handler.New(store, true)
	checkout := func(product string, method shopv1.WalletPaymentMethod) *shopv1.RecordJourneyRequest {
		return &shopv1.RecordJourneyRequest{
			EventId: uuid.NewString(), JourneyId: uuid.NewString(), Event: "checkout", Product: product,
			Device: "android", Source: "unknown", Method: method,
		}
	}

	_, err := h.RecordJourney(player, connect.NewRequest(checkout("shekels", shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_PAYSAFECARD)))
	require.NoError(t, err)
	_, err = h.RecordJourney(player, connect.NewRequest(checkout("supporter.12", shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_UNSPECIFIED)))
	require.NoError(t, err)
	_, err = h.RecordJourney(player, connect.NewRequest(checkout("supporter.12", shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_CARD)))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	_, err = h.RecordJourney(player, connect.NewRequest(checkout("shekels", 99)))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Equal(t, 2, store.calls)
}
