package count_push_asks_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/authv1controller/count_push_asks_handler"
)

type window struct {
	since time.Time
	until time.Time
}

type stubQuery struct {
	answer *authv1.CountPushAsksResponse
	asked  []window
}

func (s *stubQuery) Counts(_ context.Context, since, until time.Time) (*authv1.CountPushAsksResponse, error) {
	s.asked = append(s.asked, window{since: since, until: until})
	return s.answer, nil
}

func counted() *stubQuery {
	return &stubQuery{answer: &authv1.CountPushAsksResponse{Counts: []*authv1.PushAskCount{
		{Step: authv1.PushAskStep_PUSH_ASK_STEP_YES, Device: authv1.Device_DEVICE_ANDROID, Accounts: 4},
	}}}
}

func TestTheCountsOfTheWindowAskedAreAnswered(t *testing.T) {
	query := counted()
	since := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)

	answer, err := count_push_asks_handler.New(query).CountPushAsks(t.Context(), connect.NewRequest(&authv1.CountPushAsksRequest{
		Since: timestamppb.New(since), Until: timestamppb.New(until),
	}))

	require.NoError(t, err)
	assert.True(t, proto.Equal(query.answer, answer.Msg))
	assert.Equal(t, []window{{since: since, until: until}}, query.asked)
}

func TestAnUnsetBoundIsNoBound(t *testing.T) {
	query := counted()

	_, err := count_push_asks_handler.New(query).CountPushAsks(t.Context(), connect.NewRequest(&authv1.CountPushAsksRequest{}))

	require.NoError(t, err)
	assert.Equal(t, []window{{}}, query.asked)
}
