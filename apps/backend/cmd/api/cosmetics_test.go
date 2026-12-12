package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconfigs"
)

func TestCosmeticSalesAreOffInExampleAndLocalConfigs(t *testing.T) {
	for _, path := range []string{"example.yaml", "../../../../deploy/backend.yaml"} {
		var c Config
		require.NoError(t, cpconfigs.Load(&c, cpconfigs.FromFile(path)))
		assert.False(t, c.Shop.Cosmetics.Enabled, path)
		assert.False(t, c.Shop.Cosmetics.LiveMode, path)
		assert.Empty(t, c.Shop.Cosmetics.Offers, path)
	}
}

func TestProductionCosmeticSalesUseTheApprovedLiveCatalog(t *testing.T) {
	config := productionConfig(t).Shop
	require.NoError(t, config.Validate())
	sales := config.Cosmetics
	if !sales.Enabled && len(sales.Offers) == 0 {
		return // Deployment can pause sales and remove the catalog.
	}
	require.True(t, sales.LiveMode)
	approved := map[string]uint32{
		"nameplate.aurora": 299, "nameplate.solar": 299, "nameplate.tidal": 299,
		"pack.pl": 499, "emotes.rivals": 199, "frame.orbit": 299,
	}
	got := make(map[string]uint32)
	for _, offer := range sales.Offers {
		assert.Equal(t, "eur", offer.Currency)
		got[string(offer.ProductID)] = offer.Amount
	}
	assert.Equal(t, approved, got)
}
