//go:build !js || !wasm

// Command simulate replays the offline match with independent click banks.
// CSV is written to stdout so two tuning runs can be compared without a DB.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/lab/simulate/internal/trial"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/lab/terrain"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

func run(args []string, out io.Writer) error {
	plan, err := trial.Parse(args)
	if err != nil {
		return fmt.Errorf("simulation options: %w", err)
	}
	board, err := terrain.Europe()
	if err != nil {
		return fmt.Errorf("open region: %w", err)
	}
	if err := trial.WriteCSV(out, plan.Play(board)); err != nil {
		return fmt.Errorf("run trials: %w", err)
	}
	return nil
}
