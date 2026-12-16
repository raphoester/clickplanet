package ssh_replay_source

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/replays"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
)

func TestSlicesGiveTheSameReplayAsOneCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now().UTC().Add(123 * time.Millisecond)
		window := replays.Window{Since: start, Until: start.Add(6*time.Hour + time.Second)}
		at := func(d time.Duration) *timestamppb.Timestamp { return timestamppb.New(start.Add(d)) }
		events := make([]*planetv1.ReplayedEvent, 0, 6)
		for i, d := range []time.Duration{0, replaySpan - time.Nanosecond, replaySpan, replaySpan, 6 * time.Hour, 6*time.Hour + time.Second} {
			events = append(events, &planetv1.ReplayedEvent{At: at(d), Event: &planetv1.PlanetEvent{Event: &planetv1.PlanetEvent_TileUpdate{TileUpdate: &planetv1.TileUpdate{TileId: uint32(i + 1), CountryId: "fr"}}}})
		}
		asides := []*planetv1.ReplayAside{{OpenedAt: at(time.Hour), ClosedAt: at(5 * time.Hour)}, {OpenedAt: at(6 * time.Hour)}}
		var asked []replays.Window
		read := func(_ context.Context, w replays.Window) ([]byte, error) {
			asked = append(asked, w)
			part := &planetv1.GetReplayResponse{
				Opening: &planetv1.GetMapResponse{Board: "earth-2", StartTileId: uint32(w.Since.Sub(start)/time.Hour) + 1, Codes: []string{"", "de"}, Tiles: []byte{1, 0}},
				Since:   timestamppb.New(w.Since), Until: timestamppb.New(w.Until),
				Eras: []*planetv1.BoardEra{{Board: "earth-2", StartedAt: at(-time.Hour)}},
			}
			for _, event := range events {
				when := event.At.AsTime()
				if !when.Before(w.Since) && when.Before(w.Until) {
					part.Events = append(part.Events, event)
				}
			}
			for _, aside := range asides {
				if aside.OpenedAt.AsTime().Before(w.Until) && (aside.ClosedAt == nil || aside.ClosedAt.AsTime().After(w.Since)) {
					part.Asides = append(part.Asides, aside)
				}
			}
			return protojson.Marshal(part)
		}
		single, err := read(t.Context(), window)
		require.NoError(t, err)
		asked = asked[:0]
		began := time.Now()
		got, err := replaySlices(t.Context(), window, read)
		require.NoError(t, err)
		assert.JSONEq(t, string(single), string(got.Document))
		assert.Equal(t, 5, got.Events)
		assert.Equal(t, window, got.Window)
		require.Len(t, asked, 4)
		assert.Equal(t, 3*pause, time.Since(began))
		for i, w := range asked {
			assert.Equal(t, start.Add(time.Duration(i)*replaySpan), w.Since)
			assert.LessOrEqual(t, w.Until.Sub(w.Since), replaySpan)
		}
	})
}

func TestARefusedPrefixNeedsProofOfAResetOrSwitch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now().UTC()
		window := replays.Window{Since: start, Until: start.Add(3 * replaySpan)}
		reset := start.Add(replaySpan + time.Minute)
		refused := errors.New("wget: HTTP/1.1 400 Bad Request")
		read := func(_ context.Context, w replays.Window) ([]byte, error) {
			if w.Since.Equal(start) {
				return nil, refused
			}
			if w.Since.Before(reset) {
				w.Since = reset
			}
			return protojson.Marshal(&planetv1.GetReplayResponse{Since: timestamppb.New(w.Since), Until: timestamppb.New(w.Until)})
		}
		got, err := replaySlices(t.Context(), window, read)
		require.NoError(t, err)
		assert.Equal(t, reset, got.Window.Since)
		reset = start
		_, err = replaySlices(t.Context(), window, read)
		require.ErrorIs(t, err, refused)
	})
}

func TestAnInterruptedReplayNeverReturnsAPartialFile(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	start := time.Now().UTC()
	got, err := replaySlices(ctx, replays.Window{Since: start, Until: start.Add(72 * time.Hour)}, func(_ context.Context, w replays.Window) ([]byte, error) {
		cancel()
		return windowOf(w)
	})
	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, got.Document)
}

func TestHistoryJoinsDeltasAndHitsOnTheirOwnBoards(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now().UTC()
		at := func(hour int) *timestamppb.Timestamp {
			return timestamppb.New(start.Add(time.Duration(hour) * time.Hour))
		}
		first := &planetv1.BoardEra{Board: "earth-1", StartedAt: at(-10)}
		second := &planetv1.BoardEra{Board: "earth-2", StartedAt: at(48)}
		window := replays.Window{Since: start, Until: at(49).AsTime()}
		whole := func(hour int) *planetv1.MapFrame {
			return &planetv1.MapFrame{At: at(hour), Whole: &planetv1.WholeMap{Codes: []string{"", "fr"}}}
		}
		delta := func(hour int) *planetv1.MapFrame {
			return &planetv1.MapFrame{At: at(hour), Owners: []*planetv1.TileOwner{{Tile: 7, CountryId: "fr", SecondsIntoStep: 10}}}
		}
		read := func(_ context.Context, w replays.Window) ([]byte, error) {
			from, to := int(w.Since.Sub(start)/time.Hour), int(w.Until.Sub(start)/time.Hour)
			era := first
			if from >= 48 {
				era = second
			}
			part := &planetv1.MapHistory{
				Eras: []*planetv1.BoardEra{era}, Frames: []*planetv1.MapFrame{whole(from)},
				Hits: []*planetv1.TileHits{{Tile: 7, Hits: uint32(to - from)}},
			}
			for i := from + 1; i <= to; i++ {
				part.Frames = append(part.Frames, delta(i))
			}
			return protojson.Marshal(&planetv1.GetMapHistoryResponse{History: part})
		}
		got, err := historySlices(t.Context(), window, read)
		require.NoError(t, err)
		assert.Equal(t, 50, got.Frames)
		want := &planetv1.MapHistory{Eras: []*planetv1.BoardEra{first, second}, Hits: []*planetv1.TileHits{{Tile: 7, Hits: 48}, {Tile: 7, Era: 1, Hits: 1}}}
		for i := 0; i <= 49; i++ {
			if i == 0 || i == 48 {
				want.Frames = append(want.Frames, whole(i))
			} else {
				want.Frames = append(want.Frames, delta(i))
			}
		}
		var answer planetv1.GetMapHistoryResponse
		require.NoError(t, protojson.Unmarshal(got.Document, &answer))
		assert.True(t, proto.Equal(want, answer.History), "%v", answer.History)
	})
}
