package purchases_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
)

type keeper struct {
	asked []purchases.Grant
	kept  uint32
}

func (k *keeper) Grant(_ context.Context, grant purchases.Grant) (uint32, error) {
	k.asked = append(k.asked, grant)
	return k.kept, nil
}

func TestEachItemGoesToTheModuleThatKeepsIt(t *testing.T) {
	charges, freezes := &keeper{kept: 2}, &keeper{kept: 1}
	keepers := purchases.NewKeepers(charges, freezes)

	kept, err := keepers.Grant(t.Context(), purchases.Grant{Item: "mine", Quantity: 2})
	require.NoError(t, err)
	assert.Equal(t, uint32(2), kept)
	kept, err = keepers.Grant(t.Context(), purchases.Grant{Item: offers.StreakFreeze, Quantity: 1})
	require.NoError(t, err)
	assert.Equal(t, uint32(1), kept)

	assert.Equal(t, []purchases.Grant{{Item: "mine", Quantity: 2}}, charges.asked)
	assert.Equal(t, []purchases.Grant{{Item: offers.StreakFreeze, Quantity: 1}}, freezes.asked)
}
