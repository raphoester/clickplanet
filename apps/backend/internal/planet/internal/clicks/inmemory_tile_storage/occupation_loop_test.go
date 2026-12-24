//go:build testing

package inmemory_tile_storage_test

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/apply_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/read_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	world "github.com/raphoester/clickplanet.lol-backend/internal/void/testkit"
)

func loadFront(t testing.TB, g *clicks.Ground, rows *storage.MemoryPersistence, epoch int64) *storage.Storage {
	t.Helper()
	s := storage.New(clicks.OneGround{Ground: g}, clicks.NewPlayed(), clicks.NoCapitals(), storage.Config{}, rows, cpatomic.FakeTransactioner{}, &storage.RecordedPlacements{}, cptime.NewFixedClock(time.Unix(epoch, 0)), nil)
	require.NoError(t, s.Load(t.Context(), clicks.WorldStage))
	return s
}

type interceptedPort struct {
	occupationPort
	before    func(*planetv1.ApplyOccupationRequest)
	loseReply bool
}

var errNoReply = errors.New("connection lost after commit")

func (p *interceptedPort) ApplyOccupation(ctx context.Context, r *connect.Request[planetv1.ApplyOccupationRequest]) (*connect.Response[planetv1.ApplyOccupationResponse], error) {
	if p.before != nil {
		p.before(r.Msg)
	}
	res, err := p.ApplyOccupationHandler.ApplyOccupation(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("apply test proposal: %w", err)
	}
	if p.loseReply && res.Msg.GetAccepted() {
		p.loseReply = false
		return nil, errNoReply
	}
	return res, nil
}

// Force a real hit between the two RPCs on every beat. Losing a reply,
// repeated reads and a crash before the next beat must preserve each hit.
func TestOccupationLoopDoesNotStarveUnderContinuousHits(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	g, err := embedded.Shipped("earth-2")
	require.NoError(t, err)
	seed, data := world.Seed(t, g, outbreak)
	rows := storage.NewMemoryPersistence(nil)
	require.NoError(t, rows.SaveOccupation(t.Context(), clicks.WorldStage, data))
	s := loadFront(t, g, rows, 100)
	port := &interceptedPort{occupationPort: occupationPort{read_occupation_handler.New(s), apply_occupation_handler.New(s)}}
	pilot := world.New(t, g, port)
	initial, err := pilot.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	require.Equal(t, world.OpeningSize, initial.Area)
	var targets []clicks.OccupationTarget
	for _, c := range seed.Snapshot().Cells {
		if c.Open && c.Capacity == 0 {
			targets = append(targets, clicks.OccupationTarget{Tile: c.ID, Born: c.Born, Opening: clicks.MapVersion{Epoch: 100}})
		}
	}
	calls := 0
	port.before = func(_ *planetv1.ApplyOccupationRequest) {
		require.NotEmpty(t, targets)
		// Three hits before every commit are enough to free one exposed site.
		aim := targets[0]
		targets = targets[1:]
		for range 3 {
			require.True(t, s.StrikeOccupation(aim, cpsession.NoAccount, func() bool { return true }))
		}
		calls++
	}
	const beats = 15
	for i := 1; i <= beats; i++ {
		port.loseReply = i == 4
		err = pilot.Pulse(t.Context())
		if i == 4 {
			require.ErrorIs(t, err, errNoReply)
		} else {
			require.NoError(t, err)
		}
		require.Equal(t, i, calls, "no retry needed for an unrelated hit")
		for range 2 {
			status, e := pilot.WorldVoid(t.Context(), nil)
			require.NoError(t, e)
			require.EqualValues(t, i*3, status.Strikes)
			require.EqualValues(t, i, status.Liberated)
			require.Equal(t, initial.Area-i, status.Area)
		}
	}
	require.NoError(t, s.Flush(t.Context()))
	reboot := together(t, loadFront(t, g, rows, 200), g)
	status, err := reboot.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	require.EqualValues(t, beats*3, status.Strikes)
	require.EqualValues(t, beats, status.Liberated)
	require.Equal(t, initial.Area-beats, status.Area)
	reboot.PulseVoid()
	v := reboot.ReadOccupation(0, "", 0, false)
	require.Empty(t, v.Impacts)
	require.Zero(t, v.Paid)
}

type planetHandler struct {
	planetv1connect.UnimplementedInternalServiceHandler
	port occupationPort
}

func (h planetHandler) ReadOccupation(ctx context.Context, r *connect.Request[planetv1.ReadOccupationRequest]) (*connect.Response[planetv1.ReadOccupationResponse], error) {
	v, err := h.port.ReadOccupation(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("read terrain: %w", err)
	}
	return v, nil
}

func (h planetHandler) ApplyOccupation(ctx context.Context, r *connect.Request[planetv1.ApplyOccupationRequest]) (*connect.Response[planetv1.ApplyOccupationResponse], error) {
	v, err := h.port.ApplyOccupation(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("commit pulse: %w", err)
	}
	return v, nil
}

// The benchmark uses Connect's real wire path. The timer excludes asset
// loading, startup and the one-time transfer of static terrain facts.
func BenchmarkOccupationLoopback(b *testing.B) {
	g, err := embedded.Shipped("earth-2")
	require.NoError(b, err)
	_, data := world.Seed(b, g, outbreak)
	rows := storage.NewMemoryPersistence(nil)
	require.NoError(b, rows.SaveOccupation(b.Context(), clicks.WorldStage, data))
	s := loadFront(b, g, rows, 100)
	port := occupationPort{read_occupation_handler.New(s), apply_occupation_handler.New(s)}
	_, h := planetv1connect.NewInternalServiceHandler(planetHandler{port: port})
	server := httptest.NewServer(h)
	b.Cleanup(server.Close)
	pilot := world.New(b, g, planetv1connect.NewInternalServiceClient(server.Client(), server.URL))
	status, err := pilot.WorldVoid(b.Context(), nil)
	require.NoError(b, err)
	require.Equal(b, world.OpeningSize, status.Area)
	b.ReportAllocs()
	for b.Loop() {
		for range 75 {
			s.PaidWorldClick(0)
		}
		if err := pilot.Pulse(b.Context()); err != nil {
			b.Fatal(err)
		}
	}
}

// Drive the original, synchronous Front and the split path with the same
// paid hits. Compare every visible site and the underlying tally on every
// beat, including a restart with strikes still in the journal.
func TestOccupationMatchesDirectSimulation(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	ctx := t.Context()
	g, err := embedded.Shipped("earth-2")
	require.NoError(t, err)
	seed, _ := world.Seed(t, g, outbreak)
	owners := map[uint32]string{}
	for _, c := range seed.Snapshot().Cells {
		owners[c.ID] = "fr"
	}
	direct, data := world.Erupted(t, g, outbreak, owners, world.DefaultSettings())
	rows := storage.NewMemoryPersistence(owners)
	require.NoError(t, rows.SaveOccupation(ctx, clicks.WorldStage, data))
	s := together(t, loadFront(t, g, rows, 100), g)
	var opening clicks.MapVersion
	expanded := false
	compare := func() {
		t.Helper()
		st, e := s.WorldVoid(ctx, nil)
		require.NoError(t, e)
		expected := direct.Status()
		expected.Revision = st.Revision
		require.Equal(t, expected, st)
		snapshot := direct.Snapshot()
		batch, e := s.StateBatchDense(1, g.Tiles())
		require.NoError(t, e)
		require.NotNil(t, batch.Occupation)
		got := batch.Occupation
		opening = got.Opening
		require.Len(t, got.Cells, len(snapshot.Cells))
		cells := make(map[uint32]clicks.OccupiedTile, len(got.Cells))
		for _, c := range got.Cells {
			cells[c.ID] = c
		}
		held := len(owners)
		for _, c := range snapshot.Cells {
			cell := cells[c.ID]
			if c.ID != cell.ID || c.Born != cell.Born || c.Open != cell.Open || c.HP != cell.HP || cell.Anchor != (c.Capacity > 0) {
				t.Fatalf("beat %d, site %d: want %+v, got %+v", snapshot.Beat, c.ID, c, cell)
			}
			if owners[c.ID] != "" {
				held--
			} else {
				expanded = true
			}
		}
		require.Equal(t, held, s.Held("fr"))
	}
	compare()
	for beat := 0; beat < world.CounterBeats+32; beat++ {
		n := 0
		for _, c := range direct.Snapshot().Cells {
			if !c.Open {
				continue
			}
			aim, ok := direct.Target(c.ID)
			require.True(t, ok)
			target := clicks.OccupationTarget{Opening: opening, Tile: c.ID, Born: c.Born}
			for range 1 + (beat+n)%3 {
				hit := direct.Strike(aim, func() bool { return true })
				got := s.StrikeOccupation(target, cpsession.NoAccount, func() bool { return true })
				require.Equal(t, hit.Hit, got)
			}
			n++
			if n == 7 {
				break
			}
		}
		require.Equal(t, 7, n)
		if beat == 6 {
			require.NoError(t, s.Flush(ctx))
			s = together(t, loadFront(t, g, rows, 200), g)
			compare()
		}
		ordinary := 48 + beat%24
		for range ordinary {
			s.PaidWorldClick(0)
		}
		direct.Beat(ordinary)
		s.PulseVoid()
		compare()
	}
	require.True(t, expanded, "a real advance beyond the original landing must be exercised")
}

func TestOccupationOperatorRetriesOnlyARejectedOrder(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	ctx := t.Context()
	g, err := embedded.Shipped("earth-2")
	require.NoError(t, err)
	direct, data := world.Seed(t, g, outbreak)
	rows := storage.NewMemoryPersistence(nil)
	require.NoError(t, rows.SaveOccupation(ctx, clicks.WorldStage, data))
	s := loadFront(t, g, rows, 100)
	port := &interceptedPort{occupationPort: occupationPort{read_occupation_handler.New(s), apply_occupation_handler.New(s)}}
	pilot := world.New(t, g, port)
	initial, err := pilot.WorldVoid(ctx, nil)
	require.NoError(t, err)
	var target clicks.OccupationTarget
	for _, c := range direct.Snapshot().Cells {
		if c.Open {
			target = clicks.OccupationTarget{Opening: clicks.MapVersion{Epoch: 100}, Tile: c.ID, Born: c.Born}
			break
		}
	}
	calls := 0
	port.before = func(_ *planetv1.ApplyOccupationRequest) {
		calls++
		if calls == 1 {
			require.True(t, s.StrikeOccupation(target, cpsession.NoAccount, func() bool { return true }))
		}
	}
	pause := world.Order{Action: "pause", Revision: initial.Revision, Board: g.Name()}
	status, err := pilot.ControlWorldVoid(ctx, pause)
	require.NoError(t, err)
	require.Equal(t, 2, calls)
	require.True(t, status.Regulatory.Paused)
	require.EqualValues(t, 1, status.Strikes)
	_, err = pilot.ControlWorldVoid(ctx, pause)
	require.ErrorIs(t, err, world.ErrStale)
	require.Equal(t, 2, calls)
	port.loseReply = true
	_, err = pilot.ControlWorldVoid(ctx, world.Order{Action: "resume", Revision: status.Revision, Board: g.Name()})
	require.ErrorIs(t, err, errNoReply)
	status, err = pilot.WorldVoid(ctx, nil)
	require.NoError(t, err)
	require.False(t, status.Regulatory.Paused)
	require.Equal(t, 3, calls)
	require.EqualValues(t, 1, status.Strikes)
}
