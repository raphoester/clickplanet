package move_tiles_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/move_tiles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	ada = moves.AccountID{15: 1}
)

const bavaria = "r-0000000001"

type mover struct{ moved map[moves.AccountID]string }

func (m *mover) Move(_ context.Context, account moves.AccountID, flag string) (int, error) {
	m.moved[account] = flag
	return 1240, nil
}

type fixture struct {
	store       *moves.MemoryStore
	mover       *mover
	allegiances *allegiances.MemoryStore
	told        *moves.RecordedTeller
	move        *move_tiles_usecase.UseCase
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	clock := cptime.NewFixedClock(now)
	f := fixture{
		store: moves.NewMemoryStore(), mover: &mover{moved: map[moves.AccountID]string{}},
		allegiances: allegiances.NewMemoryStore(), told: &moves.RecordedTeller{},
	}
	require.NoError(t, f.store.Change(t.Context(), ada, bavaria, func(offer moves.Offer) (moves.Offer, error) {
		return offer.Offered(ada, bavaria, now), nil
	}))
	require.NoError(t, f.allegiances.Change(t.Context(), allegiances.Account(ada.String()),
		func(allegiances.Allegiance) (allegiances.Allegiance, error) {
			return allegiances.Snapshot{Flag: "de", ChangedAt: now}.Restore(), nil
		}))
	book := allegiances.NewBook(f.allegiances, catalog.NewOpenCatalog(), func() allegiances.Lock { return false },
		allegiances.EveryFlagStands{}, clock, &allegiances.RecordedPledges{})
	world := moves.TestWorld{Held: map[moves.AccountID]int{ada: 1240}}
	f.move = move_tiles_usecase.New(world.Offers(f.store, clock), f.mover, book, f.told)
	return f
}

func TestAMoveTakesEveryTileToTheFlagAndPlaysForItAtOnce(t *testing.T) {
	f := newFixture(t)

	moved, err := f.move.Execute(t.Context(), move_tiles_usecase.In{Account: ada, Flag: bavaria})

	require.NoError(t, err)
	assert.Equal(t, 1240, moved)
	assert.Equal(t, bavaria, f.mover.moved[ada])
	assert.Equal(t, allegiances.Snapshot{Flag: bavaria}, f.allegiances.Kept(allegiances.Account(ada.String())),
		"no wait starts")
	assert.Equal(t, moves.Moved, f.store.Kept(ada, bavaria).State)
	assert.Equal(t, []moves.Told{{Account: ada}}, f.told.Told(), "every page closes the offer")
}

func TestAMoveIsMadeOnceAndOnlyToTheFlagOffered(t *testing.T) {
	f := newFixture(t)

	_, err := f.move.Execute(t.Context(), move_tiles_usecase.In{Account: ada, Flag: "r-0000000002"})
	require.ErrorIs(t, err, moves.ErrNoOffer)
	_, err = f.move.Execute(t.Context(), move_tiles_usecase.In{Account: ada, Flag: bavaria})
	require.NoError(t, err)
	_, err = f.move.Execute(t.Context(), move_tiles_usecase.In{Account: ada, Flag: bavaria})
	require.ErrorIs(t, err, moves.ErrNoOffer)
}
