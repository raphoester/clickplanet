package use_credit_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/use_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now   = time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	ada   = catalog.AccountID{15: 1}
	bob   = catalog.AccountID{15: 2}
	rouen = grants.FlagTarget("r-k3p9x2ma0b")
)

type paidTime struct {
	paid    []grants.Paid
	refusal error
}

func (p *paidTime) GrantCredited(_ context.Context, paid grants.Paid) error {
	if p.refusal != nil {
		return p.refusal
	}
	p.paid = append(p.paid, paid)
	return nil
}

func setup(t *testing.T, refusal error) (*credits.MemoryStore, *paidTime, *use_credit_usecase.UseCase) {
	t.Helper()
	store := credits.NewMemoryStore()
	credit, err := credits.Granted("coins:1", ada, grants.Month, credits.Coins, now.Add(-time.Hour))
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), credit))
	granted := &paidTime{refusal: refusal}
	return store, granted, use_credit_usecase.New(cptime.NewFixedClock(now), cpatomic.FakeTransactioner{}, store, granted)
}

func in(account catalog.AccountID) use_credit_usecase.In {
	return use_credit_usecase.In{Account: account.String(), Linked: true, Credit: "coins:1", Target: rouen}
}

func TestACreditUsedGrantsItsTimeOnceAndIsKeptUsed(t *testing.T) {
	store, granted, useCase := setup(t, nil)

	require.NoError(t, useCase.Execute(t.Context(), in(ada)))

	assert.Equal(t, []grants.Paid{{
		Grant: "credit:coins:1", Target: rouen, Period: grants.Month, By: ada, OrderedAt: now, At: now,
	}}, granted.paid)
	kept, _ := store.Kept("coins:1")
	assert.True(t, kept.Used)
	assert.Equal(t, now, kept.UsedAt)

	require.ErrorIs(t, useCase.Execute(t.Context(), in(ada)), credits.ErrUsed)
	assert.Len(t, granted.paid, 1)
}

func TestATargetTheRulesRefuseLeavesTheCreditHeld(t *testing.T) {
	store, _, useCase := setup(t, catalog.ErrHeld)

	require.ErrorIs(t, useCase.Execute(t.Context(), in(ada)), catalog.ErrHeld)

	kept, _ := store.Kept("coins:1")
	assert.False(t, kept.Used)
}

func TestOnlyItsSignedInOwnerUsesIt(t *testing.T) {
	_, granted, useCase := setup(t, nil)

	require.ErrorIs(t, useCase.Execute(t.Context(), in(bob)), credits.ErrNotYours)
	guest := in(ada)
	guest.Linked = false
	require.ErrorIs(t, useCase.Execute(t.Context(), guest), submissions.ErrGuest)
	unknown := in(ada)
	unknown.Credit = "coins:2"
	require.ErrorIs(t, useCase.Execute(t.Context(), unknown), credits.ErrUnknownCredit)
	assert.Empty(t, granted.paid)
}

func TestAFailureToGrantIsNoRefusal(t *testing.T) {
	_, _, useCase := setup(t, errors.New("postgres is down"))
	require.Error(t, useCase.Execute(t.Context(), in(ada)))
}
