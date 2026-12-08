package offer_move_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/offer_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	ada = moves.AccountID{15: 1}
)

func TestAHolderIsOfferedAMoveOncePerFlagAndItsPagesAreTold(t *testing.T) {
	store, told := moves.NewMemoryStore(), &moves.RecordedTeller{}
	world := moves.TestWorld{Held: map[moves.AccountID]int{ada: 1240}}
	offer := offer_move_usecase.New(store, world.Offers(store, cptime.NewFixedClock(now)), told)

	require.NoError(t, offer.Execute(t.Context(), offer_move_usecase.In{Account: ada, Flag: "r-0000000001", At: now}))
	require.NoError(t, offer.Execute(t.Context(), offer_move_usecase.In{Account: ada, Flag: "r-0000000002", At: now.Add(time.Minute)}))

	assert.Equal(t, moves.Waiting, store.Kept(ada, "r-0000000001").State)
	assert.Equal(t, moves.Waiting, store.Kept(ada, "r-0000000002").State)
	assert.Equal(t, []moves.Told{{Account: ada, Flag: "r-0000000001", Tiles: 1240}}, told.Told(),
		"the second waits behind the first")
}

func TestAHolderWithNoTileIsOfferedNothing(t *testing.T) {
	store, told := moves.NewMemoryStore(), &moves.RecordedTeller{}
	offer := offer_move_usecase.New(store, moves.TestWorld{}.Offers(store, cptime.NewFixedClock(now)), told)

	require.NoError(t, offer.Execute(t.Context(), offer_move_usecase.In{Account: ada, Flag: "r-0000000001", At: now}))

	assert.Equal(t, moves.Empty, store.Kept(ada, "r-0000000001").State)
	assert.Empty(t, told.Told())
}
