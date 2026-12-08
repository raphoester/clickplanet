package listen_for_events_handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1/flagmissionsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/get_flag_mission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/usecases/listen_for_events_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/listen_for_events_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

var (
	ada     = flagmissions.AccountID{15: 1}
	mission = flagmissions.MissionID{15: 7}
)

type stubUseCase struct {
	out   get_flag_mission_usecase.Out
	asked chan flagmissions.AccountID
}

func (s stubUseCase) Execute(_ context.Context, account flagmissions.AccountID, sink listen_for_events_usecase.Sink) error {
	s.asked <- account
	if err := sink.SendFlagMission(s.out); err != nil {
		return err //nolint:wrapcheck // the stream's own error.
	}
	return sink.SendHeartbeat() //nolint:wrapcheck // the stream's own error.
}

func breaking(t *testing.T) get_flag_mission_usecase.Out {
	t.Helper()

	flag, err := flagmissions.DayOf(flagmissions.DaySnapshot{Progress: 40, Mission: &flagmissions.MissionSnapshot{
		ID: mission, Order: flagmissions.BreakShields{Flag: "dz", Goal: 150}, Points: 2,
	}})
	require.NoError(t, err)
	return get_flag_mission_usecase.Out{Flag: flag}
}

func listen(t *testing.T, useCase stubUseCase, signedIn bool) *connect.ServerStreamForClient[flagmissionsv1.FlagMissionEvent] {
	t.Helper()

	handler := listen_for_events_handler.New(useCase)
	mux := http.NewServeMux()
	mux.Handle(flagmissionsv1connect.FlagMissionServiceListenForEventsProcedure, connect.NewServerStreamHandler(
		flagmissionsv1connect.FlagMissionServiceListenForEventsProcedure, handler.ListenForEvents,
	))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if signedIn {
			r = r.WithContext(cpctx.AddAccountToContext(r.Context(), ada.String()))
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	stream, err := flagmissionsv1connect.NewFlagMissionServiceClient(server.Client(), server.URL).ListenForEvents(ctx,
		connect.NewRequest(&flagmissionsv1.ListenForEventsRequest{}))
	require.NoError(t, err)
	t.Cleanup(func() { _ = stream.Close() })
	return stream
}

func TestAStreamWithAnAccountGetsItsFlagMissionAsGetFlagMissionAnswersIt(t *testing.T) {
	useCase := stubUseCase{out: breaking(t), asked: make(chan flagmissions.AccountID, 1)}
	stream := listen(t, useCase, true)

	require.True(t, stream.Receive(), stream.Err())
	answer := stream.Msg().GetFlagMission()
	require.NotNil(t, answer, "the flag mission comes first: %v", stream.Msg())
	assert.Equal(t, mission.String(), answer.GetFlagMission().GetId())
	assert.Equal(t, uint32(40), answer.GetFlagMission().GetBreakShields().GetBroken())

	require.True(t, stream.Receive(), stream.Err())
	assert.NotNil(t, stream.Msg().GetHeartbeat())
	assert.Equal(t, ada, <-useCase.asked)
}

func TestAStreamWithNoAccountIsRefused(t *testing.T) {
	useCase := stubUseCase{out: breaking(t), asked: make(chan flagmissions.AccountID, 1)}
	stream := listen(t, useCase, false)

	require.False(t, stream.Receive())
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(stream.Err()))
	assert.Empty(t, useCase.asked)
}
