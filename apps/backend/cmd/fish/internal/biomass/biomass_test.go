package biomass_test

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/fish/internal/biomass"
)

var nan = float32(math.NaN())

func surveyOf(years int, values func(year, row, col int) float32) biomass.Survey {
	survey := biomass.Survey{
		Latitudes:  make([]float32, biomass.Rows),
		Longitudes: make([]float32, biomass.Cols),
		Years:      make([][][]float32, years),
	}
	for row := range biomass.Rows {
		survey.Latitudes[row] = 89.5 - float32(row)
	}
	for col := range biomass.Cols {
		survey.Longitudes[col] = float32(col) - 179.5
	}
	for year := range years {
		survey.Years[year] = make([][]float32, biomass.Rows)
		for row := range biomass.Rows {
			survey.Years[year][row] = make([]float32, biomass.Cols)
			for col := range biomass.Cols {
				survey.Years[year][row][col] = values(year, row, col)
			}
		}
	}
	return survey
}

func carbonOf(t *testing.T, grid biomass.Grid, row, col int) float32 {
	t.Helper()
	encoded := grid.Encoded()
	require.Len(t, encoded, 4*biomass.Rows*biomass.Cols)
	return math.Float32frombits(binary.LittleEndian.Uint32(encoded[4*(row*biomass.Cols+col):]))
}

func TestEachCellIsTheMeanOfItsLastTenYears(t *testing.T) {
	grid, err := biomass.GridOf(surveyOf(12, func(year, row, col int) float32 {
		switch {
		case row == 40 && col == 175 && year < 2:
			return 1000
		case row == 40 && col == 175:
			return float32(year)
		case row == 41 && col == 175 && year%2 == 0:
			return nan
		case row == 41 && col == 175:
			return 4
		default:
			return 1
		}
	}))
	require.NoError(t, err)

	assert.InDelta(t, 6.5, carbonOf(t, grid, 40, 175), 1e-6, "years 2 to 11")
	assert.InDelta(t, 4, carbonOf(t, grid, 41, 175), 1e-6, "the years that hold a value")
}

func TestACellTheModelLeavesOutHoldsTheNearestSeas(t *testing.T) {
	grid, err := biomass.GridOf(surveyOf(1, func(_, row, col int) float32 {
		switch {
		case row == 90 && col == 0:
			return 2
		case row == 90 && col == 10:
			return 3
		case row == 0 && col == 100:
			return 5
		default:
			return nan
		}
	}))
	require.NoError(t, err)

	assert.InDelta(t, 2, carbonOf(t, grid, 90, 4), 1e-6)
	assert.InDelta(t, 3, carbonOf(t, grid, 90, 6), 1e-6)
	assert.InDelta(t, 2, carbonOf(t, grid, 91, 358), 1e-6, "across 180°")
	assert.InDelta(t, 5, carbonOf(t, grid, 1, 280), 1e-6, "across the pole")
	assert.InDelta(t, 5, carbonOf(t, grid, 0, 100), 1e-6)
}

func TestTheGridIsWrittenFromTheNorthAndFrom180West(t *testing.T) {
	survey := surveyOf(1, func(_, row, col int) float32 { return float32(row*biomass.Cols + col) })
	for i, j := 0, biomass.Rows-1; i < j; i, j = i+1, j-1 {
		survey.Latitudes[i], survey.Latitudes[j] = survey.Latitudes[j], survey.Latitudes[i]
	}

	grid, err := biomass.GridOf(survey)
	require.NoError(t, err)

	assert.InDelta(t, 179*360, carbonOf(t, grid, 0, 0), 1e-6, "a survey from the south is turned over")
	assert.InDelta(t, 359, carbonOf(t, grid, 179, 359), 1e-6)
}

func TestASurveyNotOnTheOneDegreeGridIsRefused(t *testing.T) {
	survey := surveyOf(1, func(int, int, int) float32 { return 1 })
	survey.Longitudes[3] = 0.25
	_, err := biomass.GridOf(survey)
	require.ErrorIs(t, err, biomass.ErrNotTheGrid)

	_, err = biomass.GridOf(surveyOf(1, func(int, int, int) float32 { return nan }))
	require.ErrorIs(t, err, biomass.ErrNoOcean)

	_, err = biomass.GridOf(surveyOf(0, func(int, int, int) float32 { return 1 }))
	require.ErrorIs(t, err, biomass.ErrNoYears)
}
