package allegiance_click_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/allegiance_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const alice = "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f"

type countingClicks struct {
	seen []click_usecase.In
}

func (c *countingClicks) Execute(_ context.Context, in click_usecase.In) (click_usecase.Out, error) {
	c.seen = append(c.seen, in)
	return click_usecase.Out{}, nil
}

func setup(t *testing.T) (*allegiance_click.UseCase, *countingClicks, allegiances.Book, *cptime.FixedClock) {
	t.Helper()

	useCase, inner, book, clock, _ := setupOn(t)
	return useCase, inner, book, clock
}

func setupOn(t *testing.T) (*allegiance_click.UseCase, *countingClicks, allegiances.Book, *cptime.FixedClock, *allegiances.MemoryStore) {
	t.Helper()

	clock := cptime.NewFixedClock(time.Date(2026, 10, 17, 12, 0, 0, 0, time.UTC))
	inner := &countingClicks{}
	store := allegiances.NewMemoryStore()
	book := allegiances.NewBook(store, catalog.NewOpenCatalog(), func() allegiances.Lock { return false },
		allegiances.EveryFlagStands{}, clock, &allegiances.RecordedPledges{})

	return allegiance_click.New(inner, book), inner, book, clock, store
}

func played(t *testing.T) context.Context {
	t.Helper()

	return cpctx.AddAccountToContext(t.Context(), alice)
}

func clickFor(t *testing.T, useCase *allegiance_click.UseCase, flag string) error {
	t.Helper()

	_, err := useCase.Execute(played(t), click_usecase.In{TileID: 7, CountryID: flag})
	return err
}

func TestAClickForTheFlagHeldReachesTheMap(t *testing.T) {
	useCase, inner, book, _ := setup(t)
	require.NoError(t, book.Pledge(played(t), clicks.PayerOf(played(t)), "fr"))

	require.NoError(t, clickFor(t, useCase, "fr"))
	require.NoError(t, clickFor(t, useCase, "fr"))

	assert.Len(t, inner.seen, 2)
}

func TestAClickWithNoFlagHeldReachesNothing(t *testing.T) {
	useCase, inner, _, _ := setup(t)

	err := clickFor(t, useCase, "fr")

	require.ErrorIs(t, err, allegiances.ErrNoFlag)
	assert.Empty(t, inner.seen)
}

func TestAClickForAStaleFlagPlaysForTheFlagPledgedAndChangesNoFlag(t *testing.T) {
	useCase, inner, book, clock := setup(t)
	require.NoError(t, book.Pledge(played(t), clicks.PayerOf(played(t)), "fr"))
	clock.Advance(2 * time.Hour)

	out, err := useCase.Execute(played(t), click_usecase.In{TileID: 7, CountryID: "de"})

	require.NoError(t, err)
	assert.Equal(t, "fr", out.Country, "the click says the flag it played for")
	assert.Equal(t, []click_usecase.In{{TileID: 7, CountryID: "fr"}}, inner.seen, "the throttle and the map see the flag pledged")
	flag, err := book.Played(played(t), clicks.PayerOf(played(t)), "")
	require.NoError(t, err)
	assert.Equal(t, "fr", flag, "only a pledge changes the flag")
}

func TestAClickWithNoAccountIsHeldToNothing(t *testing.T) {
	useCase, inner, _, _ := setup(t)

	_, err := useCase.Execute(t.Context(), click_usecase.In{TileID: 7, CountryID: "fr"})

	require.NoError(t, err)
	assert.Len(t, inner.seen, 1)
}

func TestAClickWhoseFlagCannotBeReadReachesTheMap(t *testing.T) {
	useCase, inner, book, _, store := setupOn(t)
	require.NoError(t, book.Pledge(played(t), clicks.PayerOf(played(t)), "fr"))
	store.FailWith(errors.New("postgres is down"))

	require.NoError(t, clickFor(t, useCase, "de"))

	assert.Len(t, inner.seen, 1, "as a refusal that cannot be read, a flag that cannot be read refuses nothing")
}
