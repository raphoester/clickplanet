package throttle_click_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/use_refill_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/throttle_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/void_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/world"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type liveFront struct {
	cell         world.Target
	claims, hits int
}

func (f *liveFront) Covered(id uint32) bool { return id == f.cell.Tile }
func (f *liveFront) PaidWorldClick()        { f.claims++ }
func (f *liveFront) StrikeVoid(aim world.Target, _ cpsession.AccountID, pay func() bool) bool {
	if aim != f.cell || !pay() {
		return false
	}
	f.hits++
	return true
}

type oneFlag struct{}

func (oneFlag) Playable(_ context.Context, flag string) (bool, error) { return flag == "fr", nil }

// The normal rally price and the Void debit must never stack, even on
// the same tile. Only paid, successful human input feeds the next pulse.
func TestWorldAndVoidShareOneBank(t *testing.T) {
	ctx := t.Context()
	inner := &fakeClick{}
	bank := &fakeLimiter{allow: true, state: cpratelimit.State{Tokens: 7, Capacity: 10, PerSecond: 1}}
	price := onePrice()
	board := &liveFront{}
	strike := void_click.New(inner, board, oneFlag{})
	priced := throttle_click.New(strike, bank, price, aRally{flag: "fr", tile: 4, cost: .5}, buckets)
	play := void_click.Guard{Next: priced, Board: board}
	click := click_usecase.In{TileID: 4, CountryID: "fr"}
	out, err := play.Execute(ctx, click)
	require.NoError(t, err)
	require.InDelta(t, .5, out.Budget.Spent, 1e-9)
	require.True(t, inner.ran)
	require.Equal(t, 1, board.claims)
	inner.ran = false
	target := world.Target{Tile: 4, Opening: clicks.MapVersion{Epoch: 5, Seq: 6}, Born: 19}
	board.cell = target
	for _, in := range []click_usecase.In{
		click,
		{TileID: 3, CountryID: "fr", Void: &target},
		{TileID: 4, CountryID: "fr", Void: &world.Target{Tile: 4, Opening: target.Opening, Born: 15}},
	} {
		_, err = play.Execute(ctx, in)
		require.ErrorIs(t, err, world.ErrTarget)
	}
	click.Void = &target
	click.Spread, click.Enclose = true, true
	_, err = play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrBonusesTogether)
	click.Enclose = false
	click.CountryID = "closed"
	_, err = play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrUnknownCountry)
	require.Len(t, bank.spent, 1)
	click.CountryID = "fr"
	out, err = play.Execute(ctx, click)
	require.NoError(t, err)
	require.True(t, out.Limited)
	require.Equal(t, clicks.Shielded, out.Outcome)
	require.InDelta(t, .5, out.Budget.Spent, 1e-9)
	require.Equal(t, []float64{.5, .5}, bank.spent)
	require.Equal(t, bank.keys[0], bank.keys[1])
	require.False(t, inner.ran)
	click.Spread, click.Enclose = false, true
	bank.allow = false
	out, err = play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrThrottled)
	require.True(t, out.Limited)
	require.Zero(t, out.Budget.Spent)
	board.cell = world.Target{}
	_, err = play.Execute(ctx, click)
	require.ErrorIs(t, err, world.ErrTarget)
	click.Void = nil
	_, err = play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrThrottled)
	require.Equal(t, 1, board.claims)
	require.Equal(t, 1, board.hits)
	require.False(t, inner.ran)
}

// The integration stack refills 100 clicks per second. Freeze time here
// to prove that even a fractional strike can be topped up exactly once.
func TestRefillAfterVoidStrike(t *testing.T) {
	ctx := cpctx.AddAccountToContext(cpctx.AddIPToContext(t.Context(), "1.2.3.4"), "guest")
	store := charges.NewMemoryStore()
	store.Keep("guest", charges.Held{Refills: 1})
	bank := cpratelimit.New("void", cpratelimit.Config{PerSecond: 1, Burst: 10}, cptime.NewFixedClock(time.Unix(1, 0)))
	price := onePrice()
	board := &liveFront{cell: world.Target{Tile: 4}}
	strike := void_click.New(&fakeClick{}, board, oneFlag{})
	priced := throttle_click.New(strike, bank, price, aRally{flag: "fr", tile: 4, cost: .5}, buckets)
	play := void_click.Guard{Next: priced, Board: board}
	topUp := use_refill_usecase.New(charges.NewCharges(store, charges.TestRules), bank, price, buckets)
	out, err := play.Execute(ctx, click_usecase.In{TileID: 4, CountryID: "fr", Void: &board.cell})
	require.NoError(t, err)
	require.InDelta(t, 9.5, out.Budget.Tokens, 1e-9)
	filled, err := topUp.Execute(ctx, use_refill_usecase.In{CountryID: "fr"})
	require.NoError(t, err)
	require.InDelta(t, 10, filled.Budget.Tokens, 1e-9)
	require.Zero(t, store.Kept("guest").Refills)
}
