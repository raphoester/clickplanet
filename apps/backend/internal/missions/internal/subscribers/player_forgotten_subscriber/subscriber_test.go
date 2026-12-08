package player_forgotten_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/inmemory_mission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/forget_account_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/subscribers/player_forgotten_subscriber"
)

func TestADeletedAccountLeavesItsMissions(t *testing.T) {
	store := inmemory_mission_store.New()
	account, err := missions.AccountIDOf("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11")
	require.NoError(t, err)
	drawnAt := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	require.NoError(t, store.Keep(t.Context(), account, missions.DrawnSnapshot{
		Mission: missions.MissionSnapshot{ID: missions.MissionID{15: 1}, Order: missions.CatchBoxes{Goal: 3}}, Number: 1,
		DrawnAt: drawnAt, Progress: 1,
	}))

	err = player_forgotten_subscriber.New(forget_account_usecase.New(store)).Handle(t.Context(),
		&playerv1.PlayerForgotten{AccountId: account.String()})

	require.NoError(t, err)
	slate, err := store.Slate(t.Context(), account, missions.Since(drawnAt))
	require.NoError(t, err)
	assert.Empty(t, slate.Snapshot().Missions)
}

func TestAnEventWithNoAccountIsRefused(t *testing.T) {
	err := player_forgotten_subscriber.New(forget_account_usecase.New(inmemory_mission_store.New())).
		Handle(t.Context(), &playerv1.PlayerForgotten{})

	assert.ErrorIs(t, err, missions.ErrInvalidAccount)
}
