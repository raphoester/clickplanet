package pay_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/inmemory_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/pay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const alice = charges.Holder("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11")

var at = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)

type told struct {
	holder charges.Holder
	gain   charges.Gain
}

type recordingStreams struct {
	told []told
}

func (s *recordingStreams) PublishGranted(holder charges.Holder, gain charges.Gain) {
	s.told = append(s.told, told{holder: holder, gain: gain})
}

func setUpTelling() (*pay_usecase.UseCase, *charges.MemoryStore, *recordingStreams) {
	hands := charges.NewMemoryStore()
	rules := charges.TestRules()
	rules.Spread.Clicks = 8
	wallet := charges.NewCharges(hands, func() charges.Rules { return rules })
	streams := &recordingStreams{}
	return pay_usecase.New(cpatomic.FakeTransactioner{}, inmemory_grant_store.New(time.Minute), wallet, streams,
		cptime.NewFixedClock(at)), hands, streams
}

func setUp() (*pay_usecase.UseCase, *charges.MemoryStore) {
	useCase, hands, _ := setUpTelling()
	return useCase, hands
}

func TestAPaymentIsGrantedAndAnswersWhatWasKeptAndTheHandAfter(t *testing.T) {
	useCase, hands := setUp()
	hands.Keep(alice, charges.Held{SpreadClicks: 7, Bombs: 1})

	out, err := useCase.Execute(t.Context(), pay_usecase.In{
		Grant: charges.GrantID{15: 1}, Holder: alice, Kind: charges.KindSpreadClicks, Amount: 4,
	})
	require.NoError(t, err)

	assert.Equal(t, 1, out.Kept, "the pool holds 8, and 7 were in it")
	assert.Equal(t, charges.Held{SpreadClicks: 8, Bombs: 1}, out.Held)
	assert.Equal(t, out.Held, hands.Kept(alice))
}

func TestAPaymentOfAFullStackKeepsNothingAndIsToldWithItsKind(t *testing.T) {
	useCase, hands, streams := setUpTelling()
	hands.Keep(alice, charges.Held{Bombs: 1})

	out, err := useCase.Execute(t.Context(), pay_usecase.In{
		Grant: charges.GrantID{15: 1}, Holder: alice, Kind: charges.KindBomb, Amount: 1,
	})
	require.NoError(t, err)

	assert.Zero(t, out.Kept, "the rules say a hand holds one bomb")
	assert.Equal(t, charges.Held{Bombs: 1}, hands.Kept(alice))
	require.Len(t, streams.told, 1)
	assert.Equal(t, []charges.Kind{charges.KindBomb}, streams.told[0].gain.Paid)
	assert.Zero(t, streams.told[0].gain.Count(charges.KindBomb))
}

func TestAPaymentOfAKindTheRulesTurnOffKeepsNothing(t *testing.T) {
	hands := charges.NewMemoryStore()
	rules := charges.TestRules()
	rules.Bomb.Off = true
	useCase := pay_usecase.New(cpatomic.FakeTransactioner{}, inmemory_grant_store.New(time.Minute),
		charges.NewCharges(hands, func() charges.Rules { return rules }), &recordingStreams{}, cptime.NewFixedClock(at))

	out, err := useCase.Execute(t.Context(), pay_usecase.In{
		Grant: charges.GrantID{15: 1}, Holder: alice, Kind: charges.KindBomb, Amount: 1,
	})
	require.NoError(t, err)

	assert.Zero(t, out.Kept, "no hand takes a bomb while bombs are off")
	assert.Equal(t, charges.Held{}, hands.Kept(alice))
}

func TestAPaymentToldAgainKeepsNothingMoreAndAnswersWhatItKeptTheFirstTime(t *testing.T) {
	useCase, hands := setUp()
	hands.Keep(alice, charges.Held{SpreadClicks: 7})
	in := pay_usecase.In{Grant: charges.GrantID{15: 1}, Holder: alice, Kind: charges.KindSpreadClicks, Amount: 4}

	_, err := useCase.Execute(t.Context(), in)
	require.NoError(t, err)
	hands.Keep(alice, charges.Held{Shields: 5})
	again, err := useCase.Execute(t.Context(), in)
	require.NoError(t, err)

	assert.Equal(t, 1, again.Kept, "the pool holds 8, and 7 were in it")
	assert.Equal(t, charges.Held{Shields: 5}, again.Held, "the hand as it is")
	assert.Equal(t, charges.Held{Shields: 5}, hands.Kept(alice), "granted once")
}

func TestThePaymentIsToldToTheAccountsStreamsOnceWithWhatItAdded(t *testing.T) {
	useCase, hands, streams := setUpTelling()
	hands.Keep(alice, charges.Held{SpreadClicks: 7})
	in := pay_usecase.In{Grant: charges.GrantID{15: 1}, Holder: alice, Kind: charges.KindSpreadClicks, Amount: 4}

	_, err := useCase.Execute(t.Context(), in)
	require.NoError(t, err)
	_, err = useCase.Execute(t.Context(), in)
	require.NoError(t, err)

	require.Len(t, streams.told, 1, "a payment told again adds nothing, and tells nothing")
	assert.Equal(t, alice, streams.told[0].holder)
	assert.Equal(t, 1, streams.told[0].gain.Count(charges.KindSpreadClicks), "what the pool kept")
	assert.Equal(t, charges.Held{SpreadClicks: 8}, streams.told[0].gain.After)
}

func TestEachGrantIsPaidOnItsOwn(t *testing.T) {
	useCase, hands := setUp()

	for i := range 2 {
		_, err := useCase.Execute(t.Context(), pay_usecase.In{
			Grant: charges.GrantID{15: byte(i + 1)}, Holder: alice, Kind: charges.KindShields, Amount: 5,
		})
		require.NoError(t, err)
	}

	assert.Equal(t, charges.Held{Shields: 10}, hands.Kept(alice))
}

func TestEachStorageLevelIsGrantedOnceAndEachPurchaseRepeatsItsOwnAnswer(t *testing.T) {
	useCase, hands, streams := setUpTelling()
	hands.Keep(alice, charges.Held{SpreadClicks: 7})
	in := pay_usecase.In{Grant: charges.GrantID{15: 1}, Holder: alice, Kind: charges.KindSpreadClicks, Amount: 1, Capacity: true}
	first, err := useCase.Execute(t.Context(), in)
	require.NoError(t, err)
	assert.Equal(t, 1, first.Kept)
	assert.Equal(t, charges.Held{SpreadClicks: 7, SpreadStorageLevel: 1}, first.Held)
	require.Len(t, streams.told, 1)
	assert.Empty(t, streams.told[0].gain.Paid, "the push updates the hand without a reward")
	assert.Equal(t, first.Held, streams.told[0].gain.After)

	other := in
	other.Grant = charges.GrantID{15: 2}
	for range 2 {
		duplicate, err := useCase.Execute(t.Context(), other)
		require.NoError(t, err)
		assert.Zero(t, duplicate.Kept, "a second purchase must be refunded")
		again, err := useCase.Execute(t.Context(), in)
		require.NoError(t, err)
		assert.Equal(t, first, again)
	}
	assert.Equal(t, first.Held, hands.Kept(alice))
	next := in
	next.Grant, next.Amount = charges.GrantID{15: 3}, 2
	second, err := useCase.Execute(t.Context(), next)
	require.NoError(t, err)
	assert.Equal(t, 2, second.Kept)
	assert.Equal(t, charges.Held{SpreadClicks: 7, SpreadStorageLevel: 2}, second.Held)
	again, err := useCase.Execute(t.Context(), in)
	require.NoError(t, err)
	assert.Equal(t, first.Kept, again.Kept)
	assert.Equal(t, second.Held, again.Held)
}

func TestACallerWithNoAccountIsPaidNothing(t *testing.T) {
	useCase, _ := setUp()

	out, err := useCase.Execute(t.Context(), pay_usecase.In{
		Grant: charges.GrantID{15: 1}, Holder: charges.NoHolder, Kind: charges.KindBomb, Amount: 1,
	})
	require.NoError(t, err)

	assert.Equal(t, pay_usecase.Out{}, out)
}

type failingGrants struct{}

func (failingGrants) Record(context.Context, charges.GrantID, time.Time) (bool, int, error) {
	return false, 0, errors.New("postgres is down")
}

func (failingGrants) Settle(context.Context, charges.GrantID, int) error {
	return errors.New("postgres is down")
}

func TestAGrantThatCannotBeKeptIsNotPaid(t *testing.T) {
	hands := charges.NewMemoryStore()
	streams := &recordingStreams{}
	useCase := pay_usecase.New(cpatomic.FakeTransactioner{}, failingGrants{},
		charges.NewCharges(hands, charges.TestRules), streams, cptime.NewFixedClock(at))

	_, err := useCase.Execute(t.Context(), pay_usecase.In{
		Grant: charges.GrantID{15: 1}, Holder: alice, Kind: charges.KindBomb, Amount: 1,
	})

	require.Error(t, err)
	assert.Equal(t, charges.Held{}, hands.Kept(alice))
	assert.Empty(t, streams.told)
}
