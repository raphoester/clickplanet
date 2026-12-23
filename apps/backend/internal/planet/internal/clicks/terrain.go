package clicks

import "github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"

// A tile's position and neighbours belong to the board. The map in play and
// temporary seats belong to Planet.
type (
	BoardName      = cpterrain.BoardName
	Ground         = cpterrain.Ground
	Geography      = cpterrain.Geography
	GeographyStats = cpterrain.GeographyStats
	Borders        = cpterrain.Borders
	LandmassID     = cpterrain.LandmassID
	CountrySize    = cpterrain.CountrySize
	ProvinceID     = cpterrain.ProvinceID
	Provinces      = cpterrain.Provinces
	Bridges        = cpterrain.Bridges
	Capital        = cpterrain.Capital
	Capitals       = cpterrain.Capitals
	Landfall       = cpterrain.Landfall
	Sea            = cpterrain.Sea
	Shore          = cpterrain.Shore
	Vec3           = cpterrain.Vec3
	Edge           = cpterrain.Edge
	Pin            = cpterrain.Pin
	Pinned         = cpterrain.Pinned
)

const (
	MaxDegree  = cpterrain.MaxDegree
	NoLandmass = cpterrain.NoLandmass
	NoProvince = cpterrain.NoProvince
)

func NoBorders() *Borders     { return cpterrain.NoBorders() }
func NoProvinces() *Provinces { return cpterrain.NoProvinces() }
func PinOf(point Vec3) Pin    { return cpterrain.PinOf(point) }

// StartTile is a tile an arena's map starts with: a capital, held by its country, with its shields.
type StartTile struct {
	Tile    uint32
	Country string
	Shields int
}
