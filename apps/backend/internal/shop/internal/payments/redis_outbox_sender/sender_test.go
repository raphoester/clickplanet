package redis_outbox_sender_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments/redis_outbox_sender"
)

type recorder struct {
	sent []proto.Message
	err  error
}

func (r *recorder) Send(_ context.Context, messages ...proto.Message) error {
	r.sent = append(r.sent, messages...)
	return r.err
}

func TestTheShopsFactsAreEventsAndTheFlagsCommandsLeftAtTheDeployAreCommands(t *testing.T) {
	events, commands := &recorder{}, &recorder{}
	received, takenBack := &shopv1.PaymentReceived{PaymentId: "cs_1"}, &shopv1.PaymentTakenBack{PaymentId: "cs_1"}
	refused := &shopv1.PaymentRefused{PaymentId: "in_1"}
	grant, takeBack := &flagsv1.GrantTime{GrantId: "stripe:in_0"}, &flagsv1.TakeBackTime{GrantId: "stripe:in_0"}

	require.NoError(t, redis_outbox_sender.New(events, commands).Send(t.Context(),
		grant, received, takeBack, takenBack, refused))

	assert.Equal(t, []proto.Message{received, takenBack, refused}, events.sent)
	assert.Equal(t, []proto.Message{grant, takeBack}, commands.sent)
}

func TestAMessageTheOutboxDoesNotKeepIsRefusedAndNothingIsSent(t *testing.T) {
	events, commands := &recorder{}, &recorder{}

	err := redis_outbox_sender.New(events, commands).Send(t.Context(), &shopv1.PaymentReceived{}, wrapperspb.String("x"))

	require.Error(t, err)
	assert.Empty(t, events.sent)
	assert.Empty(t, commands.sent)
}

func TestARefusedSendFails(t *testing.T) {
	cause := errors.New("redis is down")

	err := redis_outbox_sender.New(&recorder{err: cause}, &recorder{}).Send(t.Context(), &shopv1.PaymentReceived{})

	require.ErrorIs(t, err, cause)
}
