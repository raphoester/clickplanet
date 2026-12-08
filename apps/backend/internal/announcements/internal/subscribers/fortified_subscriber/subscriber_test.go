package fortified_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/fortified_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
)

var at = time.Date(2026, 10, 9, 12, 0, 0, 0, time.UTC)

func subscriber(poster *lines.RecordedPoster) fortified_subscriber.Subscriber {
	return fortified_subscriber.New(poster)
}

func TestAFortifyOfASizeableProvinceIsAnnouncedWithItsProvince(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster).Handle(t.Context(), &planetv1.Fortified{
		Country: "es", Ground: "fr", ProvinceId: 1031, LandmassId: 359, Tiles: 137, FortifiedAt: timestamppb.New(at),
	})

	require.NoError(t, err)
	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.Equal(t, lines.KindFortify, kept[0].Kind())
	assert.Equal(t, at, kept[0].At())
	assert.JSONEq(t, `{"country":"es","ground":"fr","province":1031,"landmass":359,"tiles":137}`, string(kept[0].Payload()),
		"the page names the province, or its landmass when it has no name of its own")
}

func TestAFortifyMadeBeforeProvincesIsAnnouncedWithItsLandmass(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster).Handle(t.Context(), &planetv1.Fortified{
		Country: "es", Ground: "fr", LandmassId: 359, Tiles: 137, FortifiedAt: timestamppb.New(at),
	})

	require.NoError(t, err)
	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.JSONEq(t, `{"country":"es","ground":"fr","landmass":359,"tiles":137}`, string(kept[0].Payload()))
}

func TestAFortifyOfASmallProvinceIsNotAnnounced(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := subscriber(poster).Handle(t.Context(), &planetv1.Fortified{
		Country: "bg", ProvinceId: 257, Tiles: 16, FortifiedAt: timestamppb.New(at),
	})

	require.NoError(t, err)
	assert.Empty(t, poster.Posted())
}

func TestAFortifyWithNoTimeIsRefused(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.Error(t, subscriber(poster).Handle(t.Context(), &planetv1.Fortified{Country: "es", Tiles: 137}))
	assert.Empty(t, poster.Posted())
}

func TestAFortifyIsAsNewsworthyOnABoardOfItsOwnAsTheGroundItCovers(t *testing.T) {
	for tiles, announced := range map[uint32]bool{0: false, 1: true} {
		poster := &lines.RecordedPoster{}

		err := subscriber(poster).Handle(t.Context(), &planetv1.Fortified{
			Country: "jp", ProvinceId: 12, Tiles: tiles, FortifiedAt: timestamppb.New(at), Board: cpboards.Fixture,
		})

		require.NoError(t, err)
		assert.Equal(t, announced, len(poster.Posted()) == 1, "%d tiles of the fixture: 50 of earth-1 are one", tiles)
	}

	poster := &lines.RecordedPoster{}
	require.NoError(t, subscriber(poster).Handle(t.Context(), &planetv1.Fortified{
		Country: "bg", ProvinceId: 257, Tiles: 49, FortifiedAt: timestamppb.New(at), Board: "earth-1",
	}))
	assert.Empty(t, poster.Posted(), "50 on earth-1, as before")
}
