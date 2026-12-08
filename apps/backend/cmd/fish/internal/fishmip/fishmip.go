package fishmip

import (
	"errors"
	"fmt"
	"math"

	"github.com/batchatco/go-native-netcdf/netcdf"
	"github.com/batchatco/go-native-netcdf/netcdf/api"

	"github.com/raphoester/clickplanet.lol-backend/cmd/fish/internal/biomass"
)

const missingAbove = 1e19

var ErrShape = errors.New("not the shape of FishMIP's tcb")

func Read(path string) (biomass.Survey, error) {
	file, err := netcdf.Open(path)
	if err != nil {
		return biomass.Survey{}, fmt.Errorf("failed to open %s: %w", path, err)
	}
	defer file.Close()

	latitudes, err := valuesOf[[]float32](file, "lat")
	if err != nil {
		return biomass.Survey{}, err
	}
	longitudes, err := valuesOf[[]float32](file, "lon")
	if err != nil {
		return biomass.Survey{}, err
	}
	years, err := valuesOf[[][][]float32](file, "tcb")
	if err != nil {
		return biomass.Survey{}, err
	}
	for _, year := range years {
		for _, row := range year {
			for i, value := range row {
				if value > missingAbove {
					row[i] = float32(math.NaN())
				}
			}
		}
	}
	return biomass.Survey{Latitudes: latitudes, Longitudes: longitudes, Years: years}, nil
}

func valuesOf[T any](file api.Group, name string) (T, error) {
	var none T
	variable, err := file.GetVariable(name)
	if err != nil {
		return none, fmt.Errorf("failed to read %s: %w", name, err)
	}
	values, ok := variable.Values.(T)
	if !ok {
		return none, fmt.Errorf("%w: %s holds %T", ErrShape, name, variable.Values)
	}
	return values, nil
}
