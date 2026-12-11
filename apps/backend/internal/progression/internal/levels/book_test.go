package levels_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/inmemory_level_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type told struct {
	account accounts.AccountID
	kinds   []levels.Kind
	at      time.Time
}

type raise struct {
	account  accounts.AccountID
	level    levels.Level
	unlocked []levels.Kind
	at       time.Time
}

type events struct {
	outbox *cpatomic.FakeOutbox
	told   []told
	raised []raise
}

func (e *events) RecordRaise(ctx context.Context, account accounts.AccountID, level levels.Level, unlocked []levels.Kind, at time.Time) error {
	if err := e.outbox.Record(ctx); err != nil {
		return err //nolint:wrapcheck // the test reads it.
	}
	e.raised = append(e.raised, raise{account: account, level: level, unlocked: unlocked, at: at})
	return nil
}

func (e *events) RecordUnlocks(ctx context.Context, account accounts.AccountID, kinds []levels.Kind, at time.Time) error {
	if err := e.outbox.Record(ctx); err != nil {
		return err //nolint:wrapcheck // the test reads it.
	}
	e.told = append(e.told, told{account: account, kinds: kinds, at: at})
	return nil
}

var (
	ada    = accounts.AccountID{15: 1}
	monday = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
)

func setUpBook() (levels.Book, *inmemory_level_store.Store, *events) {
	store, recorded := inmemory_level_store.New(), &events{outbox: &cpatomic.FakeOutbox{}}
	return levels.NewBook(cpatomic.FakeTransactioner{}, store, recorded), store, recorded
}

func TestARaiseRecordsEveryKindItsLevelUnlocksInItsTransaction(t *testing.T) {
	book, _, events := setUpBook()

	previous, err := book.Raise(t.Context(), ada, 5, monday)
	require.NoError(t, err)

	assert.Equal(t, levels.Level(0), previous)
	assert.Equal(t, []told{{
		account: ada, kinds: []levels.Kind{"spread_clicks", "shields", "enclose_clicks"}, at: monday,
	}}, events.told)
}

func TestARaiseThatUnlocksNothingNewStillTellsTheWholeList(t *testing.T) {
	book, _, events := setUpBook()

	_, err := book.Raise(t.Context(), ada, 3, monday)
	require.NoError(t, err)
	_, err = book.Raise(t.Context(), ada, 4, monday.Add(time.Minute))
	require.NoError(t, err)

	require.Len(t, events.told, 2)
	assert.Equal(t, []levels.Kind{"spread_clicks", "shields"}, events.told[1].kinds)
}

func TestARaiseAnotherWriteBeatTellsNothing(t *testing.T) {
	book, store, events := setUpBook()
	require.NoError(t, store.RaiseAll(t.Context(), levels.ByAccount{ada: 6}, monday))

	previous, err := book.Raise(t.Context(), ada, 5, monday)
	require.NoError(t, err)

	assert.Equal(t, levels.Level(6), previous)
	assert.Empty(t, events.told)
	assert.Empty(t, events.raised, "a fact told twice raises once, and pays once")
}

func TestARaiseRecordsOneRaiseWithWhatTheLevelUnlocks(t *testing.T) {
	book, _, events := setUpBook()

	_, err := book.Raise(t.Context(), ada, 5, monday)
	require.NoError(t, err)

	assert.Equal(t, []raise{{
		account: ada, level: 5, unlocked: []levels.Kind{"spread_clicks", "shields", "enclose_clicks"}, at: monday,
	}}, events.raised)
}

func TestAJumpOfSeveralLevelsIsOneLevelUp(t *testing.T) {
	book, store, events := setUpBook()
	require.NoError(t, store.RaiseAll(t.Context(), levels.ByAccount{ada: 1}, monday))

	_, err := book.Raise(t.Context(), ada, 9, monday)
	require.NoError(t, err)

	require.Len(t, events.raised, 1)
	assert.Equal(t, levels.Level(9), events.raised[0].level)
}

func TestReachingLevelOneIsNoLevelUp(t *testing.T) {
	book, _, events := setUpBook()

	_, err := book.Raise(t.Context(), ada, 1, monday)
	require.NoError(t, err)

	assert.Len(t, events.told, 1, "its unlocks are told all the same")
	assert.Empty(t, events.raised)
}
