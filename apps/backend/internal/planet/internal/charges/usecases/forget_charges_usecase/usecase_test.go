package forget_charges_usecase_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges/usecases/forget_charges_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func TestForgettingAnAccountRemovesItsChargesAndCapacityTogether(t *testing.T) {
	account := cpsession.AccountID{15: 1}
	holder := charges.Holder(account.String())
	hands := charges.NewMemoryStore()
	held := charges.Held{Shields: 33, ShieldStorageLevel: 1, SpreadStorageLevel: 2}
	hands.Keep(holder, held)
	hands.Keep("other", held)
	forget := forget_charges_usecase.New(hands)
	for range 2 {
		require.NoError(t, forget.Execute(t.Context(), account))
		require.Equal(t, charges.Held{}, hands.Kept(holder))
		require.Equal(t, held, hands.Kept("other"))
	}
}
