package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/clips"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/display"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/flags"
)

var (
	errUnsent         = errors.New("a clip was not scheduled")
	errUnknownCommand = errors.New("no such command")
	errEvaluation     = errors.New("one or more clip evaluations failed")
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()

	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	parsed, err := flags.Parse(args)
	if err != nil {
		return err //nolint:wrapcheck // the flags already say how to call the command.
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{}))

	return runCommand(ctx, parsed, out, logger)
}

func runCommand(ctx context.Context, parsed flags.Config, out io.Writer, logger *slog.Logger) error {
	switch parsed.Command {
	case flags.Fetch:
		return fetch(ctx, parsed, logger)
	case flags.Choose:
		return choose(ctx, parsed, out, logger)
	case flags.Schedule:
		return schedule(ctx, parsed, out, logger)
	case flags.Edit:
		return edit(ctx, parsed, out, logger)
	case flags.Eval:
		return evaluate(ctx, parsed, out)
	case flags.Bench:
		return bench(ctx, parsed, out)
	default:
		return fmt.Errorf("%w: %q", errUnknownCommand, parsed.Command)
	}
}

func fetch(ctx context.Context, parsed flags.Config, logger *slog.Logger) error {
	files := clips.FetchFiles{
		Replay: parsed.ReplayFile, Turn: parsed.TurnFile, Round: parsed.RoundFile, Cast: parsed.CastFile, History: parsed.HistoryFile,
		FlagList: parsed.FlagListFile,
	}
	if err := clips.Fetch(ctx, files, parsed.Job, logger); err != nil {
		return fmt.Errorf("failed to fetch the replay: %w", err)
	}
	return nil
}

func choose(ctx context.Context, parsed flags.Config, out io.Writer, logger *slog.Logger) error {
	choice, err := clips.Choose(ctx, parsed.FindingsFile, parsed.Job, logger)
	if err != nil {
		return fmt.Errorf("failed to choose the clips of the run: %w", err)
	}
	if err := display.Editorial(parsed.SummaryFile, choice); err != nil {
		return err //nolint:wrapcheck // the display already named what it could not write.
	}
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		display.ModelWarnings(os.Stderr, choice)
	}
	return display.Picks(out, choice.Chosen) //nolint:wrapcheck // the display already named what it could not write.
}

func edit(ctx context.Context, parsed flags.Config, out io.Writer, logger *slog.Logger) error {
	trial, err := clips.Edit(ctx, parsed.FindingsFile, parsed.PromptOnly, parsed.Job, logger)
	if err != nil {
		return fmt.Errorf("failed to try the editor: %w", err)
	}
	return display.Trial(out, trial, parsed.PromptOnly) //nolint:wrapcheck // the display already named what it could not write.
}

func evaluate(ctx context.Context, parsed flags.Config, out io.Writer) error {
	results, err := clips.Evaluate(ctx, parsed.FindingsFile, parsed.HistoryFile, parsed.Job, parsed.Models)
	if err != nil {
		return fmt.Errorf("failed to evaluate the clips: %w", err)
	}
	if err := display.Evaluations(out, results); err != nil {
		return fmt.Errorf("failed to display the evaluations: %w", err)
	}
	for _, result := range results {
		if result.Failed() {
			return errEvaluation
		}
	}
	return nil
}

func schedule(ctx context.Context, parsed flags.Config, out io.Writer, logger *slog.Logger) error {
	report, err := clips.Schedule(ctx, parsed.ClipsFolder, parsed.Job, logger)
	if err != nil {
		return fmt.Errorf("failed to schedule the clips of the run: %w", err)
	}

	scheduled, err := display.Report(parsed.SummaryFile, out, report)
	if err != nil {
		return err //nolint:wrapcheck // the display already named what it could not write.
	}
	if !scheduled {
		return errUnsent
	}
	return nil
}

func bench(ctx context.Context, parsed flags.Config, out io.Writer) error {
	round, err := clips.Bench(ctx, parsed.FindingsFile, parsed.Round)
	if err != nil {
		return fmt.Errorf("failed to make the bench's round: %w", err)
	}
	if err := display.Bench(parsed.BenchFile, out, round); err != nil {
		return fmt.Errorf("failed to save the bench: %w", err)
	}
	if round.Editorial.Failed != "" {
		return fmt.Errorf("the bench editor failed: %s", round.Editorial.Failed)
	}
	for _, entry := range round.Entries {
		if entry.Failed == "" {
			return nil
		}
	}
	return errors.New("the bench has no scripts to voice")
}
