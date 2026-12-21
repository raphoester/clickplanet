package create_checkout_usecase_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders/usecases/create_checkout_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/rpc_payables"
)

var (
	now   = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	buyer = orders.AccountID{15: 1}
)

// payables answers the target asked, and the other targets of its flag.
type payables struct {
	spend   func(context.Context, orders.AccountID, orders.Target, string) error
	refusal error
	others  []orders.Target
}

func (p payables) Payable(_ context.Context, _ orders.AccountID, target orders.Target) ([]orders.Target, error) {
	if p.refusal != nil {
		return nil, p.refusal
	}
	return append([]orders.Target{target}, p.others...), nil
}

func (p payables) UseCredit(ctx context.Context, buyer orders.AccountID, target orders.Target, credit string) error {
	return p.spend(ctx, buyer, target, credit)
}

type pages struct {
	current      *checkouts.Live
	closed       bool
	closureCount int
	fail         error
	refs         []orders.CheckoutID
	orders       []orders.Snapshot
	offers       []plans.Offer
	sources      []orders.Source
}

func (p *pages) Checkout(_ context.Context, order orders.Order, offer plans.Offer) (checkouts.Page, error) {
	p.orders = append(p.orders, order.TakeSnapshot())
	p.refs = append(p.refs, order.Checkout())
	p.offers = append(p.offers, offer)
	p.sources = append(p.sources, order.Source())
	if p.fail != nil {
		return checkouts.Page{}, p.fail
	}
	return checkouts.Page{Session: "cs_1", URL: "https://checkout.stripe.com/c/pay/cs_1"}, nil
}

func stores(kept *renewals.MemoryStore) create_checkout_usecase.Stores {
	return create_checkout_usecase.Stores{DB: cpatomic.FakeTransactioner{}, Renewals: kept, Checkouts: checkouts.NewMemoryStore()}
}

var (
	saleStarts = time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	saleEnds   = time.Date(2026, 11, 30, 22, 59, 0, 0, time.UTC)
)

func catalog(t *testing.T) plans.Catalog {
	t.Helper()
	return catalogOnSale(t, plans.Sale{})
}

func blackFriday(t *testing.T) plans.Sale {
	t.Helper()
	sale, err := plans.SaleSnapshot{Coupon: "BLACKFRIDAY2026", PercentOff: 50, From: saleStarts, Until: saleEnds}.Restore()
	require.NoError(t, err)
	return sale
}

func catalogOnSale(t *testing.T, sale plans.Sale) plans.Catalog {
	t.Helper()
	priced, err := plans.NewCatalog(
		sale,
		plans.Price{Plan: plans.Week, ID: "price_week", Amount: 400, Currency: "eur"},
		plans.Price{Plan: plans.Month, ID: "price_month", Amount: 1000, Currency: "eur"},
		plans.Price{Plan: plans.Year, ID: "price_year", Amount: 6000, Currency: "eur"},
	)
	require.NoError(t, err)
	return priced
}

func target(t *testing.T) orders.Target {
	t.Helper()
	parsed, err := orders.ParseTarget("00000000-0000-0000-0000-000000000001", "")
	require.NoError(t, err)
	return parsed
}

func in(t *testing.T, plan string) create_checkout_usecase.In {
	t.Helper()
	return create_checkout_usecase.In{
		Account: buyer.String(), Linked: true, Plan: plan, Target: target(t), StartsNow: true,
	}
}

func TestTheFounderGetsStripesPageForItsOrder(t *testing.T) {
	sold, opened := &pages{}, checkouts.NewMemoryStore()
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
		create_checkout_usecase.Stores{DB: cpatomic.FakeTransactioner{}, Renewals: renewals.NewMemoryStore(), Checkouts: opened}, sold)

	page, err := useCase.Execute(t.Context(), in(t, "month"))
	require.NoError(t, err)

	assert.Equal(t, "https://checkout.stripe.com/c/pay/cs_1", page.URL)
	assert.Equal(t, []orders.Snapshot{{Buyer: buyer, Plan: plans.Month, Target: target(t), AgreedAt: now}}, sold.orders)
	assert.Equal(t, []plans.Offer{{
		Price: plans.Price{Plan: plans.Month, ID: "price_month", Amount: 1000, Currency: "eur"}, Coupons: []plans.CouponID{},
	}}, sold.offers, "no sale, the full price")
	kept, err := opened.OfTarget(t.Context(), target(t))
	require.NoError(t, err)
	require.Len(t, kept, 1, "kept, so a rejection closes the page")
	saved := kept[0].TakeSnapshot()
	require.NotEmpty(t, saved.ID)
	require.Equal(t, page.ID, saved.ID)
	assert.Equal(t, checkouts.Snapshot{
		ID: saved.ID, Buyer: buyer, Plan: plans.Month, Session: "cs_1",
		Target: target(t), OpenedAt: now,
	}, saved)
}

const mail = "mail:e1856fcf-a624-4763-b17c-ee36620bafc7"

func TestThePageKeepsTheSourceItsBuyerCameFromAndTellsStripe(t *testing.T) {
	sold, opened := &pages{}, checkouts.NewMemoryStore()
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
		create_checkout_usecase.Stores{DB: cpatomic.FakeTransactioner{}, Renewals: renewals.NewMemoryStore(), Checkouts: opened}, sold)
	tagged := in(t, "week")
	tagged.Source = mail

	_, err := useCase.Execute(t.Context(), tagged)
	require.NoError(t, err)
	_, err = useCase.Execute(t.Context(), in(t, "week"))
	require.NoError(t, err)

	assert.Equal(t, []orders.Source{mail}, sold.sources, "resuming the same page preserves its original source")
	kept, err := opened.OfTarget(t.Context(), target(t))
	require.NoError(t, err)
	require.Len(t, kept, 1)
	assert.Equal(t, orders.Source(mail), kept[0].TakeSnapshot().Source, "the funnel counts the page opened")
}

func TestASourceOfAnotherShapeOpensNoPage(t *testing.T) {
	for _, source := range []string{"mail x", "mail:<script>", "mail/1", "é", strings.Repeat("a", 65)} {
		sold := &pages{}
		useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
			stores(renewals.NewMemoryStore()), sold)
		tagged := in(t, "week")
		tagged.Source = source

		_, err := useCase.Execute(t.Context(), tagged)

		require.ErrorIs(t, err, orders.ErrInvalidSource, source)
		assert.Empty(t, sold.orders, source)
	}
	sold := &pages{}
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
		stores(renewals.NewMemoryStore()), sold)
	longest := in(t, "week")
	longest.Source = "teaser:" + strings.Repeat("A-9", 19)

	_, err := useCase.Execute(t.Context(), longest)

	require.NoError(t, err, "64 letters, digits, ':' and '-'")
}

func TestNoPageIsMadeForWhatTheFlagsModuleRefuses(t *testing.T) {
	sold := &pages{}
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t),
		payables{refusal: rpc_payables.ErrNotYours}, stores(renewals.NewMemoryStore()), sold)

	_, err := useCase.Execute(t.Context(), in(t, "week"))

	require.ErrorIs(t, err, rpc_payables.ErrNotYours)
	assert.Empty(t, sold.orders)
}

func TestAGuestBuysNothing(t *testing.T) {
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{}, stores(renewals.NewMemoryStore()),
		&pages{})
	guest := in(t, "week")
	guest.Linked = false

	_, err := useCase.Execute(t.Context(), guest)

	require.ErrorIs(t, err, orders.ErrGuest)
}

func TestNoPageWithoutTheBuyersAgreementToStartNow(t *testing.T) {
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{}, stores(renewals.NewMemoryStore()),
		&pages{})
	unagreed := in(t, "week")
	unagreed.StartsNow = false

	_, err := useCase.Execute(t.Context(), unagreed)

	require.ErrorIs(t, err, orders.ErrNoAgreement)
}

func TestTheShopOffSellsNothing(t *testing.T) {
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), plans.Catalog{}, payables{},
		stores(renewals.NewMemoryStore()), &pages{})

	_, err := useCase.Execute(t.Context(), in(t, "week"))

	require.ErrorIs(t, err, plans.ErrOff)
}

func TestASecondPlanIsNotSoldWhileARenewalRuns(t *testing.T) {
	kept := renewals.NewMemoryStore()
	kept.Seed(renewals.TestRenewing("sub_1", buyer, now.AddDate(0, 1, 0), now))
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{}, stores(kept), &pages{})

	_, err := useCase.Execute(t.Context(), in(t, "year"))

	require.ErrorIs(t, err, renewals.ErrRenewing)
}

// A flag's holder renews it from the page that opened it: its renewal names the submission, and the flag is bought on
// its code.
func TestNoPlayerClaimsAFlagWhileItsHoldersRenewalRunsWhateverTargetItNames(t *testing.T) {
	kept := renewals.NewMemoryStore()
	kept.Seed(renewals.TestRenewing("sub_1", buyer, now.AddDate(0, 1, 0), now))
	flag, err := orders.ParseTarget("", "r-0000000001")
	require.NoError(t, err)
	sold := &pages{}
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t),
		payables{others: []orders.Target{target(t)}}, stores(kept), sold)
	claim := in(t, "week")
	claim.Account, claim.Target = orders.AccountID{15: 2}.String(), flag

	_, err = useCase.Execute(t.Context(), claim)

	require.ErrorIs(t, err, renewals.ErrRenewing, "Stripe may still retry the holder's card")
	assert.Empty(t, sold.orders)
}

func TestAPlayerClaimsAFlagOnceItsHoldersRenewalStopped(t *testing.T) {
	kept := renewals.NewMemoryStore()
	stopping := renewals.TestRenewing("sub_1", buyer, now.AddDate(0, 1, 0), now)
	stopping.State = renewals.Ended
	kept.Seed(stopping)
	flag, err := orders.ParseTarget("", "r-0000000001")
	require.NoError(t, err)
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t),
		payables{others: []orders.Target{target(t)}}, stores(kept), &pages{})
	claim := in(t, "week")
	claim.Account, claim.Target = orders.AccountID{15: 2}.String(), flag

	_, err = useCase.Execute(t.Context(), claim)

	require.NoError(t, err)
}

func TestTheSalesCouponGoesToStripeWhileTheSaleRuns(t *testing.T) {
	for name, at := range map[string]time.Time{
		"at its start":            saleStarts,
		"during it":               saleStarts.Add(50 * time.Hour),
		"a second before its end": saleEnds.Add(-time.Second),
	} {
		t.Run(name, func(t *testing.T) {
			sold := &pages{}
			useCase := create_checkout_usecase.New(cptime.NewFixedClock(at), catalogOnSale(t, blackFriday(t)), payables{},
				stores(renewals.NewMemoryStore()), sold)

			_, err := useCase.Execute(t.Context(), in(t, "year"))
			require.NoError(t, err)

			require.Len(t, sold.offers, 1)
			assert.Equal(t, []plans.CouponID{"BLACKFRIDAY2026"}, sold.offers[0].Coupons)
			assert.Equal(t, plans.Price{Plan: plans.Year, ID: "price_year", Amount: 6000, Currency: "eur"},
				sold.offers[0].Price, "the plan's own price: Stripe takes the coupon off it")
		})
	}
}

func TestNoCouponGoesToStripeOutsideTheSale(t *testing.T) {
	for name, at := range map[string]time.Time{
		"a second before its start": saleStarts.Add(-time.Second),
		"at its end":                saleEnds,
		"after it":                  saleEnds.Add(time.Hour),
	} {
		t.Run(name, func(t *testing.T) {
			sold := &pages{}
			useCase := create_checkout_usecase.New(cptime.NewFixedClock(at), catalogOnSale(t, blackFriday(t)), payables{},
				stores(renewals.NewMemoryStore()), sold)

			_, err := useCase.Execute(t.Context(), in(t, "week"))
			require.NoError(t, err)

			require.Len(t, sold.offers, 1)
			assert.Empty(t, sold.offers[0].Coupons)
		})
	}
}

func (p *pages) Inspect(_ context.Context, _ checkouts.Attempt) (checkouts.Live, error) {
	if p.fail != nil {
		return checkouts.Live{}, p.fail
	}
	if p.current != nil {
		return *p.current, nil
	}
	return checkouts.Live{URL: "https://checkout.stripe.com/c/pay/cs_1"}, nil
}

func (p *pages) CloseUnpaid(_ context.Context, _ checkouts.Attempt) (bool, error) {
	p.closureCount++
	return p.closed, nil
}

func TestOnlyAnExplicitPlanSwitchCanCloseAnOpenSession(t *testing.T) {
	sold := &pages{}
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
		stores(renewals.NewMemoryStore()), sold)
	first, err := useCase.Execute(t.Context(), in(t, "week"))
	require.NoError(t, err)
	same := in(t, "week")
	same.Previous = string(first.ID)
	resumed, err := useCase.Execute(t.Context(), same)
	require.NoError(t, err)
	assert.Equal(t, first, resumed)

	change := in(t, "month")
	_, err = useCase.Execute(t.Context(), change)
	var pending *create_checkout_usecase.InProgress
	require.ErrorAs(t, err, &pending)
	assert.Equal(t, first.ID, pending.ID)
	assert.Zero(t, sold.closureCount)
	change.Previous = string(first.ID)
	change.StartsNow = false
	_, err = useCase.Execute(t.Context(), change)
	require.ErrorIs(t, err, orders.ErrNoAgreement)
	assert.Zero(t, sold.closureCount)
	change.StartsNow = true
	_, err = useCase.Execute(t.Context(), change)
	require.ErrorAs(t, err, &pending, "an unconfirmed close may still charge")
	require.Len(t, sold.refs, 1)

	sold.closed = true
	replaced, err := useCase.Execute(t.Context(), change)
	require.NoError(t, err)
	assert.NotEqual(t, first.ID, replaced.ID)
	assert.Len(t, sold.refs, 2)
	_, err = useCase.Execute(t.Context(), change)
	require.ErrorAs(t, err, &pending, "an old reference cannot cancel the replacement")
	assert.Len(t, sold.refs, 2)
}

func TestACompletedOrExpiredResumeNeverStartsAnotherPage(t *testing.T) {
	for _, live := range []checkouts.Live{{}, {Expired: true}} {
		sold := &pages{current: &live}
		useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
			stores(renewals.NewMemoryStore()), sold)
		first, err := useCase.Execute(t.Context(), in(t, "week"))
		require.NoError(t, err)
		resume := in(t, "week")
		resume.Previous = string(first.ID)
		_, err = useCase.Execute(t.Context(), resume)
		var pending *create_checkout_usecase.InProgress
		require.ErrorAs(t, err, &pending)
		assert.Equal(t, first.ID, pending.ID)
		assert.Len(t, sold.refs, 1)
		assert.Zero(t, sold.closureCount)
	}
}

func TestAResumeRequiresTheOriginalBuyerAndTarget(t *testing.T) {
	sold := &pages{}
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
		stores(renewals.NewMemoryStore()), sold)
	first, err := useCase.Execute(t.Context(), in(t, "week"))
	require.NoError(t, err)
	wrong := in(t, "month")
	wrong.Previous = string(first.ID)
	wrong.Account = orders.AccountID{15: 2}.String()
	_, err = useCase.Execute(t.Context(), wrong)
	require.ErrorIs(t, err, create_checkout_usecase.ErrPrevious)
	wrong.Account = buyer.String()
	wrong.Target, err = orders.ParseTarget("", "xb")
	require.NoError(t, err)
	_, err = useCase.Execute(t.Context(), wrong)
	require.ErrorIs(t, err, create_checkout_usecase.ErrPrevious)
	assert.Len(t, sold.refs, 1)
	assert.Zero(t, sold.closureCount)
}

func TestAResponseLostAtStripeReusesTheOriginalOrder(t *testing.T) {
	sold := &pages{fail: context.DeadlineExceeded}
	kept := stores(renewals.NewMemoryStore())
	sale := catalogOnSale(t, blackFriday(t))
	source := in(t, "week")
	source.Source = mail
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(saleStarts), sale, payables{}, kept, sold)
	_, err := useCase.Execute(t.Context(), source)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	sold.fail = nil
	again := create_checkout_usecase.New(cptime.NewFixedClock(saleStarts.Add(time.Minute)), sale, payables{}, kept, sold)
	retry, err := again.Execute(t.Context(), in(t, "week"))
	require.NoError(t, err)
	require.Len(t, sold.refs, 2)
	assert.Equal(t, sold.refs[0], retry.ID)
	assert.Equal(t, sold.orders[0], sold.orders[1])
	assert.Equal(t, sold.sources[0], sold.sources[1])
	assert.Equal(t, sold.offers[0].Price.ID, sold.offers[1].Price.ID)
	assert.Equal(t, sold.offers[0].Coupons, sold.offers[1].Coupons)
}

func TestAStaleUnpublishedReservationIsReplacedInsteadOfReplayed(t *testing.T) {
	sold := &pages{fail: context.DeadlineExceeded}
	kept := stores(renewals.NewMemoryStore())
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{}, kept, sold)
	_, err := useCase.Execute(t.Context(), in(t, "week"))
	require.ErrorIs(t, err, context.DeadlineExceeded)
	sold.fail = nil
	later := create_checkout_usecase.New(cptime.NewFixedClock(now.Add(48*time.Hour)), catalog(t), payables{}, kept, sold)
	result, err := later.Execute(t.Context(), in(t, "week"))
	require.NoError(t, err)
	assert.NotEqual(t, sold.refs[0], result.ID)
}

func TestARepeatedProviderRefusalReleasesOnlyAnUnpublishedReservation(t *testing.T) {
	sold := &pages{fail: context.DeadlineExceeded}
	kept := stores(renewals.NewMemoryStore())
	useCase := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{}, kept, sold)
	for range 2 {
		_, err := useCase.Execute(t.Context(), in(t, "week"))
		require.ErrorIs(t, err, context.DeadlineExceeded)
	}
	require.Len(t, sold.refs, 2)
	assert.Equal(t, sold.refs[0], sold.refs[1])
	sold.fail = nil
	result, err := useCase.Execute(t.Context(), in(t, "month"))
	require.NoError(t, err)
	assert.NotEqual(t, sold.refs[0], result.ID)
	require.Error(t, kept.Checkouts.Bind(t.Context(), sold.refs[0], "cs_late"), "the original response cannot be published later")
}

func TestAFlagRemovedWhileOpeningCheckoutNeverRedirectsTheBuyer(t *testing.T) {
	sold, opened := &pages{closed: true}, checkouts.NewMemoryStore()
	require.NoError(t, opened.Remove(t.Context(), target(t), now))
	u := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
		create_checkout_usecase.Stores{DB: cpatomic.FakeTransactioner{}, Renewals: renewals.NewMemoryStore(), Checkouts: opened}, sold)
	result, err := u.Execute(t.Context(), in(t, "month"))
	require.ErrorIs(t, err, create_checkout_usecase.ErrNoPage)
	require.Empty(t, result.URL)
	require.Equal(t, 1, sold.closureCount)
}

func TestAReopenedFlagCannotResumeACheckoutFromBeforeRemoval(t *testing.T) {
	sold, opened := &pages{closed: true}, checkouts.NewMemoryStore()
	u := create_checkout_usecase.New(cptime.NewFixedClock(now), catalog(t), payables{},
		create_checkout_usecase.Stores{DB: cpatomic.FakeTransactioner{}, Renewals: renewals.NewMemoryStore(), Checkouts: opened}, sold)
	first, err := u.Execute(t.Context(), in(t, "month"))
	require.NoError(t, err)
	require.NoError(t, opened.Remove(t.Context(), target(t), now))
	resume := in(t, "month")
	resume.Previous = string(first.ID)
	result, err := u.Execute(t.Context(), resume)
	require.ErrorIs(t, err, create_checkout_usecase.ErrNoPage)
	require.Empty(t, result.URL)
	require.Equal(t, 1, sold.closureCount)
}
