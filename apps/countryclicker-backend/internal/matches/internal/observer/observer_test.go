package observer_test

import (
	"bytes"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/observer"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpprom"
)

func TestWhatARoomTellsIsLoggedAndCounted(t *testing.T) {
	var logs bytes.Buffer
	registry := cpprom.NewRegistry()
	o := observer.New(slog.New(slog.NewTextHandler(&logs, nil)), registry)
	room, rematch := match.ID(uuid.New()), match.ID(uuid.New())

	o.OnOpened(rooms.Opening{Room: room, Guest: "guest-1", Board: "d100", Size: rules.Medium})
	o.OnStarted(rooms.Start{Room: room, Match: room, Board: "d100", Humans: 1, Bots: 3})
	o.OnEnded(rooms.End{Room: room, Match: room, Reason: match.LastStanding, Played: 90 * time.Second, Humans: 1})
	o.OnStarted(rooms.Start{Room: room, Match: rematch, Board: "d100", Humans: 2, Bots: 2, Rematch: true})
	o.OnEnded(rooms.End{Room: room, Match: rematch, Reason: match.TimeUp, Played: 10 * time.Minute, Humans: 2})
	o.OnClosed(room)
	o.OnCut(3, 512)

	for _, line := range []string{
		`msg="room opened" room=` + room.String() + ` guest=guest-1 board=d100 size=medium`,
		`msg="match started" room=` + room.String() + ` match=` + room.String() + ` board=d100 humans=1 bots=3 rematch=false`,
		`msg="match ended" room=` + room.String() + ` match=` + room.String() + ` reason=last_standing played=1m30s humans=1`,
		`msg="match started" room=` + room.String() + ` match=` + rematch.String() + ` board=d100 humans=2 bots=2 rematch=true`,
		`msg="match ended" room=` + room.String() + ` match=` + rematch.String() + ` reason=time_up played=10m0s humans=2`,
		`msg="room closed" room=` + room.String(),
		`level=WARN msg="cut off match listeners that fell behind" listeners=3 backlog=512`,
	} {
		assert.Contains(t, logs.String(), line)
	}
	for _, series := range []struct {
		name   string
		labels map[string]string
		want   float64
	}{
		{"rooms_opened_total", map[string]string{}, 1},
		{"rooms_closed_total", map[string]string{}, 1},
		{"matches_started_total", map[string]string{"kind": "first"}, 1},
		{"matches_started_total", map[string]string{"kind": "rematch"}, 1},
		{"matches_ended_total", map[string]string{"reason": "last_standing"}, 1},
		{"matches_ended_total", map[string]string{"reason": "time_up"}, 1},
		{"room_listeners_cut_total", map[string]string{}, 3},
	} {
		got, found := cpprom.Read(registry, series.name, series.labels)
		require.True(t, found, "%s %v", series.name, series.labels)
		assert.InDelta(t, series.want, got, 0, "%s %v", series.name, series.labels)
	}
}

type census rooms.Census

func (c census) Census() rooms.Census {
	return rooms.Census(c)
}

func TestTheRoomsAreCountedAtEachScrape(t *testing.T) {
	registry := cpprom.NewRegistry()

	observer.CountRooms(census{Countdown: 2, Playing: 3, Ended: 1, Listeners: 7}, registry)

	for phase, want := range map[string]float64{"countdown": 2, "playing": 3, "ended": 1} {
		got, found := cpprom.Read(registry, "rooms", map[string]string{"phase": phase})
		require.True(t, found, phase)
		assert.InDelta(t, want, got, 0, phase)
	}
	listeners, found := cpprom.Read(registry, "room_listeners", map[string]string{})
	require.True(t, found)
	assert.InDelta(t, 7, listeners, 0)
}
