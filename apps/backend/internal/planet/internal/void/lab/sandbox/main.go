// Command sandbox runs only the practice APIs on a random loopback port.
// No production listeners, accounts or stores are initialised.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/sandbox/internal/local"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/terrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	cancel()
	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	assets, err := local.Load(args)
	if err != nil {
		return fmt.Errorf("load rehearsal assets: %w", err)
	}
	area, err := terrain.Europe()
	if err != nil {
		return fmt.Errorf("read earth-2: %w", err)
	}
	room := rehearsal.New(func() (*lab.Area, error) { return area, nil })
	if err := local.Serve(ctx, assets, room); err != nil {
		return fmt.Errorf("run local rehearsal: %w", err)
	}
	return nil
}
