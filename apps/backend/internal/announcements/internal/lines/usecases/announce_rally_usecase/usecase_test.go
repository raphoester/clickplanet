package announce_rally_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_rally_usecase"
)

var (
	at        = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	professor = lines.AccountID{15: 1}
)

type fakeNames struct{ err error }

func (f fakeNames) Name(context.Context, lines.AccountID) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "le professeur", nil
}

func in() announce_rally_usecase.In {
	return announce_rally_usecase.In{
		Rally: "00000000-0000-7000-8000-000000000001", Account: professor, Country: "fr", Ground: "fr", Landmass: 7, At: at,
	}
}

func TestARallyIsToldInTheFlagsRoomUnderTheCallersName(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, announce_rally_usecase.New(fakeNames{}, poster).Execute(t.Context(), in()))

	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.Equal(t, lines.KindRally, kept[0].Kind())
	assert.Equal(t, "fr", kept[0].FlagRoom())
	assert.Equal(t, at, kept[0].At())
	assert.JSONEq(t, `{"name":"le professeur","country":"fr","ground":"fr","landmass":7}`, string(kept[0].Payload()))
}

func TestARallyNobodyCanNameIsNotTold(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := announce_rally_usecase.New(fakeNames{err: errors.New("player down")}, poster).
		Execute(t.Context(), in())

	require.Error(t, err, "the bus tries it again")
	assert.Empty(t, poster.Posted())
}
