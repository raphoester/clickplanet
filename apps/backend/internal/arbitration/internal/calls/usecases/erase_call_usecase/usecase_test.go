package erase_call_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/usecases/erase_call_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func TestAnErasedCallIsKeptWithoutItsContent(t *testing.T) {
	store := calls.NewMemoryStore()
	call, err := calls.Answered(calls.CallID{15: 1}, calls.Question{
		Task: calls.ChatReport, Subject: "report-1",
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}}}},
		Schema:  `{"type":"object"}`,
	}, calls.Settings{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute},
		calls.Reply{Raw: `{"id":"msg_1"}`, StopReason: "end_turn"}, at, at)
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), call))

	erased, err := erase_call_usecase.New(store, cptime.NewFixedClock(at.Add(time.Hour))).Execute(t.Context(), calls.CallID{15: 1})
	require.NoError(t, err)

	assert.Equal(t, at.Add(time.Hour), erased.ErasedAt)
	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.Empty(t, kept[0].Content.GetBlocks())
	assert.Empty(t, kept[0].Answer)
	assert.Equal(t, "claude-haiku-5-5", kept[0].Model)
}

func TestAnUnknownCallIsNone(t *testing.T) {
	_, err := erase_call_usecase.New(calls.NewMemoryStore(), cptime.NewFixedClock(at)).Execute(t.Context(), calls.CallID{15: 9})

	require.ErrorIs(t, err, calls.ErrUnknownCall)
}
