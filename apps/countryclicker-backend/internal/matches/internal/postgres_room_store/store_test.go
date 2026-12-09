package postgres_room_store_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/postgres_room_store"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg/cppgtest"
)

var server = &cppgtest.Server{}

func TestMain(m *testing.M) {
	server.Run(m)
}

func store(t *testing.T) postgres_room_store.Store {
	t.Helper()
	return postgres_room_store.New(server.OpenNewSchema(t, "matches", migrations.FS))
}

func playing() match.Kept {
	id := match.ID(uuid.New())
	return match.Kept{
		ID:    id,
		Room:  id,
		Board: "d100",
		Rules: rules.Rules{
			Seats: 4, SeatsPerNation: 2, Length: 10 * time.Minute, Countdown: time.Minute, RematchCountdown: 20 * time.Second,
			ClicksPerSec: 100, ClickBurst: 1000, EnemyClickCost: 1, Bots: rules.Hard, NearKm: 1500, CapitalsApart: 6, CapitalShields: 10,
			Loot: rules.TheLoot(), KnockOut: rules.ToTaker,
		},
		Phase:   match.Playing,
		Left:    7*time.Minute + 1500*time.Millisecond,
		Version: 3,
		Nations: []match.Nation{{Index: 0, Flag: "fr", Capital: 31}, {Index: 1, Flag: "de", Capital: 77}},
		Players: []match.KeptPlayer{{
			Seat: 0, Name: "Guest 4821", Nation: 0, Guest: uuid.NewString(), Takes: 2, Clicks: 6.5,
			Charges: match.Charges{Spreads: 3, Enclosures: 1, Viruses: 1, Bombs: 1, Shields: 4, Refills: 1},
		}},
		Bots: []match.KeptBot{
			{
				Seat: 1, Name: "Bot 1", Nation: 0, Takes: 0, Wait: 250 * time.Millisecond, Clicks: 7.25,
				Charges: match.Charges{Bombs: 1, Shields: 2, Refills: 1},
			},
			{Seat: 2, Name: "Bot 2", Nation: 1, Takes: 1, Wait: time.Second},
			{Seat: 3, Name: "Bot 3", Nation: 1, Takes: 0, Wait: 0},
		},
		Holds:   []match.Hold{{Tile: 30, Seat: 0}, {Tile: 32, Seat: 0}, {Tile: 78, Seat: 2}},
		Shields: []match.Strike{{Tile: 30, Shields: 3}, {Tile: 31, Shields: 7}, {Tile: 77, Shields: 10}},
		Boxes:   []ground.Tile{40, 90},
		Viruses: []match.KeptVirus{
			{Seat: 0, Tiles: []ground.Tile{30, 32}, Infections: 3, Wait: 4 * time.Second},
			{Seat: 2, Tiles: []ground.Tile{78}, Infections: 1, Wait: 9 * time.Second},
		},
	}
}

func TestAKeptRoomReadsBackAsItWasKept(t *testing.T) {
	s := store(t)
	kept := playing()
	id := match.ID(uuid.New())
	waiting := match.Kept{
		ID: id, Room: id, Board: "d100", Rules: kept.Rules, Phase: match.Countdown, Left: 42 * time.Second,
		Nations: []match.Nation{{Index: 0, Flag: "it", Capital: 12}},
		Players: []match.KeptPlayer{{Seat: 0, Name: "Guest 1", Nation: 0, Guest: uuid.NewString(), Clicks: 8}},
	}

	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{kept, waiting}}))
	read, err := s.Kept(t.Context())

	require.NoError(t, err)
	assert.ElementsMatch(t, []match.Kept{kept, waiting}, read)
}

func TestAVirusWhoseTilesWereAllRetakenReadsBackWithNone(t *testing.T) {
	for name, viruses := range map[string][]match.KeptVirus{
		"alone": {{Seat: 0, Infections: 3, Wait: 4 * time.Second}},
		"beside one that infects": {
			{Seat: 0, Infections: 3, Wait: 4 * time.Second},
			{Seat: 2, Tiles: []ground.Tile{78}, Infections: 1, Wait: 9 * time.Second},
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := store(t)
			kept := playing()
			kept.Viruses = viruses

			require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{kept}}))
			read, err := s.Kept(t.Context())

			require.NoError(t, err)
			assert.Equal(t, []match.Kept{kept}, read)
		})
	}
}

func TestAKeepAddsItsTilesToTheOnesBefore(t *testing.T) {
	s := store(t)
	kept := playing()
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{kept}}))

	next := kept
	next.Left = time.Minute
	next.Version = 5
	next.Players = []match.KeptPlayer{{
		Seat: 0, Name: "Guest 4821", Nation: 0, Guest: kept.Players[0].Guest, Takes: 3, Clicks: 2,
	}}
	next.Holds = []match.Hold{{Tile: 32, Seat: 2}, {Tile: 33, Seat: 0}}
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{next}}))
	read, err := s.Kept(t.Context())

	require.NoError(t, err)
	want := next
	want.Holds = []match.Hold{{Tile: 30, Seat: 0}, {Tile: 32, Seat: 2}, {Tile: 33, Seat: 0}, {Tile: 78, Seat: 2}}
	assert.Equal(t, []match.Kept{want}, read)
}

func TestATileABombBlankedReadsBackClearedOverItsTake(t *testing.T) {
	s := store(t)
	kept := playing()
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{kept}}))

	next := kept
	next.Version = 4
	next.Holds = nil
	next.Cleared = []ground.Tile{30, 31}
	next.Shields = []match.Strike{{Tile: 77, Shields: 10}}
	next.Players = []match.KeptPlayer{{
		Seat: 0, Name: "Guest 4821", Nation: 0, Guest: kept.Players[0].Guest, Takes: 2, Clicks: 8,
	}}
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{next}}))
	read, err := s.Kept(t.Context())

	require.NoError(t, err)
	want := next
	want.Holds = []match.Hold{{Tile: 32, Seat: 0}, {Tile: 78, Seat: 2}}
	assert.Equal(t, []match.Kept{want}, read)
}

func TestAResultAndTheRematchLobbyThatFollowsItReadBackInOneRoom(t *testing.T) {
	s := store(t)
	ended := playing()
	ended.Phase, ended.Left, ended.Reason = match.Ended, 0, match.LastStanding
	lobby := match.Kept{
		ID: match.ID(uuid.New()), Room: ended.Room, Board: "d100", Rules: ended.Rules, Phase: match.Countdown,
		Left:    12 * time.Second,
		Nations: []match.Nation{{Index: 0, Flag: "fr", Capital: 31}},
		Players: []match.KeptPlayer{{Seat: 0, Name: "Ada", Nation: 0, Guest: ended.Players[0].Guest, Clicks: 8}},
	}
	lobby.Rules.Countdown = lobby.Rules.RematchCountdown

	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{ended, lobby}}))
	read, err := s.Kept(t.Context())

	require.NoError(t, err)
	assert.ElementsMatch(t, []match.Kept{ended, lobby}, read)
}

func TestAMatchGoneIsNoLongerKept(t *testing.T) {
	s := store(t)
	ended, still := playing(), playing()
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{ended, still}}))

	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Gone: []match.ID{ended.ID}}))
	read, err := s.Kept(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []match.Kept{still}, read)
}

func TestALobbysSeatsAreKeptAsTheyAreNow(t *testing.T) {
	s := store(t)
	first, second := uuid.NewString(), uuid.NewString()
	id := match.ID(uuid.New())
	lobby := match.Kept{
		ID: id, Room: id, Board: "d100", Rules: playing().Rules, Phase: match.Countdown, Left: 42 * time.Second,
		Nations: []match.Nation{{Index: 0, Flag: "it", Capital: 12}, {Index: 1, Flag: "jp", Capital: 90}},
		Players: []match.KeptPlayer{
			{Seat: 0, Name: "Guest 1", Nation: 0, Guest: first, Clicks: 8},
			{Seat: 1, Name: "Guest 2", Nation: 1, Guest: second, Clicks: 8},
		},
	}
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{lobby}}))

	next := lobby
	next.Left = 30 * time.Second
	next.Nations = []match.Nation{{Index: 0, Flag: "jp", Capital: 90}}
	next.Players = []match.KeptPlayer{{Seat: 0, Name: "Guest 2", Nation: 0, Guest: second, Clicks: 8}}
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{next}}))
	read, err := s.Kept(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []match.Kept{next}, read)
}

func TestARoomsGuestsReadBackInTheirOrderAndGoWithTheRoom(t *testing.T) {
	s := store(t)
	kept := playing()
	first, kicked, last := uuid.NewString(), uuid.NewString(), uuid.NewString()
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{
		Kept: []match.Kept{kept},
		Guests: map[match.ID][]rooms.Guest{
			kept.Room: {{Guest: last}, {Guest: first}},
		},
	}))
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{
		Guests: map[match.ID][]rooms.Guest{
			kept.Room: {{Guest: first}, {Guest: kicked, Kicked: true}, {Guest: last}},
		},
	}))

	read, err := s.Guests(t.Context())
	require.NoError(t, err)
	assert.Equal(t, map[match.ID][]rooms.Guest{
		kept.Room: {{Guest: first}, {Guest: kicked, Kicked: true}, {Guest: last}},
	}, read, "written whole")

	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Gone: []match.ID{kept.ID}}))
	read, err = s.Guests(t.Context())
	require.NoError(t, err)
	assert.Empty(t, read)
}

func TestALobbyKeepsItsOwnersSettingsAndItsStoppedCountdown(t *testing.T) {
	s := store(t)
	id := match.ID(uuid.New())
	lobby := match.Kept{
		ID: id, Room: id, Board: "d120", Rules: playing().Rules, Phase: match.Countdown, Left: 42 * time.Second,
		Nations: []match.Nation{{Index: 0, Flag: "it", Capital: 12}},
		Players: []match.KeptPlayer{{Seat: 0, Name: "Guest 1", Nation: 0, Guest: uuid.NewString(), Clicks: 8}},
	}
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{lobby}}))

	lobby.Stopped = true
	lobby.Rules = lobby.Rules.With(rules.Settings{
		Length: 3 * time.Minute, Seats: 6, SeatsPerNation: 3, Bots: rules.Easy, KnockOut: rules.Blank,
	})
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{lobby}}))
	read, err := s.Kept(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []match.Kept{lobby}, read)
}

func TestALobbyMovedToAnotherMapReadsBackOnItsNewBoard(t *testing.T) {
	s := store(t)
	id := match.ID(uuid.New())
	lobby := match.Kept{
		ID: id, Room: id, Board: "d100", Rules: playing().Rules, Phase: match.Countdown, Left: 42 * time.Second,
		Nations: []match.Nation{{Index: 0, Flag: "it", Capital: 12}},
		Shields: []match.Strike{{Tile: 12, Shields: 32}},
		Players: []match.KeptPlayer{{Seat: 0, Name: "Guest 1", Nation: 0, Guest: uuid.NewString(), Clicks: 8}},
	}
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{lobby}}))

	lobby.Board = "d150"
	lobby.Rules = lobby.Rules.OnBoard(14)
	lobby.Nations = []match.Nation{{Index: 0, Flag: "it", Capital: 5}}
	lobby.Shields = []match.Strike{{Tile: 5, Shields: 14}}
	require.NoError(t, s.Keep(t.Context(), rooms.Batch{Kept: []match.Kept{lobby}}))
	read, err := s.Kept(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []match.Kept{lobby}, read)
}
