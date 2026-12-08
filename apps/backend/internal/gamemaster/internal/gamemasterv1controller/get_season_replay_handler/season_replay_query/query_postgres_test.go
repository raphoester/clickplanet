package season_replay_query_test

import (
	"compress/gzip"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_season_replay_handler/season_replay_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/postgres_replay_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/replays/s3_replay_bucket"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cps3/cps3test"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestAPartKeptIsReadBackAsGetSeasonReplayAnswersIt(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "gamemaster", migrations.FS)
	files, err := cps3.New(cps3test.StartServer(t, "media").Config(), cptime.SystemClock{}, http.DefaultClient)
	require.NoError(t, err)
	bucket, store := s3_replay_bucket.New(files), postgres_replay_store.New(db)
	finale := replays.Part{Season: 0, Finale: true}
	history := &planetv1.MapHistory{Eras: []*planetv1.BoardEra{{Board: "earth-1"}}}

	key, err := bucket.Write(t.Context(), finale, history)
	require.NoError(t, err)
	require.NoError(t, store.Keep(t.Context(), finale, key))
	require.NoError(t, store.Keep(t.Context(), finale, "gamemaster/season-replays/another"))
	query := season_replay_query.NewPostgresQuery(db, bucket)
	snapshot, err := query.Snapshot(t.Context(), finale)
	require.NoError(t, err)
	gunzipped, err := gzip.NewReader(snapshot.Gzipped)
	require.NoError(t, err)
	answer, err := io.ReadAll(gunzipped)
	require.NoError(t, err)
	require.NoError(t, snapshot.Gzipped.Close())

	read := &gamemasterv1.GetSeasonReplayResponse{}
	require.NoError(t, proto.Unmarshal(answer, read))
	assert.True(t, proto.Equal(&gamemasterv1.GetSeasonReplayResponse{History: history}, read), "the first kept stays")
	built, err := store.Built(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []replays.Part{finale}, built)
	_, err = query.Snapshot(t.Context(), replays.Part{Season: 0})
	require.ErrorIs(t, err, replays.ErrNotBuilt)
}
