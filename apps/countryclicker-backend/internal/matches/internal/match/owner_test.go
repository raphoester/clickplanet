package match_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func TestAStoppedCountdownNeverStartsTheMatch(t *testing.T) {
	m := newMatch(t, boardGround(t))

	require.NoError(t, m.Stop())
	moment := m.Tick(start.Add(time.Hour), seeded())

	assert.False(t, moment.Started)
	assert.True(t, m.Snapshot().Stopped)
}

func TestARestartRunsTheCountdownWholeFromNow(t *testing.T) {
	m := newMatch(t, boardGround(t))
	require.NoError(t, m.Stop())

	require.NoError(t, m.Restart(start.Add(5*time.Minute)))

	assert.False(t, m.Snapshot().Stopped)
	assert.Equal(t, start.Add(6*time.Minute), m.Snapshot().CountdownEnds)
	assert.False(t, m.Tick(start.Add(6*time.Minute-time.Second), seeded()).Started)
	assert.True(t, m.Tick(start.Add(6*time.Minute), seeded()).Started)
}

func TestStartNowWithNoBotNeedsTwoNations(t *testing.T) {
	m := newMatch(t, boardGround(t))

	require.ErrorIs(t, m.StartNow(0, start, seeded()), match.ErrFewNations)
	assert.Len(t, m.Snapshot().Nations, 1, "a refused start leaves the room as it was")

	require.NoError(t, m.Join(match.Player{Guest: "guest-2", Name: "Guest 2"}, "jp", start))
	require.NoError(t, m.StartNow(0, start, seeded()))

	snapshot := m.Snapshot()
	assert.Equal(t, match.Playing, snapshot.Phase)
	assert.Len(t, snapshot.Nations, 2)
	assert.Len(t, snapshot.Seats, 2)
	assert.Equal(t, start.Add(10*time.Minute), snapshot.EndsAt)
}

func TestStartNowDealsTheBotsToTheNationsWithTheFewestSeats(t *testing.T) {
	m := newMatch(t, boardGround(t))

	require.NoError(t, m.StartNow(2, start, seeded()))

	snapshot := m.Snapshot()
	require.Len(t, snapshot.Nations, 3, "two bots each make a nation against the guest")
	for nation, count := range []int{1, 1, 1} {
		seated := 0
		for _, seat := range snapshot.Seats {
			if seat.Nation == nation {
				seated++
			}
		}
		assert.Equal(t, count, seated)
	}
}

func TestStartNowRefusesMoreBotsThanFreeSeats(t *testing.T) {
	m := newMatch(t, boardGround(t))

	require.ErrorIs(t, m.StartNow(12, start, seeded()), match.ErrBots)
	require.ErrorIs(t, m.StartNow(-1, start, seeded()), match.ErrBots)
	require.NoError(t, m.StartNow(11, start, seeded()))
	assert.Len(t, m.Snapshot().Seats, 12)
}

func TestConfigureGivesTheNextMatchItsSettings(t *testing.T) {
	g := boardGround(t)
	m := newMatch(t, g)
	settings := rules.Settings{Length: 3 * time.Minute, Seats: 6, SeatsPerNation: 2, Bots: rules.Easy, Size: rules.Medium, KnockOut: rules.Blank}

	require.NoError(t, m.Configure(defaultRules().With(settings), g))
	moment := m.Tick(start.Add(time.Minute), seeded())

	require.True(t, moment.Started)
	snapshot := m.Snapshot()
	assert.Equal(t, settings, snapshot.Settings)
	assert.Len(t, snapshot.Seats, 6)
	assert.Len(t, snapshot.Nations, 3)
	assert.Equal(t, start.Add(4*time.Minute), snapshot.EndsAt)
}

func TestConfigureNeverDropsASeatedGuest(t *testing.T) {
	g := boardGround(t)
	m := newMatch(t, g)
	require.NoError(t, m.Join(match.Player{Guest: "guest-2", Name: "Guest 2"}, "fr", start))
	require.NoError(t, m.Join(match.Player{Guest: "guest-3", Name: "Guest 3"}, "jp", start))

	oneEach := defaultRules().With(rules.Settings{Length: 10 * time.Minute, Seats: 4, SeatsPerNation: 1, Bots: rules.Normal, Size: rules.Medium, KnockOut: rules.Blank})
	require.ErrorIs(t, m.Configure(oneEach, g), match.ErrUnseated, "two guests play for fr")

	m2 := newMatch(t, g)
	require.NoError(t, m2.Join(match.Player{Guest: "guest-2", Name: "Guest 2"}, "jp", start))
	require.NoError(t, m2.Join(match.Player{Guest: "guest-3", Name: "Guest 3"}, "br", start))
	twoNations := defaultRules().With(rules.Settings{Length: 10 * time.Minute, Seats: 4, SeatsPerNation: 2, Bots: rules.Normal, Size: rules.Medium, KnockOut: rules.Blank})
	require.ErrorIs(t, m2.Configure(twoNations, g), match.ErrUnseated, "three nations are seated")

	assert.Equal(t, defaultRules().Settings(), m.Snapshot().Settings, "a refused change leaves the rules")
}

func TestARestoredRoomKeepsItsStoppedCountdownAndSettings(t *testing.T) {
	g := boardGround(t)
	m := newMatch(t, g)
	require.NoError(t, m.Configure(defaultRules().With(rules.Settings{
		Length: 5 * time.Minute, Seats: 8, SeatsPerNation: 2, Bots: rules.Hard,
		Size: rules.Medium, KnockOut: rules.Blank,
	}), g))
	require.NoError(t, m.Stop())

	restored, err := m.Kept(start).Restore(g, start.Add(time.Hour))

	require.NoError(t, err)
	assert.True(t, restored.Snapshot().Stopped)
	assert.Equal(t, m.Snapshot().Settings, restored.Snapshot().Settings)
	assert.False(t, restored.Tick(start.Add(2*time.Hour), seeded()).Started)
}

func TestAMatchStartedWithFewerNationsRestores(t *testing.T) {
	g := boardGround(t)
	m := newMatch(t, g)
	require.NoError(t, m.StartNow(1, start, seeded()))

	restored, err := m.Kept(start).Restore(g, start)

	require.NoError(t, err)
	assert.Len(t, restored.Snapshot().Nations, 2)
}
