package make_cast_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/casts"
	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/casts/usecases/make_cast_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var now = time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)

func account(t *testing.T, last string) casts.AccountID {
	t.Helper()
	id, err := casts.AccountIDOf("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a" + last)
	require.NoError(t, err)
	return id
}

func TestTheCastIsKeptAndItsTakesAnswerUnderNumbers(t *testing.T) {
	ada, bob := account(t, "01"), account(t, "02")
	ledger := casts.NewScriptedLedger(
		casts.Take{At: now.Add(-time.Hour), Tile: 7, Country: "fr", Previous: "de", Account: ada},
		casts.Take{At: now.Add(-time.Hour), Tile: 8, Country: "de", Previous: "fr", Account: bob},
		casts.Take{At: now.Add(-time.Hour), Tile: 9, Country: "fr", Previous: "it", Account: ada},
	)
	names := casts.NewScriptedNames(map[casts.AccountID]string{ada: "Ada"})
	store := casts.NewMemoryStore()

	var takes []casts.NumberedTake
	cast, numbers, err := make_cast_usecase.New(ledger, names, store, &casts.SequentialIDs{}, cptime.NewFixedClock(now)).
		Execute(t.Context(), now.Add(-12*time.Hour), time.Time{}, func(page []casts.NumberedTake) error {
			takes = append(takes, page...)
			return nil
		})
	require.NoError(t, err)

	assert.Equal(t, []casts.Number{1}, numbers)
	assert.Equal(t, []casts.Window{{Since: now.Add(-12 * time.Hour), Until: now}}, ledger.Asked)
	assert.Equal(t, [][]casts.AccountID{{ada, bob}}, names.Asked, "each account is asked once")
	assert.Equal(t, []casts.NumberedTake{
		{At: now.Add(-time.Hour), Tile: 7, Country: "fr", Previous: "de", Fighter: 1},
		{At: now.Add(-time.Hour), Tile: 9, Country: "fr", Previous: "it", Fighter: 1},
	}, takes, "bob keeps his name out of the clips")
	kept, err := store.Cast(t.Context(), cast.TakeSnapshot().ID)
	require.NoError(t, err)
	assert.Equal(t, cast.TakeSnapshot(), kept.TakeSnapshot())
}

func TestTheCastsTooOldToBePostedAreForgotten(t *testing.T) {
	store := casts.NewMemoryStore()
	old, _ := casts.NewRoster().Rank(casts.CastID{9}, now.Add(-73*time.Hour), casts.Window{})
	recent, _ := casts.NewRoster().Rank(casts.CastID{8}, now.Add(-time.Hour), casts.Window{})
	require.NoError(t, store.Keep(t.Context(), old))
	require.NoError(t, store.Keep(t.Context(), recent))

	_, _, err := make_cast_usecase.New(casts.NewScriptedLedger(), casts.NewScriptedNames(map[casts.AccountID]string{}), store, &casts.SequentialIDs{},
		cptime.NewFixedClock(now)).Execute(t.Context(), now.Add(-time.Hour), now, func([]casts.NumberedTake) error { return nil })
	require.NoError(t, err)

	_, err = store.Cast(t.Context(), casts.CastID{9})
	require.ErrorIs(t, err, casts.ErrNoCast)
	_, err = store.Cast(t.Context(), casts.CastID{8})
	require.NoError(t, err)
}

func TestAWindowTheLedgerCannotReadAsksNothing(t *testing.T) {
	ledger := casts.NewScriptedLedger()

	_, _, err := make_cast_usecase.New(ledger, casts.NewScriptedNames(map[casts.AccountID]string{}), casts.NewMemoryStore(), &casts.SequentialIDs{},
		cptime.NewFixedClock(now)).Execute(t.Context(), now.Add(-80*time.Hour), now, func([]casts.NumberedTake) error { return nil })

	require.ErrorIs(t, err, casts.ErrInvalidWindow)
	assert.Empty(t, ledger.Asked)
}

type pages [][]casts.Take

func (p pages) Takes(_ context.Context, _ casts.Window, visit func([]casts.Take) error) error {
	for _, page := range p {
		if err := visit(page); err != nil {
			return err
		}
	}
	return nil
}

func TestOneRankingCoversAllPagesAndOnlyShownNamesReceiveNumbers(t *testing.T) {
	ada, bob, hidden := account(t, "01"), account(t, "02"), account(t, "03")
	capture := func(who casts.AccountID) casts.Take {
		return casts.Take{Account: who, At: now.Add(-time.Hour), Tile: 7, Country: "fr", Previous: "de"}
	}
	ledger := pages{{capture(hidden), capture(ada)}, {capture(bob), capture(bob), capture(hidden)}, {capture(bob), capture(ada)}}
	names := casts.NewScriptedNames(map[casts.AccountID]string{ada: "Ada", bob: "Bob"})
	store := casts.NewMemoryStore()
	useCase := make_cast_usecase.New(ledger, names, store, &casts.SequentialIDs{}, cptime.NewFixedClock(now))
	var slots [][]casts.Number
	cast, numbers, err := useCase.Execute(t.Context(), now.Add(-2*time.Hour), now, func(batch []casts.NumberedTake) error {
		page := make([]casts.Number, 0, len(batch))
		for _, take := range batch {
			page = append(page, take.Fighter)
		}
		slots = append(slots, page)
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, [][]casts.Number{{1}, {2, 2}, {2, 1}}, slots)
	assert.Equal(t, []casts.Number{2, 1}, numbers)
	assert.Equal(t, [][]casts.AccountID{{hidden, ada}, {bob}}, names.Asked)
	kept, err := store.Cast(t.Context(), cast.TakeSnapshot().ID)
	require.NoError(t, err)
	accounts, err := kept.AccountsOf(numbers)
	require.NoError(t, err)
	assert.Equal(t, []casts.AccountID{ada, bob}, accounts)
}

func TestAStoppedCastStopsBeforeTheNextPage(t *testing.T) {
	ada := account(t, "01")
	take := casts.Take{Account: ada, Country: "fr", Previous: "de"}
	ledger := pages{{take}, {take}}
	useCase := make_cast_usecase.New(ledger, casts.NewScriptedNames(map[casts.AccountID]string{ada: "Ada"}), casts.NewMemoryStore(), &casts.SequentialIDs{}, cptime.NewFixedClock(now))
	stopped := errors.New("reader left")
	sent := 0
	_, _, err := useCase.Execute(t.Context(), now.Add(-time.Hour), now, func([]casts.NumberedTake) error {
		sent++
		return stopped
	})
	require.ErrorIs(t, err, stopped)
	assert.Equal(t, 1, sent)
}
