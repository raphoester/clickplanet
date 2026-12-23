package throttle_click_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/throttle_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type fakeLimiter struct {
	allow  bool
	state  cpratelimit.State
	peeked cpratelimit.State
	keys   [][]cpratelimit.Key
	spent  []float64
}

func (l *fakeLimiter) Peek(cpratelimit.Key) cpratelimit.State {
	return l.peeked
}

func (l *fakeLimiter) TakeAll(n float64, keys ...cpratelimit.Key) (bool, []cpratelimit.State) {
	l.keys = append(l.keys, keys)
	l.spent = append(l.spent, n)

	states := make([]cpratelimit.State, len(keys))
	for i := range states {
		states[i] = l.state
	}
	return l.allow, states
}

type fakePricer struct {
	price     clicks.Price
	countries []string
}

func (p *fakePricer) Price(country string) clicks.Price {
	p.countries = append(p.countries, country)
	return p.price
}

func onePrice() *fakePricer { return &fakePricer{price: clicks.Price{Slowdown: 1}} }

// wholeClicks prices every click a whole one: no rally anywhere.
type wholeClicks struct{}

func (wholeClicks) Cost(context.Context, string, uint32) (float64, error) { return 1, nil }

// aRally prices a click on its tile for its flag at its cost, or fails to read.
type aRally struct {
	flag string
	tile uint32
	cost float64
	err  error
}

func (r aRally) Cost(_ context.Context, flag string, tile uint32) (float64, error) {
	if r.err != nil {
		return 1, r.err
	}
	if flag == r.flag && tile == r.tile {
		return r.cost, nil
	}
	return 1, nil
}

var buckets = clicks.NewBuckets(clicks.TestThrottle, cptime.NewFixedClock(time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)))

type fakeClick struct {
	err    error
	ran    bool
	in     click_usecase.In
	sprung []clicks.TrapSnapshot
}

func (c *fakeClick) Execute(_ context.Context, in click_usecase.In) (click_usecase.Out, error) {
	c.ran, c.in = true, in
	return click_usecase.Out{Sprung: c.sprung}, c.err
}

func TestFlagPolicyAppliesToOrdinaryClicksWithoutAnOccupation(t *testing.T) {
	ctx := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "1.2.3.4"), "account")
	pricer := onePrice()
	pricer.price.Rules.NoBonuses = true
	pricer.price.Rules.RefillMultiplier = 10
	inner, limiter := &fakeClick{}, &fakeLimiter{allow: true}
	use := throttle_click.New(inner, limiter, pricer, aRally{flag: "fr", tile: 1, cost: .5}, buckets)
	for _, click := range []click_usecase.In{{CountryID: "fr", TileID: 1, Spread: true}, {CountryID: "fr", TileID: 1, Enclose: true}} {
		_, err := use.Execute(ctx, click)
		require.ErrorIs(t, err, clicks.ErrBonusesDisabled)
	}
	require.Empty(t, limiter.spent)
	require.False(t, inner.ran)
	_, err := use.Execute(ctx, click_usecase.In{CountryID: "fr", TileID: 1})
	require.NoError(t, err)
	require.True(t, inner.ran)
	require.Equal(t, []float64{1}, limiter.spent, "the flag cannot use the rally discount either")
	require.InDelta(t, 10, limiter.keys[0][0].Pace, 1e-8)
}

func TestThrottleClick(t *testing.T) {
	state := cpratelimit.State{Tokens: 4, Capacity: 5, PerSecond: 2}

	t.Run("lets an allowed click through and says what is left", func(t *testing.T) {
		inner := &fakeClick{}

		out, err := throttle_click.New(inner, &fakeLimiter{allow: true, state: state}, onePrice(), wholeClicks{}, buckets).
			Execute(t.Context(), click_usecase.In{TileID: 1, CountryID: "fr"})

		require.NoError(t, err)
		require.True(t, inner.ran)
		assert.True(t, out.Limited)
		assert.Equal(t, state, out.Budget.State)
	})

	t.Run("answers the bank a trap the click sprang left", func(t *testing.T) {
		drained := cpratelimit.State{Tokens: -6, Capacity: 5, PerSecond: 2}
		inner := &fakeClick{sprung: []clicks.TrapSnapshot{{Tile: 1, Flag: "de"}}}

		out, err := throttle_click.New(inner, &fakeLimiter{allow: true, state: state, peeked: drained}, onePrice(),
			wholeClicks{}, buckets).Execute(t.Context(), click_usecase.In{TileID: 1, CountryID: "fr"})

		require.NoError(t, err)
		assert.Equal(t, drained, out.Budget.State, "read again after the click, below zero")
		assert.InDelta(t, 1.0, out.Budget.Spent, 1e-9)
	})

	t.Run("refuses a click over the limit without touching the map", func(t *testing.T) {
		inner := &fakeClick{}

		out, err := throttle_click.New(inner, &fakeLimiter{allow: false, state: state}, onePrice(), wholeClicks{}, buckets).
			Execute(t.Context(), click_usecase.In{TileID: 1, CountryID: "fr"})

		require.ErrorIs(t, err, clicks.ErrThrottled)
		require.False(t, inner.ran, "a refused click must not reach the map")
		assert.True(t, out.Limited, "the refusal is the answer that most needs the reading")
		assert.Equal(t, state, out.Budget.State)
	})

	t.Run("keys on the scope a budget is charged to, not the address", func(t *testing.T) {
		limiter := &fakeLimiter{allow: true}
		ctx := cpctx.AddIPToContext(t.Context(), "2001:db8::dead:beef")

		_, err := throttle_click.New(&fakeClick{}, limiter, onePrice(), wholeClicks{}, buckets).Execute(ctx, click_usecase.In{})

		require.NoError(t, err)
		assert.Equal(t, [][]cpratelimit.Key{{{Name: "2001:db8::/64", Scale: 1, Pace: 1}}}, limiter.keys,
			"a token with no account spends the scope's bucket alone, as before accounts")
	})

	t.Run("charges a guest, its scope's guests, and its scope at ten times the account's allowance", func(t *testing.T) {
		limiter := &fakeLimiter{allow: true}
		ctx := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "1.2.3.4"), "a-guest")

		_, err := throttle_click.New(&fakeClick{}, limiter, onePrice(), wholeClicks{}, buckets).Execute(ctx, click_usecase.In{})

		require.NoError(t, err)
		assert.Equal(t, [][]cpratelimit.Key{{
			{Name: "account:a-guest", Scale: 1, Pace: 1},
			{Name: "guests:1.2.3.4", Scale: 1, Pace: 1},
			{Name: "scope:1.2.3.4", Scale: 10},
		}}, limiter.keys)
	})

	t.Run("still reports the allowance when the click itself failed", func(t *testing.T) {
		inner := &fakeClick{err: errors.New("disk on fire")}

		out, err := throttle_click.New(inner, &fakeLimiter{allow: true, state: state}, onePrice(), wholeClicks{}, buckets).
			Execute(t.Context(), click_usecase.In{})

		require.Error(t, err)
		assert.True(t, out.Limited, "the token was spent, so the meter has to move")
		assert.Equal(t, state, out.Budget.State)
	})

	t.Run("spends one token, and slows the refill by the country clicked for", func(t *testing.T) {
		state := cpratelimit.State{Tokens: 6, Capacity: 10, PerSecond: 1}
		limiter := &fakeLimiter{allow: true, state: state}
		pricer := &fakePricer{price: clicks.Price{Slowdown: 1.5, Share: 0.4}}
		ctx := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "1.2.3.4"), "a-guest")

		out, err := throttle_click.New(&fakeClick{}, limiter, pricer, wholeClicks{}, buckets).
			Execute(ctx, click_usecase.In{TileID: 1, CountryID: "bg"})

		require.NoError(t, err)
		assert.Equal(t, []string{"bg"}, pricer.countries)
		assert.Equal(t, []float64{1}, limiter.spent, "a click costs one token, whatever its country")
		assert.InDelta(t, 1/1.5, limiter.keys[0][0].Pace, 1e-9)
		assert.Equal(t, state, out.Budget.State, "the reading is the bucket's, not divided")
		assert.InDelta(t, 1.5, out.Budget.Price.Slowdown, 1e-9)
	})

	t.Run("takes what a rally's ring prices a click at, and says so", func(t *testing.T) {
		limiter := &fakeLimiter{allow: true, state: state}

		out, err := throttle_click.New(&fakeClick{}, limiter, onePrice(), aRally{flag: "fr", tile: 7, cost: 0.5}, buckets).
			Execute(t.Context(), click_usecase.In{TileID: 7, CountryID: "fr"})

		require.NoError(t, err)
		assert.Equal(t, []float64{0.5}, limiter.spent)
		assert.InDelta(t, 0.5, out.Budget.Spent, 1e-9)
	})

	t.Run("takes a whole click when the rallies cannot be read", func(t *testing.T) {
		inner, limiter := &fakeClick{}, &fakeLimiter{allow: true, state: state}

		out, err := throttle_click.New(inner, limiter, onePrice(), aRally{err: errors.New("postgres down")}, buckets).
			Execute(t.Context(), click_usecase.In{TileID: 7, CountryID: "fr"})

		require.NoError(t, err, "a failed read stops no click")
		assert.True(t, inner.ran)
		assert.Equal(t, []float64{1}, limiter.spent)
		assert.InDelta(t, 1.0, out.Budget.Spent, 1e-9)
	})
}
