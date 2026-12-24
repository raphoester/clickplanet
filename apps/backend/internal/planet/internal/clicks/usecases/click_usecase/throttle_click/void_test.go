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
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/occupation_click"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase/throttle_click"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type liveFront struct {
	cell         clicks.OccupationTarget
	claims, hits int
}

func (*liveFront) SupportOf(string) clicks.Support { return clicks.Support{} }
func (*liveFront) AdvanceOccupation(uint32, clicks.MapVersion, clicks.Payer, int, func() bool, clicks.Snare) (clicks.Advance, bool) {
	panic("unexpected advance")
}

func (f *liveFront) Covered(id uint32) bool { return id == f.cell.Tile }
func (f *liveFront) PaidWorldClick(uint32)  { f.claims++ }
func (f *liveFront) StrikeOccupation(aim clicks.OccupationTarget, _ cpsession.AccountID, pay func() bool) bool {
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
	strike := occupation_click.New(inner, board, oneFlag{})
	priced := throttle_click.New(strike, bank, price, aRally{flag: "fr", tile: 4, cost: .5}, buckets)
	play := occupation_click.Guard{Next: priced, Board: board}
	click := click_usecase.In{TileID: 4, CountryID: "fr"}
	out, err := play.Execute(ctx, click)
	require.NoError(t, err)
	require.InDelta(t, .5, out.Budget.Spent, 1e-9)
	require.True(t, inner.ran)
	require.Equal(t, 1, board.claims)
	inner.ran = false
	target := clicks.OccupationTarget{Tile: 4, Opening: clicks.MapVersion{Epoch: 5, Seq: 6}, Born: 19}
	board.cell = target
	for _, in := range []click_usecase.In{
		click,
		{TileID: 3, CountryID: "fr", Occupation: &target},
		{TileID: 4, CountryID: "fr", Occupation: &clicks.OccupationTarget{Tile: 4, Opening: target.Opening, Born: 15}},
	} {
		_, err = play.Execute(ctx, in)
		require.ErrorIs(t, err, clicks.ErrOccupationTarget)
	}
	click.Occupation = &target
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
	board.cell = clicks.OccupationTarget{}
	_, err = play.Execute(ctx, click)
	require.ErrorIs(t, err, clicks.ErrOccupationTarget)
	click.Occupation = nil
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
	board := &liveFront{cell: clicks.OccupationTarget{Tile: 4}}
	strike := occupation_click.New(&fakeClick{}, board, oneFlag{})
	priced := throttle_click.New(strike, bank, price, aRally{flag: "fr", tile: 4, cost: .5}, buckets)
	play := occupation_click.Guard{Next: priced, Board: board}
	topUp := use_refill_usecase.New(charges.NewCharges(store, charges.TestRules), bank, price, buckets)
	out, err := play.Execute(ctx, click_usecase.In{TileID: 4, CountryID: "fr", Occupation: &board.cell})
	require.NoError(t, err)
	require.InDelta(t, 9.5, out.Budget.Tokens, 1e-9)
	filled, err := topUp.Execute(ctx, use_refill_usecase.In{CountryID: "fr"})
	require.NoError(t, err)
	require.InDelta(t, 10, filled.Budget.Tokens, 1e-9)
	require.Zero(t, store.Kept("guest").Refills)
}
