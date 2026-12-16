package ssh_replay_source

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/replays"
	clipsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clips/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clips/v1/clipsv1connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
)

type localServer struct{ http.Handler }

func (s localServer) Do(req *http.Request) (*http.Response, error) {
	recorder := httptest.NewRecorder()
	s.ServeHTTP(recorder, req)
	return recorder.Result(), nil
}

func TestTheRunnerReassemblesAllThreeStreams(t *testing.T) {
	start := time.Now().UTC()
	w := replays.Window{Since: start, Until: start.Add(time.Hour)}
	since, until := timestamppb.New(w.Since), timestamppb.New(w.Until)
	events := []*planetv1.ReplayedEvent{{At: since}, {At: timestamppb.New(start.Add(time.Second))}}
	opening := &planetv1.GetMapResponse{Board: "earth-2"}
	frames := []*planetv1.MapFrame{{At: since, Whole: &planetv1.WholeMap{Codes: []string{""}}}, {At: until}}
	hits := []*planetv1.TileHits{{Tile: 3, Hits: 2}}
	fighters := []*clipsv1.Fighter{{Number: 1, Name: "Ada"}, {Number: 2, Name: "Eve"}}
	mux := http.NewServeMux()
	console := localServer{mux}
	source := Streams{console: console, internal: console}
	replayPath := planetv1connect.AdminServiceStreamReplayProcedure
	mux.Handle(replayPath, connect.NewServerStreamHandler(replayPath, func(_ context.Context, req *connect.Request[planetv1.GetReplayRequest], stream *connect.ServerStream[planetv1.GetReplayResponse]) error {
		require.True(t, proto.Equal(req.Msg.Since, since))
		if err := stream.Send(&planetv1.GetReplayResponse{Events: events[:1]}); err != nil {
			return err
		}
		return stream.Send(&planetv1.GetReplayResponse{Opening: opening, Since: since, Until: until, Events: events[1:]})
	}))
	historyPath := planetv1connect.InternalServiceStreamMapHistoryProcedure
	mux.Handle(historyPath, connect.NewServerStreamHandler(historyPath, func(_ context.Context, req *connect.Request[planetv1.GetMapHistoryRequest], stream *connect.ServerStream[planetv1.GetMapHistoryResponse]) error {
		require.Equal(t, time.Hour, req.Msg.GetStep().AsDuration())
		for _, frame := range frames {
			if err := stream.Send(&planetv1.GetMapHistoryResponse{History: &planetv1.MapHistory{Frames: []*planetv1.MapFrame{frame}}}); err != nil {
				return err
			}
		}
		return stream.Send(&planetv1.GetMapHistoryResponse{History: &planetv1.MapHistory{Hits: hits}})
	}))
	castPath := clipsv1connect.AdminServiceStreamCastProcedure
	mux.Handle(castPath, connect.NewServerStreamHandler(castPath, func(_ context.Context, req *connect.Request[clipsv1.MakeCastRequest], stream *connect.ServerStream[clipsv1.StreamCastResponse]) error {
		require.True(t, proto.Equal(req.Msg.Until, until))
		for _, slot := range []uint32{1, 2, 2} {
			if err := stream.Send(&clipsv1.StreamCastResponse{Takes: []*clipsv1.CastTake{{Fighter: slot}}}); err != nil {
				return err
			}
		}
		return stream.Send(&clipsv1.StreamCastResponse{Cast: &clipsv1.Cast{Id: "cast", Fighters: fighters}, FighterNumbers: []uint32{2, 1}})
	}))
	replay, err := source.Replay(t.Context(), w)
	require.NoError(t, err)
	wantReplay, err := protojson.Marshal(&planetv1.GetReplayResponse{Opening: opening, Since: since, Until: until, Events: events})
	require.NoError(t, err)
	assert.JSONEq(t, string(wantReplay), string(replay.Document))
	history, err := source.History(t.Context(), w)
	require.NoError(t, err)
	wantHistory, err := protojson.Marshal(&planetv1.GetMapHistoryResponse{History: &planetv1.MapHistory{Frames: frames, Hits: hits}})
	require.NoError(t, err)
	assert.JSONEq(t, string(wantHistory), string(history.Document))
	cast, err := source.Cast(t.Context(), w)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"cast","fighters":[{"number":1,"name":"Ada"},{"number":2,"name":"Eve"}],"takes":[{"fighter":2},{"fighter":1},{"fighter":1}]}`, string(cast.Document))
}

func TestAFailedStreamIsNotRetriedOrSaved(t *testing.T) {
	path := planetv1connect.AdminServiceStreamReplayProcedure
	client := localServer{connect.NewServerStreamHandler(path, func(_ context.Context, _ *connect.Request[planetv1.GetReplayRequest], stream *connect.ServerStream[planetv1.GetReplayResponse]) error {
		if err := stream.Send(&planetv1.GetReplayResponse{Events: []*planetv1.ReplayedEvent{{}}}); err != nil {
			return err
		}
		return connect.NewError(connect.CodeUnimplemented, errors.New("stopped midstream"))
	})}
	source := Streams{console: client}
	got, err := source.Replay(t.Context(), replays.Window{Since: time.Now(), Until: time.Now().Add(time.Hour)})
	require.ErrorContains(t, err, "incomplete stream")
	assert.Empty(t, got.Document)
}
