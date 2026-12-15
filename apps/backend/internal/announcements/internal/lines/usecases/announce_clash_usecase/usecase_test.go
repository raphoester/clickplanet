package announce_clash_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_clash_usecase"
)

var at = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

type names struct{}

func (names) Name(context.Context, lines.AccountID) (string, error) {
	return "Raph", nil
}

func TestAClashIsToldInTheWorldOnceUnderItsOrganisersName(t *testing.T) {
	poster := &lines.RecordedPoster{}
	announce := announce_clash_usecase.New(names{}, poster)
	in := announce_clash_usecase.In{
		Clash: "0193b0f2-0000-7000-8000-000000000001", Organiser: lines.AccountID{15: 1}, Country: "fr",
		Board: "earth-2", Province: 173, Count: 300, At: at,
	}

	require.NoError(t, announce.Execute(t.Context(), in))
	require.NoError(t, announce.Execute(t.Context(), in))

	kept := poster.Shown()
	require.Len(t, kept, 1, "a fact told twice is announced once")
	assert.Equal(t, lines.KindClashOpened, kept[0].Kind())
	assert.Empty(t, kept[0].FlagRoom())
	assert.JSONEq(t, `{"clash":"0193b0f2-0000-7000-8000-000000000001","name":"Raph","country":"fr","board":"earth-2",
		"province":173,"count":300}`, string(kept[0].Payload()))
}
