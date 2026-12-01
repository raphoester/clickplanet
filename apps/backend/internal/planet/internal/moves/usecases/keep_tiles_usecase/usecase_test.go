package keep_tiles_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/keep_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	ada = moves.AccountID{15: 1}
)

const bavaria = "r-0000000001"

func TestKeepingTheTilesFreesTheAccountToChangeItsFlagOnce(t *testing.T) {
	clock := cptime.NewFixedClock(now)
	store, kept, told := moves.NewMemoryStore(), allegiances.NewMemoryStore(), &moves.RecordedTeller{}
	require.NoError(t, store.Change(t.Context(), ada, bavaria, func(offer moves.Offer) (moves.Offer, error) {
		return offer.Offered(ada, bavaria, now), nil
	}))
	require.NoError(t, kept.Change(t.Context(), allegiances.Account(ada.String()),
		func(allegiances.Allegiance) (allegiances.Allegiance, error) {
			return allegiances.Snapshot{Flag: "de", ChangedAt: now}.Restore(), nil
		}))
	book := allegiances.NewBook(kept, catalog.NewOpenCatalog(), func() allegiances.Lock { return false },
		allegiances.EveryFlagStands{}, clock, &allegiances.RecordedPledges{})
	world := moves.TestWorld{Held: map[moves.AccountID]int{ada: 1240}}
	keep := keep_tiles_usecase.New(world.Offers(store, clock), book, told)

	require.NoError(t, keep.Execute(t.Context(), keep_tiles_usecase.In{Account: ada, Flag: bavaria}))

	assert.Equal(t, allegiances.Snapshot{Flag: "de"}, kept.Kept(allegiances.Account(ada.String())))
	assert.Equal(t, moves.Kept, store.Kept(ada, bavaria).State)
	assert.Equal(t, []moves.Told{{Account: ada}}, told.Told())
	require.ErrorIs(t, keep.Execute(t.Context(), keep_tiles_usecase.In{Account: ada, Flag: bavaria}), moves.ErrNoOffer)
}
