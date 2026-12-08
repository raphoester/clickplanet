package moves_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	ada = moves.AccountID{15: 1}
)

const bavaria = "r-0000000001"

type playable map[string]bool

func (p playable) Playable(_ context.Context, flag string) (bool, error) { return p[flag], nil }

type stage clicks.Stage

func (s stage) Stage() clicks.Stage { return clicks.Stage(s) }

type held map[moves.AccountID]int

func (h held) HeldBy(account moves.AccountID) int { return h[account] }

type world struct {
	store    *moves.MemoryStore
	locked   bool
	stage    stage
	flags    playable
	holdings held
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{
		store: moves.NewMemoryStore(), stage: stage(clicks.WorldStage), flags: playable{bavaria: true},
		holdings: held{ada: 1240},
	}
	require.NoError(t, w.store.Change(t.Context(), ada, bavaria, func(offer moves.Offer) (moves.Offer, error) {
		return offer.Offered(ada, bavaria, now), nil
	}))
	return w
}

func (w *world) offers() moves.Offers {
	return moves.NewOffers(w.store, w.flags, func() bool { return w.locked }, w.stage, w.holdings, cptime.NewFixedClock(now))
}

func TestAnOfferWaitsWithTheTilesTheAccountHoldsNow(t *testing.T) {
	offer, tiles, err := newWorld(t).offers().Pending(t.Context(), ada)

	require.NoError(t, err)
	assert.True(t, offer.Of(bavaria))
	assert.Equal(t, 1240, tiles)
}

func TestAnOfferWaitsForTheLockToLiftTheWorldToPlayAndItsFlagToOpen(t *testing.T) {
	locked := newWorld(t)
	locked.locked = true
	arena := newWorld(t)
	arena.stage = stage(clicks.MapID("battle").On(clicks.TestBoard))
	closed := newWorld(t)
	closed.flags = playable{}

	for name, w := range map[string]*world{"locked": locked, "arena": arena, "closed": closed} {
		_, _, err := w.offers().Pending(t.Context(), ada)
		require.ErrorIs(t, err, moves.ErrNoOffer, name)
		assert.Equal(t, moves.Waiting, w.store.Kept(ada, bavaria).State, "%s: it still waits", name)
	}
}

func TestTheOfferOfAnAccountThatHoldsNoTileIsOverWithNothingToMove(t *testing.T) {
	w := newWorld(t)
	w.holdings = held{}

	_, _, err := w.offers().Pending(t.Context(), ada)

	require.ErrorIs(t, err, moves.ErrNoOffer)
	assert.Equal(t, moves.Snapshot{Account: ada, Flag: bavaria, State: moves.Empty, DecidedAt: now}, w.store.Kept(ada, bavaria))
}

func TestAnOfferIsAnsweredOnce(t *testing.T) {
	offer := moves.Offer{}.Offered(ada, bavaria, now)
	moved, err := offer.MovedAt(now)
	require.NoError(t, err)

	_, err = moved.KeptAt(now)
	require.ErrorIs(t, err, moves.ErrAnswered)
	_, err = moves.Offer{}.MovedAt(now)
	require.ErrorIs(t, err, moves.ErrNoOffer)
	assert.Equal(t, moved, moved.Offered(ada, bavaria, now.Add(time.Hour)), "never offered twice")
}

type plays struct{ err error }

func (p plays) Played(_ context.Context, _ clicks.Payer, asked string) (string, error) {
	return asked, p.err
}

func TestTheBlockRefusesEveryWriteOfAnAccountWhoseOfferWaits(t *testing.T) {
	other := errors.New("another flag")
	block := moves.NewBlock(newWorld(t).offers(), plays{err: other})

	var refusal moves.Refusal
	_, err := block.Played(t.Context(), clicks.Payer{Account: ada.String(), Linked: true}, "fr")
	require.ErrorAs(t, err, &refusal)
	assert.Equal(t, moves.Refusal{Flag: bavaria}, refusal)
	require.ErrorIs(t, block.Refusal(t.Context(), clicks.Payer{Account: ada.String(), Linked: true}), moves.ErrWaits)

	_, err = block.Played(t.Context(), clicks.Payer{Account: moves.AccountID{15: 2}.String(), Linked: true}, "fr")
	require.ErrorIs(t, err, other, "with none, the allegiance decides")
	require.NoError(t, block.Refusal(t.Context(), clicks.Payer{Account: ada.String()}), "a guest's token is never a holder's")
}
