package flags_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/clips"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

func TestFetchFlagsSayWhichReplayAndWhereItGoes(t *testing.T) {
	t.Setenv(flags.HostVariable, "")

	parsed, err := flags.Parse([]string{
		"fetch", "-ssh", "deploy@vps.example", "-out", "replay.json", "-race", "race.json", "-season", "season.json", "-history", "history.json",
		"-cast", "cast.json", "-flag-list", "flag-list.json", "-hours", "1.5", "-until", "2026-10-12T12:00:00Z",
	})

	require.NoError(t, err)
	var job clips.Config
	job.Replay.SSH = "deploy@vps.example"
	job.Replay.Span = 90 * time.Minute
	job.Replay.Until = time.Date(2026, 10, 12, 12, 0, 0, 0, time.UTC)
	assert.Equal(t, flags.Config{
		Command: flags.Fetch, ReplayFile: "replay.json", TurnFile: "season.json", RoundFile: "race.json", CastFile: "cast.json", FlagListFile: "flag-list.json",
		HistoryFile: "history.json", Job: job,
	}, parsed)
}

func TestAFetchWithNoRaceOrSeasonFileAsksForNeither(t *testing.T) {
	parsed, err := flags.Parse([]string{"fetch", "-ssh", "deploy@vps.example", "-out", "replay.json"})

	require.NoError(t, err)
	assert.Empty(t, parsed.TurnFile)
	assert.Empty(t, parsed.RoundFile)
}

func TestARaceWithNoSeasonIsRefused(t *testing.T) {
	_, err := flags.Parse([]string{"fetch", "-ssh", "deploy@vps.example", "-out", "replay.json", "-race", "race.json"})

	require.ErrorIs(t, err, flags.ErrArguments)
}

func TestAHistoryWithNoSeasonIsRefused(t *testing.T) {
	_, err := flags.Parse([]string{"fetch", "-ssh", "deploy@vps.example", "-out", "replay.json", "-history", "history.json"})

	require.ErrorIs(t, err, flags.ErrArguments)
}

func TestFetchTakesItsHostFromTheEnvironmentAndAFlagWinsOverIt(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")

	fromEnvironment, err := flags.Parse([]string{"fetch", "-out", "replay.json"})
	require.NoError(t, err)
	fromFlag, err := flags.Parse([]string{"fetch", "-out", "replay.json", "-ssh", "me@other.example"})
	require.NoError(t, err)

	assert.Equal(t, "deploy@vps.example", fromEnvironment.Job.Replay.SSH)
	assert.Zero(t, fromEnvironment.Job.Replay.Span)
	assert.True(t, fromEnvironment.Job.Replay.Until.IsZero())
	assert.Equal(t, "me@other.example", fromFlag.Job.Replay.SSH)
}

func TestChooseFlagsSayWhichFindingsHowManyClipsAndTheBackendThatSaysWhatWasTold(t *testing.T) {
	t.Setenv(flags.EditorKeyVariable, "")
	t.Setenv(flags.HostVariable, "deploy@vps.example")

	parsed, err := flags.Parse([]string{"choose", "-findings", "findings.json", "-count", "3"})

	require.NoError(t, err)
	job := clips.Config{PerRun: 3}
	job.Replay.SSH = "deploy@vps.example"
	assert.Equal(t, flags.Config{Command: flags.Choose, FindingsFile: "findings.json", Job: job}, parsed, "no zernio key: the backend posts")

	parsed, err = flags.Parse([]string{"choose", "-findings", "findings.json", "-ssh", "other@vps.example"})
	require.NoError(t, err)
	assert.Equal(t, "other@vps.example", parsed.Job.Replay.SSH)
}

func TestChooseTakesTheEditorsKeyAndWhereItSaysWhoChose(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")
	t.Setenv(flags.EditorKeyVariable, "sk-ant-key")

	parsed, err := flags.Parse([]string{"choose", "-findings", "findings.json", "-summary", "summary.md"})

	require.NoError(t, err)
	assert.Equal(t, "sk-ant-key", parsed.Job.Anthropic.APIKey)
	assert.Equal(t, "summary.md", parsed.SummaryFile)
}

func TestTheLabIsOnUnlessChooseIsToldOff(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")

	on, err := flags.Parse([]string{"choose", "-findings", "findings.json"})
	require.NoError(t, err)
	assert.False(t, on.Job.LabOff)

	off, err := flags.Parse([]string{"choose", "-findings", "findings.json", "-lab", "off"})
	require.NoError(t, err)
	assert.True(t, off.Job.LabOff)

	_, err = flags.Parse([]string{"choose", "-findings", "findings.json", "-lab", "maybe"})
	require.ErrorIs(t, err, flags.ErrArguments)
}

func TestEditTriesTheExperimentItIsNamed(t *testing.T) {
	parsed, err := flags.Parse([]string{"edit", "-findings", "findings.json", "-experiment", "far-invasion"})

	require.NoError(t, err)
	assert.Equal(t, "far-invasion", parsed.Job.Experiment)
}

func TestBenchFlagsSayWhichFindingsWhereTheRoundGoesAndWhatItWrites(t *testing.T) {
	t.Setenv(flags.EditorKeyVariable, "sk-ant-key")
	t.Setenv(flags.HostVariable, "")

	parsed, err := flags.Parse([]string{
		"bench", "-findings", "findings.json", "-out", "bench.json", "-stories", "4",
		"-tones", "deadpan,correspondent", "-models", "opus, sonnet", "-day", "9",
	})

	require.NoError(t, err)
	assert.Equal(t, flags.Bench, parsed.Command)
	assert.Equal(t, "bench.json", parsed.BenchFile)
	assert.Equal(t, "sk-ant-key", parsed.Round.Anthropic.APIKey)
	round := parsed.Round
	round.Anthropic = cpanthropic.Config{}
	assert.Equal(t, clips.BenchConfig{
		Stories: 4, Tones: []string{"deadpan", "correspondent"}, Models: []string{"opus", "sonnet"}, Day: 9,
	}, round, "no ssh: the bench asks no backend")

	_, err = flags.Parse([]string{"bench", "-findings", "findings.json"})
	require.ErrorIs(t, err, flags.ErrArguments)
}

func TestEditFlagsSayWhichFindingsHowManyClipsAndWhetherOnlyThePrompt(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")
	t.Setenv(flags.EditorKeyVariable, "sk-ant-key")

	parsed, err := flags.Parse([]string{"edit", "-findings", "findings.json", "-count", "3", "-prompt"})

	require.NoError(t, err)
	job := clips.Config{PerRun: 3}
	job.Replay.SSH = "deploy@vps.example"
	job.Anthropic.APIKey = "sk-ant-key"
	assert.Equal(t, flags.Config{Command: flags.Edit, FindingsFile: "findings.json", PromptOnly: true, Job: job}, parsed)

	_, err = flags.Parse([]string{"edit"})
	require.ErrorIs(t, err, flags.ErrArguments)
}

func TestScheduleFlagsSayWhichClipsAndWhereTheSummaryGoes(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")

	parsed, err := flags.Parse([]string{"schedule", "-clips", "clips", "-summary", "summary.md"})

	require.NoError(t, err)
	var job clips.Config
	job.Replay.SSH = "deploy@vps.example"
	assert.Equal(t, flags.Config{Command: flags.Schedule, ClipsFolder: "clips", SummaryFile: "summary.md", Job: job}, parsed)
}

func TestSchedulePostsThroughTheBackendOverTheSSHOfTheFetch(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")

	parsed, err := flags.Parse([]string{"schedule", "-clips", "clips"})
	require.NoError(t, err)
	assert.Equal(t, "deploy@vps.example", parsed.Job.Replay.SSH)

	parsed, err = flags.Parse([]string{"schedule", "-clips", "clips", "-ssh", "other@vps.example"})
	require.NoError(t, err)
	assert.Equal(t, "other@vps.example", parsed.Job.Replay.SSH)
}

func TestChooseCountsTheRoomOfThePlatformsItIsGiven(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")

	parsed, err := flags.Parse([]string{"choose", "-findings", "findings.json", "-platforms", "tiktok"})

	require.NoError(t, err)
	assert.Equal(t, []clips.Platform{"tiktok"}, parsed.Job.Platforms)
}

func TestScheduleFlagsSayWhichPlatformsEachClipGoesTo(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")

	for given, platforms := range map[string][]clips.Platform{
		"youtube":         {"youtube"},
		"tiktok,youtube":  {"tiktok", "youtube"},
		"youtube, tiktok": {"youtube", "tiktok"},
		"":                nil,
	} {
		t.Run(given, func(t *testing.T) {
			parsed, err := flags.Parse([]string{"schedule", "-clips", "clips", "-platforms", given})

			require.NoError(t, err)
			assert.Equal(t, platforms, parsed.Job.Platforms)
		})
	}
}

func TestFlagsWithAPartMissingOrWrongSayHowToCallTheCommand(t *testing.T) {
	t.Setenv(flags.HostVariable, "")

	for name, args := range map[string][]string{
		"nothing":                    {},
		"an unknown command":         {"publish"},
		"a command in capitals":      {"Schedule", "-clips", "clips"},
		"fetch, no file":             {"fetch", "-ssh", "deploy@vps.example"},
		"fetch, no host":             {"fetch", "-out", "replay.json"},
		"fetch, a wrong time":        {"fetch", "-ssh", "deploy@vps.example", "-out", "replay.json", "-until", "yesterday"},
		"fetch, wrong hours":         {"fetch", "-ssh", "deploy@vps.example", "-out", "replay.json", "-hours", "many"},
		"choose, no shortlist":       {"choose", "-ssh", "deploy@vps.example"},
		"choose, no host":            {"choose", "-findings", "findings.json"},
		"choose, a wrong count":      {"choose", "-findings", "findings.json", "-count", "two"},
		"choose, no such platform":   {"choose", "-findings", "findings.json", "-platforms", "instagram"},
		"schedule, no folder":        {"schedule", "-ssh", "deploy@vps.example"},
		"schedule, no host":          {"schedule", "-clips", "clips"},
		"schedule, no review now":    {"schedule", "-clips", "clips", "-ssh", "deploy@vps.example", "-review", "4h"},
		"schedule, no spacing now":   {"schedule", "-clips", "clips", "-ssh", "deploy@vps.example", "-spacing", "1h"},
		"schedule, no such platform": {"schedule", "-clips", "clips", "-ssh", "deploy@vps.example", "-platforms", "tiktok,instagram"},
		"schedule, a platform twice": {"schedule", "-clips", "clips", "-ssh", "deploy@vps.example", "-platforms", "tiktok,tiktok"},
	} {
		t.Run(name, func(t *testing.T) {
			parsed, err := flags.Parse(args)

			require.ErrorContains(t, err, "usage:")
			assert.Equal(t, flags.Config{}, parsed)
		})
	}
}

func TestAMissingPartIsToldApartFromAFlagThatDoesNotParse(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")

	_, missing := flags.Parse([]string{"choose"})
	_, unparsed := flags.Parse([]string{"choose", "-findings", "findings.json", "-count", "two"})

	require.ErrorIs(t, missing, flags.ErrArguments)
	require.NotErrorIs(t, unparsed, flags.ErrArguments)
}
