package biomass

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
)

const (
	Rows  = 180
	Cols  = 360
	years = 10
)

var (
	ErrNotTheGrid = errors.New("not FishMIP's 1° grid")
	ErrNoYears    = errors.New("no year in the survey")
	ErrNoOcean    = errors.New("no cell holds a value")
)

type Survey struct {
	Latitudes  []float32
	Longitudes []float32
	Years      [][][]float32
}

type Grid struct {
	carbon []float32
}

func GridOf(survey Survey) (Grid, error) {
	rows, err := indexesOf(survey.Latitudes, Rows, func(latitude float64) float64 { return 89.5 - latitude })
	if err != nil {
		return Grid{}, fmt.Errorf("the latitudes: %w", err)
	}
	cols, err := indexesOf(survey.Longitudes, Cols, func(longitude float64) float64 { return longitude + 179.5 })
	if err != nil {
		return Grid{}, fmt.Errorf("the longitudes: %w", err)
	}
	if len(survey.Years) == 0 {
		return Grid{}, ErrNoYears
	}

	carbon := make([]float32, Rows*Cols)
	for i := range carbon {
		carbon[i] = float32(math.NaN())
	}
	last := survey.Years[max(0, len(survey.Years)-years):]
	for i, row := range rows {
		for j, col := range cols {
			carbon[row*Cols+col] = meanOf(last, i, j)
		}
	}
	return filled(carbon)
}

func (g Grid) Encoded() []byte {
	out := make([]byte, 0, 4*len(g.carbon))
	for _, value := range g.carbon {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(value))
	}
	return out
}

func indexesOf(centres []float32, count int, index func(float64) float64) ([]int, error) {
	if len(centres) != count {
		return nil, fmt.Errorf("%w: %d cells, not %d", ErrNotTheGrid, len(centres), count)
	}
	seen := make([]bool, count)
	indexes := make([]int, count)
	for i, centre := range centres {
		at := index(float64(centre))
		k := int(math.Round(at))
		if math.Abs(at-float64(k)) > 1e-3 || k < 0 || k >= count || seen[k] {
			return nil, fmt.Errorf("%w: a cell at %v", ErrNotTheGrid, centre)
		}
		seen[k], indexes[i] = true, k
	}
	return indexes, nil
}

func meanOf(years [][][]float32, row, col int) float32 {
	sum, count := 0.0, 0
	for _, year := range years {
		if value := year[row][col]; !math.IsNaN(float64(value)) {
			sum += float64(value)
			count++
		}
	}
	if count == 0 {
		return float32(math.NaN())
	}
	return float32(sum / float64(count))
}

func filled(carbon []float32) (Grid, error) {
	var ocean []int
	var centres [][3]float64
	for cell, value := range carbon {
		if !math.IsNaN(float64(value)) {
			ocean, centres = append(ocean, cell), append(centres, centreOf(cell))
		}
	}
	if len(ocean) == 0 {
		return Grid{}, ErrNoOcean
	}

	grid := Grid{carbon: slices.Clone(carbon)}
	for cell, value := range carbon {
		if !math.IsNaN(float64(value)) {
			continue
		}
		at := centreOf(cell)
		nearest, closest := ocean[0], -2.0
		for k, centre := range centres {
			if along := dot(at, centre); along > closest {
				nearest, closest = ocean[k], along
			}
		}
		grid.carbon[cell] = carbon[nearest]
	}
	return grid, nil
}

func centreOf(cell int) [3]float64 {
	latitude := (89.5 - float64(cell/Cols)) * math.Pi / 180
	longitude := (float64(cell%Cols) - 179.5) * math.Pi / 180
	return [3]float64{
		math.Cos(latitude) * math.Cos(longitude),
		math.Sin(latitude),
		math.Cos(latitude) * math.Sin(longitude),
	}
}

func dot(a, b [3]float64) float64 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}
