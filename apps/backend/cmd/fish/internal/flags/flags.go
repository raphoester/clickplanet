package flags

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

const usage = `usage:
  fish -in <tcb.nc4> [-out internal/planet/internal/fish/biomass.bin]

Reads FishMIP's map of the fish biomass (the macroecological model's tcb, in g C per m², one map a year on a 1° grid),
takes the mean of its last 10 years in each cell, gives each cell the model leaves out the value of the nearest cell
it holds, and writes the grid planet embeds to -out.`

var ErrArguments = errors.New("wrong arguments")

type Config struct {
	In  string
	Out string
}

func Parse(args []string) (Config, error) {
	var config Config
	set := flag.NewFlagSet("fish", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.StringVar(&config.In, "in", "", "FishMIP's NetCDF file")
	set.StringVar(&config.Out, "out", "internal/planet/internal/fish/biomass.bin", "the grid written")
	if err := set.Parse(args); err != nil {
		return Config{}, fmt.Errorf("%w: %w\n%s", ErrArguments, err, usage)
	}
	if set.NArg() > 0 || config.In == "" {
		return Config{}, fmt.Errorf("%w\n%s", ErrArguments, usage)
	}
	return config, nil
}
