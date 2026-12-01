package player_forgotten_subscriber_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers/player_forgotten_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/inmemory_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/forget_wallet_usecase"
)

func TestAForgottenPlayersCoinsAreForgotten(t *testing.T) {
	store := inmemory_wallet_store.New()
	account := wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	granted, entry, err := wallets.New(account).Granted(wallets.EntryID(uuid.New()), 5, wallets.Operator{}, "why", time.Now())
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), granted, entry))

	require.NoError(t, player_forgotten_subscriber.New(forget_wallet_usecase.New(store)).Handle(t.Context(),
		&playerv1.PlayerForgotten{AccountId: account.String()}))

	assert.Empty(t, store.Entries())
}
