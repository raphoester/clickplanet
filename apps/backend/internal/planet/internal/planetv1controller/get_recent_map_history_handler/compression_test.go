package get_recent_map_history_handler_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler/recent_history_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestAColdCacheReturnsAnEmptyDayWithoutCachingIt(t *testing.T) {
	res, err := ask(t, stubQuery{err: recent_history_query.ErrUnavailable}, next)
	require.NoError(t, err)
	require.NotNil(t, res.Msg.GetHistory())
	assert.Empty(t, res.Msg.GetHistory().GetFrames())
	assert.Equal(t, "no-store", res.Header().Get("Cache-Control"))
}

type cached struct {
	history     *planetv1.MapHistory
	raw, zipped []byte
}

func (c cached) Encoded(h *planetv1.MapHistory) ([]byte, bool) { return c.raw, h == c.history }
func (c cached) Compressed(raw []byte) ([]byte, bool)          { return c.zipped, bytes.Equal(raw, c.raw) }

func TestConnectReusesOnlyTheBytesOfTheAnswerItChose(t *testing.T) {
	history := &planetv1.MapHistory{Hits: []*planetv1.TileHits{{Tile: 7, Hits: 3}}}
	response := &planetv1.GetRecentMapHistoryResponse{History: history}
	raw, err := proto.Marshal(response)
	require.NoError(t, err)
	var zipped bytes.Buffer
	writer := gzip.NewWriter(&zipped)
	writer.Name = "prepared"
	_, err = writer.Write(raw)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	cache := cached{history: history, raw: raw, zipped: zipped.Bytes()}

	get := func(selected *planetv1.MapHistory, encoding, compression string) []byte {
		const path = planetv1connect.ClickServiceGetRecentMapHistoryProcedure
		handler := get_recent_map_history_handler.New(stubQuery{history: selected}, cptime.NewFixedClock(next))
		serve := connect.NewUnaryHandler(path, handler.GetRecentMapHistory,
			connect.WithIdempotency(connect.IdempotencyNoSideEffects), get_recent_map_history_handler.Compression(cache))
		message := ""
		if encoding == "json" {
			message = "%7B%7D"
		}
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path+"?connect=v1&encoding="+encoding+"&message="+message, http.NoBody)
		req.Header.Set("Accept-Encoding", compression)
		rec := httptest.NewRecorder()
		serve.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, compression, rec.Header().Get("Content-Encoding"))
		return rec.Body.Bytes()
	}
	unzip := func(body []byte) []byte {
		reader, err := gzip.NewReader(bytes.NewReader(body))
		require.NoError(t, err)
		data, err := io.ReadAll(reader)
		require.NoError(t, err)
		require.NoError(t, reader.Close())
		return data
	}
	assert.Equal(t, zipped.Bytes(), get(history, "proto", "gzip"))
	assert.Equal(t, raw, get(history, "proto", ""))
	var jsonAnswer planetv1.GetRecentMapHistoryResponse
	require.NoError(t, protojson.Unmarshal(unzip(get(history, "json", "gzip")), &jsonAnswer))
	assert.True(t, proto.Equal(response, &jsonAnswer))

	replaced := &planetv1.MapHistory{}
	var other planetv1.GetRecentMapHistoryResponse
	require.NoError(t, proto.Unmarshal(unzip(get(replaced, "proto", "gzip")), &other))
	assert.True(t, proto.Equal(replaced, other.GetHistory()))
}
