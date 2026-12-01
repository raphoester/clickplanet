package fish

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

const (
	rows, cols            = 180, 360
	earthRadiusMetres     = 6_371_000.0
	wetGramsPerCarbonGram = 10.0
)

var meanFishGrams = math.Log(1e6)

//go:embed biomass.bin
var embedded []byte

var ErrNotTheGrid = errors.New("not the 1° grid of the fish biomass")

type Biomass struct {
	carbon []float32
}

func Embedded() (Biomass, error) {
	return BiomassOf(embedded)
}

func BiomassOf(raw []byte) (Biomass, error) {
	if len(raw) != 4*rows*cols {
		return Biomass{}, fmt.Errorf("%w: %d bytes, not %d", ErrNotTheGrid, len(raw), 4*rows*cols)
	}
	carbon := make([]float32, rows*cols)
	for i := range carbon {
		carbon[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
		if math.IsNaN(float64(carbon[i])) || carbon[i] < 0 {
			return Biomass{}, fmt.Errorf("%w: cell %d holds %v", ErrNotTheGrid, i, carbon[i])
		}
	}
	return Biomass{carbon: carbon}, nil
}

func (b Biomass) Fish(sea []clicks.Vec3, spacing float64) uint64 {
	carbon := 0.0
	for _, point := range sea {
		carbon += float64(b.carbon[cellOf(clicks.PinOf(point))])
	}
	side := spacing * earthRadiusMetres
	area := math.Sqrt(3) / 2 * side * side
	return uint64(math.Round(carbon * area * wetGramsPerCarbonGram / meanFishGrams))
}

func cellOf(pin clicks.Pin) int {
	row := min(rows-1, max(0, int(math.Floor(90-pin.Latitude))))
	col := min(cols-1, max(0, int(math.Floor(pin.Longitude+180))))
	return row*cols + col
}
