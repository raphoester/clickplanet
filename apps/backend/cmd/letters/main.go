package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/raphoester/clickplanet.lol-backend/cmd/letters/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/cmd/letters/internal/typefaces"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	config, err := flags.Parse(args)
	if err != nil {
		return err //nolint:wrapcheck // the flags already say how to call the command.
	}
	fonts, err := typefaces.Fetch(ctx, config.Fonts)
	if err != nil {
		return fmt.Errorf("failed to gather the fonts: %w", err)
	}
	painted, err := os.ReadFile(config.Painted)
	if err != nil {
		return fmt.Errorf("failed to read the letters painted on the map: %w", err)
	}
	model, err := vandalsquad.TrainLetters(fonts, painted, config.Lesson, func(epoch int, loss float64) {
		_, _ = fmt.Fprintf(out, "pass %d: loss %.3f\n", epoch+1, loss)
	})
	if err != nil {
		return fmt.Errorf("failed to train the network: %w", err)
	}
	if err := os.WriteFile(config.Out, model, 0o644); err != nil { //nolint:gosec // the model, committed.
		return fmt.Errorf("failed to write the model: %w", err)
	}
	return nil
}
