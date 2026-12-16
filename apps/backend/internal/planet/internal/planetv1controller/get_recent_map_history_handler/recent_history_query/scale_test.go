package recent_history_query_test

import (
	"crypto/sha256"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/postgres_era_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler/recent_history_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestRecentHistoryAtScale(t *testing.T) {
	if os.Getenv("CP_RECENT_HISTORY_SCALE") != "1" {
		t.Skip("seeds 3.75 million ledger events")
	}
	db := server.OpenNewSchema(t, "planet", migrations.FS)
	ctx := t.Context()
	_, err := db.On(ctx).ExecContext(ctx, `
		UPDATE eras SET board = 2 WHERE map = 'world';
		INSERT INTO ledger_head (head) VALUES (3000000)`)
	require.NoError(t, err)
	_, err = db.On(ctx).ExecContext(ctx, `
		INSERT INTO ledger_events (position, map, board, kind, tile, scope, country, previous, taken_at, payload)
		SELECT n, 'world', 2, (CASE WHEN n%9 < 4 THEN 'take' ELSE 'strike' END)::ledger_event_kind,
			1 + abs(hashint4(n)::bigint) % 32003, '203.0.113.7',
			chr(97+n%17)||chr(97+n%13), 'de',
			$1::timestamptz - (3750000 - n) * interval '345.6 milliseconds',
			CASE WHEN n%9 >= 4 THEN '{"shields":1}'::jsonb END
		FROM generate_series(0,3749999) n`, now)
	require.NoError(t, err)
	_, err = db.On(ctx).ExecContext(ctx, "VACUUM ANALYZE ledger_events")
	require.NoError(t, err)
	ground, err := embedded_board.Shipped("earth-2")
	require.NoError(t, err)
	tiles := int(ground.Tiles())
	busy := &day{geography: ground.Geography(), random: rand.New(rand.NewPCG(11, 11)), tiles: tiles, owners: make([]string, tiles+1), spot: 600} //nolint:gosec // Reproduce the same map for each measurement.
	busy.hold()
	owners := make(map[uint32]string, tiles)
	for i, country := range busy.owners {
		if country != "" {
			owners[uint32(i)] = country
		}
	}
	kept := inmemory_tile_storage.NewMemoryPersistence(owners)
	kept.Remapped(clicks.World, eras.Earth2.ID)
	clock := cptime.NewFixedClock(now)
	storage := inmemory_tile_storage.New(clicks.OneGround{Ground: ground}, clicks.NewPlayed(), clicks.NoCapitals(),
		inmemory_tile_storage.Config{}, kept, cpatomic.FakeTransactioner{}, &inmemory_tile_storage.RecordedPlacements{}, clock, slog.New(slog.DiscardHandler))
	require.NoError(t, storage.Load(ctx, clicks.World.On(eras.Earth2.ID)))
	eraStore := postgres_era_store.New(db)
	runtime.GC()
	t.Log("seeded", tiles)
	open := func() *recent_history_query.PostgresQuery {
		q := recent_history_query.NewPostgresQuery(db, storage, eraStore, clock)
		require.NoError(t, q.Restore(ctx))
		return q
	}
	const path = planetv1connect.ClickServiceGetRecentMapHistoryProcedure
	serve := func(q *recent_history_query.PostgresQuery) http.Handler {
		h := get_recent_map_history_handler.New(q, clock)
		return connect.NewUnaryHandler(path, h.GetRecentMapHistory, connect.WithIdempotency(connect.IdempotencyNoSideEffects), get_recent_map_history_handler.Compression(q))
	}
	get := func(label string, h http.Handler, status int) [sha256.Size]byte {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, path+"?connect=v1&encoding=proto&message=", http.NoBody)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		start := time.Now()
		h.ServeHTTP(rec, req)
		elapsed := time.Since(start)
		require.Equal(t, status, rec.Code)
		digest := sha256.Sum256(rec.Body.Bytes())
		t.Logf("%s: %v, %d bytes, digest %x", label, elapsed, rec.Body.Len(), digest)
		return digest
	}
	build := func(label string, q *recent_history_query.PostgresQuery) {
		var longest, mostCPU time.Duration
		resumed := cpu(t)
		var slices int
		q.Measure(func(d time.Duration) {
			slices++
			work := cpu(t) - resumed
			if work > mostCPU || d > longest {
				t.Logf("slice %d: %v wall, %v Go CPU", slices, d, work)
			}
			mostCPU = max(mostCPU, work)
			if d > longest {
				longest = d
			}
		}, func() { resumed = cpu(t) })
		before := cpu(t)
		start := time.Now()
		require.NoError(t, q.Next(ctx))
		elapsed := time.Since(start)
		used := cpu(t) - before
		t.Logf("%s: %v, cpu %v = %.1f%%, %d slices, longest wall %v, most Go CPU %v", label, elapsed, used, 100*float64(used)/float64(elapsed), slices, longest, mostCPU)
	}
	q := open()
	h := serve(q)
	get("empty", h, http.StatusServiceUnavailable)
	build("cold", q)
	ready := get("ready", h, http.StatusOK)
	start := time.Now()
	q = open()
	t.Log("boot restore", time.Since(start))
	h = serve(q)
	require.Equal(t, ready, get("restart", h, http.StatusOK))
	require.False(t, q.Busy())
	clock.Advance(30 * time.Minute)
	require.Equal(t, ready, get("stale", h, http.StatusOK))
	build("step", q)
	get("updated", h, http.StatusOK)
}

func cpu(t *testing.T) time.Duration {
	var usage syscall.Rusage
	require.NoError(t, syscall.Getrusage(syscall.RUSAGE_SELF, &usage))
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}
