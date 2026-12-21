package erase_decision_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/erase_decision_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func TestAnErasedDecisionIsKeptWithoutItsContent(t *testing.T) {
	store := decisions.NewMemoryStore()
	decision, err := decisions.Answered(decisions.DecisionID{15: 1}, decisions.Question{
		Task: decisions.Task("example.report"), Subject: "report-1",
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}}}},
		Schema:  `{"type":"object"}`,
	}, decisions.Settings{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute},
		decisions.Reply{Raw: `{"id":"msg_1"}`, StopReason: "end_turn"}, at, at)
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), decision))

	erased, err := erase_decision_usecase.New(cpatomic.FakeTransactioner{}, store, cptime.NewFixedClock(at.Add(time.Hour))).Execute(t.Context(), decisions.DecisionID{15: 1})
	require.NoError(t, err)

	assert.Equal(t, at.Add(time.Hour), erased.ErasedAt)
	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.Empty(t, kept[0].Content.GetBlocks())
	assert.Empty(t, kept[0].Answer)
	assert.Equal(t, "claude-haiku-5-5", kept[0].Model)
}

func TestAnUnknownDecisionIsNone(t *testing.T) {
	_, err := erase_decision_usecase.New(cpatomic.FakeTransactioner{}, decisions.NewMemoryStore(), cptime.NewFixedClock(at)).Execute(t.Context(), decisions.DecisionID{15: 9})

	require.ErrorIs(t, err, decisions.ErrUnknownDecision)
}
