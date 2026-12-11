package record_past_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/usecases/record_past_usecase"
)

func TestAPastCaseIsRecordedOnceAndADryRunRecordsNothing(t *testing.T) {
	store := calls.NewMemoryStore()
	useCase := record_past_usecase.New(store)
	in := record_past_usecase.In{
		Task: calls.FlagSubmission, Subject: "sub-1",
		Content:   &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Bavaria"}}}},
		Answer:    `{"verdict":"approve","why":"lozenges"}`,
		DecidedAt: time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC),
	}

	dry := in
	dry.DryRun = true
	wouldRecord, err := useCase.Execute(t.Context(), dry)
	require.NoError(t, err)
	assert.True(t, wouldRecord)
	assert.Empty(t, store.Kept())

	recorded, err := useCase.Execute(t.Context(), in)
	require.NoError(t, err)
	again, err := useCase.Execute(t.Context(), in)
	require.NoError(t, err)

	assert.True(t, recorded)
	assert.False(t, again)
	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, calls.Backfilled, kept[0].Origin)
	assert.Equal(t, in.Answer, kept[0].Answer)
	assert.Equal(t, in.DecidedAt, kept[0].AskedAt)
}
