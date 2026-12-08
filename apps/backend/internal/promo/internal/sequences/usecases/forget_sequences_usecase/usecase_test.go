package forget_sequences_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences/usecases/forget_sequences_usecase"
)

func TestAForgottenAccountsSequencesGoWithItTwiceOrNot(t *testing.T) {
	ada, bob := sequences.AccountID{15: 1}, sequences.AccountID{15: 2}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	store := sequences.NewMemoryStore()
	require.NoError(t, store.Save(t.Context(), sequences.Start(sequences.SequenceID{15: 1}, ada, "flag-waiting", now, now)))
	require.NoError(t, store.Save(t.Context(), sequences.Start(sequences.SequenceID{15: 2}, bob, "flag-waiting", now, now)))
	forget := forget_sequences_usecase.New(store)

	require.NoError(t, forget.Execute(t.Context(), ada))
	require.NoError(t, forget.Execute(t.Context(), ada), "told again")
	require.NoError(t, forget.Execute(t.Context(), sequences.AccountID{15: 3}), "an account promo never mailed")

	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, bob, kept[0].Account)
}
