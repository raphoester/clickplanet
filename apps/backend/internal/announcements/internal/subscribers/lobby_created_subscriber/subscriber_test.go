package lobby_created_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_lobby_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/lobby_created_subscriber"
)

var at = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

type recorded struct {
	in []announce_lobby_usecase.In
}

func (r *recorded) Execute(_ context.Context, in announce_lobby_usecase.In) error {
	r.in = append(r.in, in)
	return nil
}

func TestALobbyIsAnnouncedWithItsRegionAndBet(t *testing.T) {
	useCase := &recorded{}

	require.NoError(t, lobby_created_subscriber.New(useCase).Handle(t.Context(), &lobbiesv1.LobbyCreated{
		LobbyId: "0193b0f2-0000-7000-8000-000000000001", OrganiserAccountId: "00000000-0000-0000-0000-000000000001",
		CountryId: "fr", Board: "earth-2", ProvinceId: 173, Count: 300, CreatedAt: timestamppb.New(at),
	}))

	require.Len(t, useCase.in, 1)
	assert.Equal(t, "fr", useCase.in[0].Country)
	assert.Equal(t, uint32(173), useCase.in[0].Province)
	assert.Equal(t, uint32(300), useCase.in[0].Count)
	assert.Equal(t, at, useCase.in[0].At)
}

func TestALobbyWithNoOrganiserOrTimeIsRefused(t *testing.T) {
	useCase := &recorded{}
	subscriber := lobby_created_subscriber.New(useCase)

	require.Error(t, subscriber.Handle(t.Context(), &lobbiesv1.LobbyCreated{
		LobbyId: "0193b0f2-0000-7000-8000-000000000001", CreatedAt: timestamppb.New(at),
	}))
	require.Error(t, subscriber.Handle(t.Context(), &lobbiesv1.LobbyCreated{
		LobbyId: "0193b0f2-0000-7000-8000-000000000001", OrganiserAccountId: "00000000-0000-0000-0000-000000000001",
	}))
	assert.Empty(t, useCase.in)
}
