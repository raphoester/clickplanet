package forget_mailings_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings/usecases/forget_mailings_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

func TestAForgottenAccountsMailsGoWithItTwiceOrNot(t *testing.T) {
	ada, bob := mailings.AccountID{15: 1}, mailings.AccountID{15: 2}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	store := mailings.NewMemoryStore()
	for i, account := range []mailings.AccountID{ada, bob} {
		sequence := sequences.Start(sequences.SequenceID{15: byte(i)}, account, "flag-waiting", now, now)
		_, err := store.Keep(t.Context(), mailings.New(mailings.MailID{15: byte(i)}, sequence, scenarios.One,
			scenarios.English, nil, now))
		require.NoError(t, err)
	}
	forget := forget_mailings_usecase.New(store)

	require.NoError(t, forget.Execute(t.Context(), ada))
	require.NoError(t, forget.Execute(t.Context(), ada), "told again")

	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, bob, kept[0].Account)
}
