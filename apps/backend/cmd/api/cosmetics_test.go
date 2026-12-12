package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconfigs"
)

func TestCosmeticSalesAreOffInEveryShippedConfig(t *testing.T) {
	for _, path := range []string{"example.yaml", "../../../../deploy/backend.yaml"} {
		var c Config
		require.NoError(t, cpconfigs.Load(&c, cpconfigs.FromFile(path)))
		assert.False(t, c.Shop.Cosmetics.Enabled, path)
		assert.Empty(t, c.Shop.Cosmetics.Offers, path)
	}
	live := productionConfig(t)
	assert.False(t, live.Shop.Cosmetics.Enabled)
	assert.Empty(t, live.Shop.Cosmetics.Offers)
}
