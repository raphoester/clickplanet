package fish_test

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/fish"
)

const (
	earthRadius = 6_371_000.0
	cells       = 180 * 360
)

func spacingOf(squareMetres float64) float64 {
	return math.Sqrt(squareMetres*2/math.Sqrt(3)) / earthRadius
}

func gridOf(carbon map[int]float32) []byte {
	raw := make([]byte, 0, 4*cells)
	for cell := range cells {
		raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(carbon[cell]))
	}
	return raw
}

func TestAGramOfCarbonIsTenGramsOfFishOfAboutFourteenGramsEach(t *testing.T) {
	oneFishPerSquareMetre := fish.Even(float32(math.Log(1e6) / 10))

	assert.Equal(t, uint64(1_000_000), oneFishPerSquareMetre.Fish([]clicks.Vec3{{X: 1}}, spacingOf(1e6)))
	assert.Equal(t, uint64(3_000_000), oneFishPerSquareMetre.Fish([]clicks.Vec3{{X: 1}, {Y: 1}, {Z: -1}}, spacingOf(1e6)),
		"each point of sea counts the board's area per point")
	assert.Zero(t, oneFishPerSquareMetre.Fish([]clicks.Vec3{}, spacingOf(1e6)))
}

func TestEachPointOfSeaReadsTheCellItIsIn(t *testing.T) {
	brest := 41*360 + 175
	southEast := 179*360 + 359
	biomass, err := fish.BiomassOf(gridOf(map[int]float32{brest: 2, southEast: 5}))
	require.NoError(t, err)
	spacing := spacingOf(math.Log(1e6) / 10 * 1e3)

	assert.Equal(t, uint64(2000), biomass.Fish([]clicks.Vec3{clicks.Pin{Latitude: 48.4, Longitude: -4.6}.Point()}, spacing))
	assert.Equal(t, uint64(5000), biomass.Fish([]clicks.Vec3{clicks.Pin{Latitude: -89.9, Longitude: 179.9}.Point()}, spacing))
	assert.Equal(t, uint64(7000), biomass.Fish([]clicks.Vec3{
		clicks.Pin{Latitude: 48.9, Longitude: -4.1}.Point(),
		clicks.Pin{Latitude: -89.9, Longitude: 179.9}.Point(),
		clicks.Pin{Latitude: 47.5, Longitude: -4.6}.Point(),
	}, spacing), "the cell south of Brest's holds none")
}

func TestAGridOfAnotherSizeOrWithAHoleIsRefused(t *testing.T) {
	_, err := fish.BiomassOf(gridOf(map[int]float32{})[:4*cells-4])
	require.ErrorIs(t, err, fish.ErrNotTheGrid)

	_, err = fish.BiomassOf(gridOf(map[int]float32{7: float32(math.NaN())}))
	require.ErrorIs(t, err, fish.ErrNotTheGrid)
}

func TestTheGridPlanetEmbedsIsFishMIPs(t *testing.T) {
	biomass, err := fish.Embedded()
	require.NoError(t, err)
	milligrams := spacingOf(math.Log(1e6) * 100)

	carbonAt := func(latitude, longitude float64) uint64 {
		return biomass.Fish([]clicks.Vec3{clicks.Pin{Latitude: latitude, Longitude: longitude}.Point()}, milligrams)
	}
	assert.Equal(t, uint64(9456), carbonAt(56.5, 3.5), "the North Sea, in mg C per m²")
	assert.Equal(t, uint64(443), carbonAt(-20.5, -130.5), "the South Pacific's gyre")
	assert.Equal(t, uint64(564), carbonAt(23.5, 12.5), "the Sahara holds the nearest sea's")
}
