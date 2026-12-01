package main

import (
	"fmt"
	"os"

	"github.com/raphoester/clickplanet.lol-backend/cmd/fish/internal/biomass"
	"github.com/raphoester/clickplanet.lol-backend/cmd/fish/internal/fishmip"
	"github.com/raphoester/clickplanet.lol-backend/cmd/fish/internal/flags"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	config, err := flags.Parse(args)
	if err != nil {
		return err //nolint:wrapcheck // the flags already say how to call the command.
	}
	survey, err := fishmip.Read(config.In)
	if err != nil {
		return fmt.Errorf("failed to read FishMIP's file: %w", err)
	}
	grid, err := biomass.GridOf(survey)
	if err != nil {
		return fmt.Errorf("failed to build the grid: %w", err)
	}
	if err := os.WriteFile(config.Out, grid.Encoded(), 0o644); err != nil { //nolint:gosec // the grid, committed.
		return fmt.Errorf("failed to write the grid: %w", err)
	}
	return nil
}
