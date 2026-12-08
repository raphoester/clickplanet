package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/raphoester/countryclicker-backend/internal/guests"
	"github.com/raphoester/countryclicker-backend/internal/matches"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconfigs"
)

type Config struct {
	HTTPServer cpbootstrap.ServerConfig

	// Who plays: a guest, named by the token its page keeps.
	Guests guests.Config

	// The game: rooms, bots, clicks and results, in memory.
	Matches matches.Config
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	config, err := loadConfig()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	return cpbootstrap.Run(ctx, cpbootstrap.Options{
		Server:  config.HTTPServer,
		Logger:  logger,
		Modules: describeModules(config),
	})
}

func describeModules(config Config) []cpbootstrap.Module {
	guestsModule := guests.New(config.Guests)
	return []cpbootstrap.Module{
		guestsModule.Bootstrap(),
		matches.New(config.Matches, guestsModule.Callers()).Bootstrap(),
	}
}

func loadConfig() (Config, error) {
	var config Config
	if err := cpconfigs.Load(&config, cpconfigs.FromFlag()); err != nil {
		return Config{}, fmt.Errorf("failed reading config: %w", err)
	}

	return config, nil
}

func (c Config) Validate() error {
	return errors.Join(
		c.HTTPServer.Validate(),
		c.Guests.Validate(),
		c.Matches.Validate(),
	)
}
