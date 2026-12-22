// Package trial runs matched experiments on the offline match. The same
// seed is intentionally used at each setting, including the pilot schedule.
package trial

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
)

type Plan struct {
	Players, Efforts      []int
	Tactics               []lab.Tactics
	Patterns              []lab.Pattern
	Scenario              lab.Scenario
	Rules                 organism.Rules
	Settings              organism.Settings
	Seed, Runs, Seconds   int
	Opening               int
	RetuneAfter, RetuneTo int
}

func Parse(args []string) (Plan, error) {
	p := Plan{Rules: organism.DefaultRules(), Settings: organism.DefaultSettings()}
	flags := flag.NewFlagSet("simulate", flag.ContinueOnError)
	flags.IntVar(&p.Runs, "runs", 3, "independent seeds per setting")
	flags.IntVar(&p.Seconds, "seconds", 480, "maximum duration per trial")
	flags.IntVar(&p.Seed, "seed", 1, "first seed")
	flags.IntVar(&p.Opening, "hearts", 3, "campaign opening, 3 to 6 mature hearts")
	flags.BoolVar(&p.Settings.Automatic, "auto", true, "enable outbreak responses")
	flags.IntVar(&p.Settings.Strength, "strength", 100, "outbreak strength as a percent, 50 to 200")
	retune := flags.String("retune", "", "one operator change at SECONDS=POWER after combat opens, e.g. 6=200")
	flags.Float64Var(&p.Rules.Share, "income", p.Rules.Share, "energy per click at typical power")
	flags.Float64Var(&p.Rules.Typical, "typical", p.Rules.Typical, "reference clicks per second")
	players := flags.String("players", "5,12,25", "numbers of active players, 0 to 25")
	effort := flags.String("effort", "20,40,60", "percent of bursts or visits aimed at the Void")
	styles := flags.String("style", "mixed", "comma-separated tactics: scattered, mixed, focused")
	patterns := flags.String("pattern", "steady", "comma-separated spending patterns: steady, sessions, rally")
	scene := flags.String("scenario", "campaign", "contact, artery, embryo, campaign, channel or outbreak")
	if err := flags.Parse(args); err != nil {
		return Plan{}, fmt.Errorf("parse flags: %w", err)
	}
	if p.Runs < 1 || p.Seconds < 1 || p.Seed < 0 || flags.NArg() != 0 {
		return Plan{}, errors.New("expected a positive run count and duration, non-negative seed and no positional arguments")
	}
	if p.Opening < 3 || p.Opening > 6 {
		return Plan{}, errors.New("expected 3 to 6 campaign hearts")
	}
	var err error
	if p.Players, err = numbers(*players, 25); err != nil {
		return Plan{}, fmt.Errorf("players: %w", err)
	}
	if p.Efforts, err = numbers(*effort, 100); err != nil {
		return Plan{}, fmt.Errorf("effort: %w", err)
	}
	for _, s := range strings.Split(*styles, ",") {
		p.Tactics = append(p.Tactics, lab.Tactics(strings.TrimSpace(s)))
	}
	for _, s := range strings.Split(*patterns, ",") {
		p.Patterns = append(p.Patterns, lab.Pattern(strings.TrimSpace(s)))
	}
	p.Scenario = lab.Scenario(*scene)
	if p.Scenario.Regulated() {
		incomeSet := false
		flags.Visit(func(f *flag.Flag) {
			if f.Name == "income" {
				incomeSet = true
			}
		})
		if !incomeSet {
			p.Rules.Share = organism.OutbreakRules().Share
		}
	}
	if p.Settings.Strength < 50 || p.Settings.Strength > 200 || (!p.Scenario.Regulated() && p.Settings != organism.DefaultSettings()) {
		return Plan{}, organism.ErrSettings
	}
	wave := 0
	if p.Scenario == lab.Outbreak {
		wave = int(organism.OpeningBeats * organism.Period.Seconds())
	}
	if p.Seconds < wave {
		return Plan{}, errors.New("duration must cover the entire eruption")
	}
	if *retune != "" {
		when, power, _ := strings.Cut(*retune, "=")
		delay, timeErr := strconv.Atoi(when)
		strength, powerErr := strconv.Atoi(power)
		if !p.Scenario.Regulated() || timeErr != nil || powerErr != nil || delay < 1 || delay >= p.Seconds-wave || strength < 50 || strength > 200 {
			return Plan{}, errors.New("retune needs an outbreak or channel, a second during combat and power between 50 and 200")
		}
		p.RetuneAfter, p.RetuneTo = delay, strength
	}
	return p, nil
}

func numbers(s string, limit int) ([]int, error) {
	items := strings.Split(s, ",")
	out := make([]int, 0, len(items))
	for _, item := range items {
		n, err := strconv.Atoi(strings.TrimSpace(item))
		if err != nil || n < 0 || n > limit {
			return nil, fmt.Errorf("expected 0 to %d, got %q", limit, item)
		}
		out = append(out, n)
	}
	return out, nil
}
