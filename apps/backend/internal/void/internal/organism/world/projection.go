package world

import "github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"

type MapVersion struct {
	Epoch uint32
	Seq   uint64
}

type TileSnapshot struct {
	ID              uint32
	Settled, Locked bool
	Shields         int
}

type Target struct {
	Opening MapVersion
	Tile    uint32
	Born    int
}

type Change struct {
	Opening                 MapVersion
	Origin, Spore           uint32
	ExtraSpores             []uint32
	Migration               organism.Flight
	SeedWindow              organism.SeedWindow
	Colonies                []uint32
	SporeIn, Counter        int
	Area, Hearts, Remaining int
	Paused                  bool
	Cells                   []organism.Tissue
	Freed                   []uint32
	RoutesChanged           bool
	Filaments               []organism.Filament
}
