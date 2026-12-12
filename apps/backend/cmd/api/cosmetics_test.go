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
	type product struct {
		amount uint32
		items  map[string]string
	}
	approved := map[string]product{
		"nameplate.aurora": {299, map[string]string{"nameplate.aurora": "frame"}},
		"nameplate.solar":  {299, map[string]string{"nameplate.solar": "frame"}},
		"nameplate.tidal":  {299, map[string]string{"nameplate.tidal": "frame"}},
		"frame.orbit":      {299, map[string]string{"frame.orbit": "frame"}},
		"pack.pl":          {400, map[string]string{"frame.pl": "frame", "emotes.pl": "emote_pack"}},
		"emotes.rivals":    {199, map[string]string{"emotes.rivals": "emote_pack"}},
	}
	got := make(map[string]product)
	for _, offer := range sales.Offers {
		assert.Equal(t, "eur", offer.Currency)
		items := make(map[string]string)
		for _, item := range offer.Items {
			items[string(item.ItemID)] = string(item.Slot)
		}
		got[string(offer.ProductID)] = product{offer.Amount, items}
	}
	assert.Equal(t, approved, got)
}
