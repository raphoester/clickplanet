package clash_opened_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/clash_opened_subscriber"
)

var at = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

type recorded struct {
	in []announce_clash_usecase.In
}

func (r *recorded) Execute(_ context.Context, in announce_clash_usecase.In) error {
	r.in = append(r.in, in)
	return nil
}

func TestAClashIsAnnouncedWithItsRegionAndBet(t *testing.T) {
	useCase := &recorded{}

	require.NoError(t, clash_opened_subscriber.New(useCase).Handle(t.Context(), &clashesv1.ClashOpened{
		ClashId: "0193b0f2-0000-7000-8000-000000000001", OrganiserAccountId: "00000000-0000-0000-0000-000000000001",
		CountryId: "fr", Board: "earth-2", ProvinceId: 173, Count: 300, CreatedAt: timestamppb.New(at),
	}))

	require.Len(t, useCase.in, 1)
	assert.Equal(t, "fr", useCase.in[0].Country)
	assert.Equal(t, uint32(173), useCase.in[0].Province)
	assert.Equal(t, uint32(300), useCase.in[0].Count)
	assert.Equal(t, at, useCase.in[0].At)
}

func TestAClashWithNoOrganiserOrTimeIsRefused(t *testing.T) {
	useCase := &recorded{}
	subscriber := clash_opened_subscriber.New(useCase)

	require.Error(t, subscriber.Handle(t.Context(), &clashesv1.ClashOpened{
		ClashId: "0193b0f2-0000-7000-8000-000000000001", CreatedAt: timestamppb.New(at),
	}))
	require.Error(t, subscriber.Handle(t.Context(), &clashesv1.ClashOpened{
		ClashId: "0193b0f2-0000-7000-8000-000000000001", OrganiserAccountId: "00000000-0000-0000-0000-000000000001",
	}))
	assert.Empty(t, useCase.in)
}
