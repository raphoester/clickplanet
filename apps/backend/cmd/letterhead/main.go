// Command letterhead writes a mail of each shape the letterhead draws, and mails them to one address to look at in real
// mail clients (docs/shared.md).
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/cmd/letterhead/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/cmd/letterhead/internal/samples"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Getenv("CLOUDFLARE_EMAIL_TOKEN"), os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, token string, out io.Writer) error {
	config, err := flags.Parse(args, token)
	if err != nil {
		return err //nolint:wrapcheck // the flags already say how to call the command.
	}
	all, err := samples.All()
	if err != nil {
		return fmt.Errorf("failed to write the samples: %w", err)
	}
	files, err := samples.Write(config.Out, all)
	if err != nil {
		return fmt.Errorf("failed to keep the samples: %w", err)
	}
	for _, file := range files {
		_, _ = fmt.Fprintln(out, file)
	}
	if config.To == "" {
		return nil
	}
	mailer, err := cpmail.NewCloudflare(config.Cloudflare, cpmail.CloudflareAPI, &http.Client{Timeout: 30 * time.Second})
	if err != nil {
		return fmt.Errorf("failed to reach cloudflare: %w", err)
	}
	ids, err := samples.Send(ctx, mailer, config.From, config.To, all)
	for _, id := range ids {
		_, _ = fmt.Fprintf(out, "sent %s\n", id.Header())
	}
	if err != nil {
		return fmt.Errorf("failed to mail the samples: %w", err)
	}
	return nil
}
