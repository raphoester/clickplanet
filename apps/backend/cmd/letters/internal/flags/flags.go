package flags

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad"
)

const usage = `usage:
  letters [-out internal/vandalsquad/internal/letters/model.bin] [-painted <letters.json>] [-fonts <folder>] [-epochs 10] [-letters 186000] [-seed 1]

Trains the network the vandal squad reads the letters painted on the map with, on letters drawn for it: the Go fonts
and the Google fonts it fetches into -fonts once, each letter thinned to one-tile strokes or drawn a few pixels tall,
painted on a hex grid as a player paints, and on the letters players painted on the map (-painted), but those held
out to measure it. Writes the model to -out. Then go test ./internal/vandalsquad/internal/letters
says how many of the real letters it reads.`

var ErrArguments = errors.New("wrong arguments")

type Config struct {
	Out     string
	Fonts   string
	Painted string
	Lesson  vandalsquad.Lesson
}

func Parse(args []string) (Config, error) {
	config := Config{Lesson: vandalsquad.Lesson{Batch: 256, Workers: runtime.NumCPU()}}
	set := flag.NewFlagSet("letters", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.StringVar(&config.Out, "out", "internal/vandalsquad/internal/letters/model.bin", "the model written")
	set.StringVar(&config.Painted, "painted", "internal/vandalsquad/internal/letters/testdata/letters.json",
		"the letters players painted on the map, read by a person")
	set.StringVar(&config.Fonts, "fonts", filepath.Join(os.TempDir(), "clickplanet-letter-fonts"), "the fonts' folder")
	set.IntVar(&config.Lesson.Epochs, "epochs", 10, "the passes")
	set.IntVar(&config.Lesson.Letters, "letters", 186000, "the letters drawn each pass")
	set.Uint64Var(&config.Lesson.Seed, "seed", 1, "the seed of every draw")
	if err := set.Parse(args); err != nil {
		return Config{}, misused(err)
	}
	if set.NArg() > 0 || config.Lesson.Epochs < 1 || config.Lesson.Letters < config.Lesson.Batch {
		return Config{}, misused(nil)
	}
	return config, nil
}

func misused(err error) error {
	if err != nil {
		return fmt.Errorf("%w: %w\n%s", ErrArguments, err, usage)
	}
	return fmt.Errorf("%w\n%s", ErrArguments, usage)
}
