package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/flags"
)

func TestACommandNoStageIsWrittenForIsAnErrorAndDoesNothing(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")
	folder := t.TempDir()

	for _, command := range []string{"", "publish", "Schedule", "stats"} {
		var out bytes.Buffer
		parsed := flags.Config{
			Command:    flags.Command(command),
			ReplayFile: filepath.Join(folder, "replay.json"), FindingsFile: filepath.Join(folder, "shortlist.json"),
			ClipsFolder: folder, SummaryFile: filepath.Join(folder, "summary.md"),
		}

		err := runCommand(t.Context(), parsed, &out, slog.New(slog.DiscardHandler))

		require.ErrorIs(t, err, errUnknownCommand, command)
		assert.Empty(t, out.String())
	}
	left, err := os.ReadDir(folder)
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestAFetchOfNoTimeIsRefusedBeforeAnythingIsAskedOfTheBackend(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")
	var out bytes.Buffer

	err := run(t.Context(), []string{"fetch", "-out", filepath.Join(t.TempDir(), "replay.json"), "-hours", "-1"}, &out)

	require.ErrorContains(t, err, "it spans no time")
	assert.NotContains(t, err.Error(), "usage:")
}

func TestScheduleWithNoClipInTheFolderFailsBeforeItAsksTheBackendAnything(t *testing.T) {
	t.Setenv(flags.HostVariable, "deploy@vps.example")
	var out bytes.Buffer

	err := run(t.Context(), []string{"schedule", "-clips", t.TempDir()}, &out)

	require.ErrorContains(t, err, "no clip was rendered")
	assert.Empty(t, out.String())
}

func TestEvalReportsOnlyTheMissingOpenAIKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "unused")
	t.Setenv(flags.OpenAIKeyVariable, "")
	t.Setenv(flags.HostVariable, "not-a-host")
	var out bytes.Buffer
	err := run(t.Context(), []string{"eval", "-findings", "internal/clips/testdata/findings.json"}, &out)
	require.ErrorIs(t, err, errEvaluation)
	assert.True(t, json.Valid(out.Bytes()))
	assert.NotContains(t, out.String(), "ANTHROPIC_API_KEY")
	assert.Contains(t, out.String(), "no OPENAI_API_KEY")
}
