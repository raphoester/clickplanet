package get_season_replay_handler_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1/gamemasterv1connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_replay_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
)

var answer = &gamemasterv1.GetSeasonReplayResponse{History: &planetv1.MapHistory{
	Frames: []*planetv1.MapFrame{{Owners: []*planetv1.TileOwner{{Tile: 7, CountryId: "fr"}}}},
	Eras:   []*planetv1.BoardEra{{Board: "earth-2"}},
}}

type snapshots struct {
	built   map[replays.Part][]byte
	failing error
}

func (s snapshots) Snapshot(_ context.Context, part replays.Part) (replays.Snapshot, error) {
	if s.failing != nil {
		return replays.Snapshot{}, s.failing
	}
	gzipped, ok := s.built[part]
	if !ok {
		return replays.Snapshot{}, replays.ErrNotBuilt
	}
	return replays.Snapshot{Gzipped: io.NopCloser(bytes.NewReader(gzipped)), Size: int64(len(gzipped))}, nil
}

func gzipped(t *testing.T, message proto.Message) []byte {
	t.Helper()
	encoded, err := proto.Marshal(message)
	require.NoError(t, err)
	var zipped bytes.Buffer
	writer := gzip.NewWriter(&zipped)
	_, err = writer.Write(encoded)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return zipped.Bytes()
}

func serve(t *testing.T, query snapshots) *httptest.Server {
	t.Helper()
	routes := http.NewServeMux()
	routes.Handle(gamemasterv1connect.GamemasterServiceGetSeasonReplayProcedure,
		get_season_replay_handler.New(query, slog.New(slog.DiscardHandler)))
	server := httptest.NewServer(routes)
	t.Cleanup(server.Close)
	return server
}

func built(t *testing.T) snapshots {
	t.Helper()
	return snapshots{built: map[replays.Part][]byte{{Season: 1, Finale: true}: gzipped(t, answer)}}
}

func TestAConnectClientReadsTheSnapshotByGetAsThePageAsksAndByPost(t *testing.T) {
	server := serve(t, built(t))
	asked := connect.NewRequest(&gamemasterv1.GetSeasonReplayRequest{Season: 1, Finale: true})

	for name, options := range map[string][]connect.ClientOption{
		"get":  {connect.WithHTTPGet()},
		"post": {},
	} {
		t.Run(name, func(t *testing.T) {
			client := gamemasterv1connect.NewGamemasterServiceClient(server.Client(), server.URL, options...)

			res, err := client.GetSeasonReplay(t.Context(), asked)

			require.NoError(t, err)
			assert.True(t, proto.Equal(answer, res.Msg))
			assert.Equal(t, "public, max-age=86400, s-maxage=86400", res.Header().Get("Cache-Control"))
		})
	}
}

func TestACallerThatTakesNoGzipGetsTheProtobufAsItIs(t *testing.T) {
	server := serve(t, built(t))
	message, err := proto.Marshal(&gamemasterv1.GetSeasonReplayRequest{Season: 1, Finale: true})
	require.NoError(t, err)
	link := server.URL + gamemasterv1connect.GamemasterServiceGetSeasonReplayProcedure +
		"?connect=v1&encoding=proto&base64=1&message=" + base64.RawURLEncoding.EncodeToString(message)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, link, nil)
	require.NoError(t, err)
	req.Header.Set("Accept-Encoding", "identity")
	res, err := server.Client().Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Empty(t, res.Header.Get("Content-Encoding"))
	read := &gamemasterv1.GetSeasonReplayResponse{}
	require.NoError(t, proto.Unmarshal(body, read))
	assert.True(t, proto.Equal(answer, read))
}

func TestAPartNotBuiltIsNotFoundAndAFailureNamesNoCause(t *testing.T) {
	asked := connect.NewRequest(&gamemasterv1.GetSeasonReplayRequest{Season: 2})

	_, notBuilt := gamemasterv1connect.NewGamemasterServiceClient(http.DefaultClient, serve(t, built(t)).URL,
		connect.WithHTTPGet()).GetSeasonReplay(t.Context(), asked)
	_, failed := gamemasterv1connect.NewGamemasterServiceClient(http.DefaultClient,
		serve(t, snapshots{failing: errors.New("the bucket's key is wrong")}).URL).GetSeasonReplay(t.Context(), asked)

	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(notBuilt))
	assert.Equal(t, connect.CodeInternal, connect.CodeOf(failed))
	assert.NotContains(t, failed.Error(), "key")
}

func TestARequestInJSONIsRefused(t *testing.T) {
	client := gamemasterv1connect.NewGamemasterServiceClient(http.DefaultClient, serve(t, built(t)).URL,
		connect.WithHTTPGet(), connect.WithProtoJSON())

	_, err := client.GetSeasonReplay(t.Context(), connect.NewRequest(&gamemasterv1.GetSeasonReplayRequest{Season: 1}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
