package set_emails_by_key_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/set_emails_by_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada    = optouts.AccountID{15: 1}
	bob    = optouts.AccountID{15: 2}
	adas   = keys.Key("0123456789abcdef0123456789abcdef")
	noon   = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	nobody = keys.Key("ffffffffffffffffffffffffffffffff")
)

type fixture struct {
	keys    *keys.MemoryStore
	optouts *optouts.MemoryStore
	clock   *cptime.FixedClock
	useCase *set_emails_by_key_usecase.UseCase
}

func newFixture() fixture {
	held, out, clock := keys.NewMemoryStore(), optouts.NewMemoryStore(), cptime.NewFixedClock(noon)
	held.Keep(ada, adas)
	return fixture{keys: held, optouts: out, clock: clock, useCase: set_emails_by_key_usecase.New(held, out, clock)}
}

func TestAKeyStopsTheMailsOfTheAccountThatHoldsItAlone(t *testing.T) {
	f := newFixture()

	require.NoError(t, f.useCase.Execute(t.Context(), adas, false))

	at, out := f.optouts.Out(ada)
	assert.True(t, out)
	assert.Equal(t, noon, at)
	_, out = f.optouts.Out(bob)
	assert.False(t, out)
}

func TestAStopSentTwiceKeepsTheFirstTime(t *testing.T) {
	f := newFixture()

	require.NoError(t, f.useCase.Execute(t.Context(), adas, false))
	f.clock.Advance(time.Hour)
	require.NoError(t, f.useCase.Execute(t.Context(), adas, false))

	at, out := f.optouts.Out(ada)
	assert.True(t, out)
	assert.Equal(t, noon, at)
}

func TestAKeyTurnsTheMailsBackOn(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.useCase.Execute(t.Context(), adas, false))

	require.NoError(t, f.useCase.Execute(t.Context(), adas, true))
	require.NoError(t, f.useCase.Execute(t.Context(), adas, true), "twice is once")

	_, out := f.optouts.Out(ada)
	assert.False(t, out)
}

func TestAKeyNoAccountHoldsChangesNothing(t *testing.T) {
	f := newFixture()

	err := f.useCase.Execute(t.Context(), nobody, false)

	require.ErrorIs(t, err, keys.ErrUnknownKey)
	_, out := f.optouts.Out(ada)
	assert.False(t, out)
}

func TestAForgottenAccountsKeyIsNoLongerKnown(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.keys.Forget(t.Context(), ada))

	assert.ErrorIs(t, f.useCase.Execute(t.Context(), adas, false), keys.ErrUnknownKey)
}

type brokenKeys struct{}

var errDown = errors.New("the database is down")

func (brokenKeys) AccountOf(context.Context, keys.Key) (keys.AccountID, error) {
	return keys.AccountID{}, errDown
}

func TestAKeyThatCannotBeReadIsNoUnknownKey(t *testing.T) {
	err := set_emails_by_key_usecase.New(brokenKeys{}, optouts.NewMemoryStore(), cptime.NewFixedClock(noon)).
		Execute(t.Context(), adas, false)

	require.ErrorIs(t, err, errDown)
	assert.NotErrorIs(t, err, keys.ErrUnknownKey, "the mail's POST answers 500, and the page says it failed")
}
