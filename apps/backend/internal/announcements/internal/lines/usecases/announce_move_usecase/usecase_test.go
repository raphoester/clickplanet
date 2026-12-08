package announce_move_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_move_usecase"
)

var at = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

type names struct{}

func (names) Name(context.Context, lines.AccountID) (string, error) {
	return "Raph", nil
}

func TestAMoveIsToldInTheWorldOnceUnderThePlayersName(t *testing.T) {
	poster := &lines.RecordedPoster{}
	announce := announce_move_usecase.New(names{}, poster)
	in := announce_move_usecase.In{Position: 42, Account: lines.AccountID{15: 1}, Country: "r-0000000001", Tiles: 1240, At: at}

	require.NoError(t, announce.Execute(t.Context(), in))
	require.NoError(t, announce.Execute(t.Context(), in))

	kept := poster.Shown()
	require.Len(t, kept, 1, "a fact told twice is announced once")
	assert.Equal(t, lines.KindMove, kept[0].Kind())
	assert.Empty(t, kept[0].FlagRoom())
	assert.JSONEq(t, `{"name":"Raph","country":"r-0000000001","tiles":1240}`, string(kept[0].Payload()))
}
