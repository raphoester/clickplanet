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
	type item struct{ id, slot string }
	type product struct {
		amount  uint32
		country string
		items   []item
	}
	approved := map[string]product{
		"nameplate.aurora": {299, "", []item{{"nameplate.aurora", "frame"}}},
		"nameplate.solar":  {299, "", []item{{"nameplate.solar", "frame"}}},
		"nameplate.tidal":  {299, "", []item{{"nameplate.tidal", "frame"}}},
		"frame.orbit":      {299, "", []item{{"frame.orbit", "frame"}}},
		"pack.pl":          {500, "pl", []item{{"frame.pl", "frame"}, {"emotes.pl", "emote_pack"}, {"effect.pl", "effect"}}},
		"pack.pw":          {500, "pw", []item{{"frame.pw", "frame"}, {"emotes.pw", "emote_pack"}, {"effect.pw", "effect"}}},
		"pack.void":        {500, "", []item{{"frame.void", "frame"}, {"emotes.void", "emote_pack"}, {"effect.void", "effect"}}},
		"emotes.rivals":    {199, "", []item{{"emotes.rivals", "emote_pack"}}},
	}
	require.Len(t, sales.Offers, len(approved))
	got := make(map[string]product)
	for _, offer := range sales.Offers {
		if offer.ProductID == "pack.void" {
			assert.True(t, offer.WalletOnly)
			assert.Empty(t, offer.PriceID)
		} else {
			assert.False(t, offer.WalletOnly)
			assert.NotEmpty(t, offer.PriceID)
		}
		assert.Equal(t, "eur", offer.Currency)
		assert.Empty(t, offer.Season)
		assert.True(t, offer.StartsAt.IsZero())
		assert.True(t, offer.EndsAt.IsZero())
		items := make([]item, 0, len(offer.Items))
		for _, i := range offer.Items {
			items = append(items, item{string(i.ItemID), string(i.Slot)})
		}
		got[string(offer.ProductID)] = product{offer.Amount, offer.Country, items}
	}
	assert.Equal(t, approved, got)
}
