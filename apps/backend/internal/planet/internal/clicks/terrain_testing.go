//go:build testing

package clicks

import "github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"

type NoSea = cpterrain.NoSea

var (
	GroundOf              = cpterrain.GroundOf
	GroundWith            = cpterrain.GroundWith
	NamedGround           = cpterrain.NamedGround
	GroundOfProvinces     = cpterrain.GroundOfProvinces
	LinkedGround          = cpterrain.LinkedGround
	PlacedGround          = cpterrain.PlacedGround
	NewGround             = cpterrain.NewGround
	NewGeography          = cpterrain.NewGeography
	NewBorders            = cpterrain.NewBorders
	NewBridges            = cpterrain.NewBridges
	NewCapitals           = cpterrain.NewCapitals
	NewProvinces          = cpterrain.NewProvinces
	ProvincesOf           = cpterrain.ProvincesOf
	ProvincesOfLandmasses = cpterrain.ProvincesOfLandmasses
)
