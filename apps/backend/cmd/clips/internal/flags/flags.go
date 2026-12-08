package flags

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/clips"
)

const usage = `usage:
  clips fetch -out <replay.json> [-race <race.json>] [-season <season.json>] [-history <history.json>] [-cast <cast.json>] [-flag-list <flag-list.json>] [-ssh <user@host>] [-hours 72] [-until <2026-10-12T12:00:00Z>]
  clips choose -findings <findings.json> [-count 2] [-platforms tiktok,youtube] [-lab on|off] [-ssh <user@host>] [-summary <file>]
  clips edit -findings <findings.json> [-count 2] [-experiment <name>] [-prompt]
  clips schedule -clips <folder> [-platforms tiktok,youtube] [-ssh <user@host>] [-summary <file>]
  clips bench -findings <findings.json> -out <bench.json> [-stories 3] [-tones correspondent,deadpan] [-models opus,sonnet,haiku] [-day 9]

Every command asks the production backend over ssh, as its operator does: CLICKPLANET_SSH stands in for -ssh.
fetch asks it for a replay, and the ledger keeps 72 hours in memory, so a replay cannot reach further back. With
-season it asks for the gamemaster's turn too (the timeline, and the last moment scoring scored), and with -race, which
needs -season, for that moment's round as scoring scored it; with -history, which needs -season too, for the map every
hour since the season started, as the backend replays it from the ledger, which the sagas are measured on; with -cast, the players who took tiles in the replay,
numbered and named, never an account; with -flag-list, every flag the game lists, the ones sold since the build
too, which the clips name and draw them from; it leaves each out with a warning when the backend does not answer it. choose
prints the stories to render, as a JSON array, each with its number in the run: a day of the season won first, not
told yet, then the stories Claude (ANTHROPIC_API_KEY) makes of the generator's findings and headlines, each checked
against them and against the headlines of the last week. It takes no more than the platform with the most room left
takes, as the backend's publishing module counts it, and TikTok a run's best clip alone. With the lab on (-lab, on by
default), each run rolls whether one of its picks is an experiment's, written to its brief (docs/video-lab.md). schedule sends every clip of
the folder to the publishing module, which posts it as one post on every platform that takes it, at the first slot of
its calendar, then tells the backend who each post names, so the game tells them. The posts' numbers are the backend's:
its publishing module takes a snapshot a day. A model that cannot answer leaves the run its day won alone; -summary
adds how the call went, and what it cost, to that file. edit tries the editor on saved findings, as many clips as
-count, the told stories read from the backend when CLICKPLANET_SSH is set: -prompt prints what it would be sent,
counted when ANTHROPIC_API_KEY is set, and asks for no answer; -experiment tries that experiment's brief at the first
pick. bench is the war report's (docs/video-lab.md), and asks no backend: the editor chooses -stories of the findings
(ANTHROPIC_API_KEY), and a writer writes each in each tone (default every tone) with each model (default opus), for
-out; nothing is posted.`

type Command string

const (
	Fetch    Command = "fetch"
	Choose   Command = "choose"
	Schedule Command = "schedule"
	Edit     Command = "edit"
	Bench    Command = "bench"
)

const (
	EditorKeyVariable = "ANTHROPIC_API_KEY"
	HostVariable      = "CLICKPLANET_SSH"
)

var ErrArguments = errors.New("wrong arguments")

type Config struct {
	Command Command

	ReplayFile string
	// Empty is no turn.
	TurnFile string
	// Empty is no round. A round needs its turn.
	RoundFile string
	// Empty is no season's map. It needs the turn, which says when the season started.
	HistoryFile string
	// Empty is no cast.
	CastFile string
	// Empty is no flag list.
	FlagListFile string
	FindingsFile string
	ClipsFolder  string
	// Empty is the standard output for schedule, and none for choose, whose standard output is the picks.
	SummaryFile string
	// edit: print the prompt, ask for no answer.
	PromptOnly bool
	// bench: where the round is written.
	BenchFile string

	Job   clips.Config
	Round clips.BenchConfig
}

func Parse(args []string) (Config, error) {
	if len(args) == 0 {
		return Config{}, misused(ErrArguments)
	}

	switch Command(args[0]) {
	case Fetch:
		return parseFetch(args[1:])
	case Choose:
		return parseChoose(args[1:])
	case Schedule:
		return parseSchedule(args[1:])
	case Edit:
		return parseEdit(args[1:])
	case Bench:
		return parseBench(args[1:])
	default:
		return Config{}, misused(ErrArguments)
	}
}

func parseFetch(args []string) (Config, error) {
	parsed := Config{Command: Fetch}

	flags := flag.NewFlagSet(string(Fetch), flag.ContinueOnError)
	flags.StringVar(&parsed.ReplayFile, "out", "", "the file the replay is written to")
	flags.StringVar(&parsed.RoundFile, "race", "", "the file the round the turn debriefs is written to, default none")
	flags.StringVar(&parsed.TurnFile, "season", "", "the file the gamemaster's turn is written to, default none")
	flags.StringVar(&parsed.CastFile, "cast", "", "the file the replay's cast is written to, default none")
	flags.StringVar(&parsed.HistoryFile, "history", "", "the file the season's map every hour is written to, default none")
	flags.StringVar(&parsed.FlagListFile, "flag-list", "", "the file every flag the game lists is written to, default none")
	flags.StringVar(&parsed.Job.Replay.SSH, "ssh", os.Getenv(HostVariable), "user@host of the machine the backend runs on")
	hours := flags.Float64("hours", 0, "how long the replay is")
	until := flags.String("until", "", "when the replay ends, default now")
	if err := flags.Parse(args); err != nil {
		return Config{}, misused(err)
	}
	needsTurn := parsed.RoundFile != "" || parsed.HistoryFile != ""
	if parsed.ReplayFile == "" || parsed.Job.Replay.SSH == "" || (needsTurn && parsed.TurnFile == "") {
		return Config{}, misused(ErrArguments)
	}

	parsed.Job.Replay.Span = time.Duration(*hours * float64(time.Hour))
	if *until != "" {
		end, err := time.Parse(time.RFC3339, *until)
		if err != nil {
			return Config{}, misused(err)
		}
		parsed.Job.Replay.Until = end
	}
	return parsed, nil
}

func parseChoose(args []string) (Config, error) {
	parsed := Config{Command: Choose}
	parsed.Job.Anthropic.APIKey = os.Getenv(EditorKeyVariable)

	flags := flag.NewFlagSet(string(Choose), flag.ContinueOnError)
	flags.StringVar(&parsed.FindingsFile, "findings", "", "the file the generator's --findings wrote")
	flags.IntVar(&parsed.Job.PerRun, "count", 0, "how many clips a run schedules at most")
	flags.StringVar(&parsed.SummaryFile, "summary", "", "the file who chose the run is added to, default none")
	platforms := flags.String("platforms", "", "where each clip goes, default every platform")
	lab := flags.String("lab", "on", "on: each run may give a pick to an experiment; off: the control alone")
	flags.StringVar(&parsed.Job.Replay.SSH, "ssh", os.Getenv(HostVariable), "user@host of the machine the backend runs on")
	if err := flags.Parse(args); err != nil {
		return Config{}, misused(err)
	}
	if parsed.FindingsFile == "" || parsed.Job.Replay.SSH == "" {
		return Config{}, misused(ErrArguments)
	}
	switch *lab {
	case "on", "":
	case "off":
		parsed.Job.LabOff = true
	default:
		return Config{}, misused(fmt.Errorf("%w: -lab is on or off, not %q", ErrArguments, *lab))
	}
	return withPlatforms(parsed, *platforms)
}

func parseEdit(args []string) (Config, error) {
	parsed := Config{Command: Edit}
	parsed.Job.Replay.SSH = os.Getenv(HostVariable)
	parsed.Job.Anthropic.APIKey = os.Getenv(EditorKeyVariable)

	flags := flag.NewFlagSet(string(Edit), flag.ContinueOnError)
	flags.StringVar(&parsed.FindingsFile, "findings", "", "the file the generator's --findings wrote")
	flags.IntVar(&parsed.Job.PerRun, "count", 0, "how many clips the run makes, default 2")
	flags.BoolVar(&parsed.PromptOnly, "prompt", false, "print what the model would be sent, and ask for no answer")
	flags.StringVar(&parsed.Job.Experiment, "experiment", "", "the experiment whose brief the first pick is written to, default none")
	if err := flags.Parse(args); err != nil {
		return Config{}, misused(err)
	}
	if parsed.FindingsFile == "" {
		return Config{}, misused(ErrArguments)
	}
	return parsed, nil
}

func parseBench(args []string) (Config, error) {
	parsed := Config{Command: Bench}
	parsed.Round.Anthropic.APIKey = os.Getenv(EditorKeyVariable)

	flags := flag.NewFlagSet(string(Bench), flag.ContinueOnError)
	flags.StringVar(&parsed.FindingsFile, "findings", "", "the file the generator's --findings wrote")
	flags.StringVar(&parsed.BenchFile, "out", "", "the file the round is written to")
	flags.IntVar(&parsed.Round.Stories, "stories", 0, "how many stories the editor chooses, default 3")
	tones := flags.String("tones", "", "the tones each story is written in, default every tone")
	models := flags.String("models", "", "the models that write, of haiku, sonnet and opus, default opus")
	flags.IntVar(&parsed.Round.Day, "day", 0, "the season's day the scripts say, default none")
	if err := flags.Parse(args); err != nil {
		return Config{}, misused(err)
	}
	if parsed.FindingsFile == "" || parsed.BenchFile == "" {
		return Config{}, misused(ErrArguments)
	}
	parsed.Round.Tones = strings.FieldsFunc(*tones, isSeparator)
	parsed.Round.Models = strings.FieldsFunc(*models, isSeparator)
	return parsed, nil
}

func parseSchedule(args []string) (Config, error) {
	parsed := Config{Command: Schedule}

	flags := flag.NewFlagSet(string(Schedule), flag.ContinueOnError)
	flags.StringVar(&parsed.ClipsFolder, "clips", "", "the folder the clips were rendered in")
	flags.StringVar(&parsed.SummaryFile, "summary", "", "the file the summary of the run is added to, default the standard output")
	platforms := flags.String("platforms", "", "where each clip goes, default every platform")
	flags.StringVar(&parsed.Job.Replay.SSH, "ssh", os.Getenv(HostVariable), "user@host of the machine the backend runs on")
	if err := flags.Parse(args); err != nil {
		return Config{}, misused(err)
	}
	if parsed.ClipsFolder == "" || parsed.Job.Replay.SSH == "" {
		return Config{}, misused(ErrArguments)
	}
	return withPlatforms(parsed, *platforms)
}

// Empty is every platform.
func withPlatforms(parsed Config, platforms string) (Config, error) {
	if names := strings.FieldsFunc(platforms, isSeparator); len(names) > 0 {
		chosen, err := clips.PlatformsOf(names...)
		if err != nil {
			return Config{}, misused(err)
		}
		parsed.Job.Platforms = chosen
	}
	return parsed, nil
}

func isSeparator(r rune) bool {
	return r == ',' || unicode.IsSpace(r)
}

func misused(cause error) error {
	return fmt.Errorf("%w\n%s", cause, usage)
}
