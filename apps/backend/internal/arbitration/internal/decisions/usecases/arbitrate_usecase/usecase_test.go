package arbitrate_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	at    = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	haiku = decisions.Settings{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute}
	asked = decisions.Question{
		Task: decisions.Task("example.report"), Subject: "report-1", Instructions: []decisions.Instruction{{Text: "Judge it."}},
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}}}},
		Schema:  `{"type":"object"}`,
	}
)

type model struct {
	reply decisions.Reply
	err   error
	asked int
}

func (m *model) Ask(context.Context, decisions.Settings, decisions.Question) (decisions.Reply, error) {
	m.asked++
	return m.reply, m.err
}

type none struct{}

func (none) Take(string) (bool, cpratelimit.State) { return false, cpratelimit.State{} }

func useCase(m *model, store *decisions.MemoryStore, caps map[decisions.Task]decisions.Limiter) *arbitrate_usecase.UseCase {
	return arbitrate_usecase.New(decisions.NewDesk(map[decisions.Task]decisions.Settings{decisions.Task("example.report"): haiku}, caps),
		m, store, cptime.NewFixedClock(at))
}

func TestEachDecisionAnsweredIsRecorded(t *testing.T) {
	for _, stop := range []string{"end_turn", "refusal", "max_tokens"} {
		store := decisions.NewMemoryStore()
		api := &model{reply: decisions.Reply{Raw: `{"id":"msg_1"}`, StopReason: stop}}

		out, err := useCase(api, store, map[decisions.Task]decisions.Limiter{}).Execute(t.Context(), asked)
		require.NoError(t, err, stop)

		kept := store.Kept()
		require.Len(t, kept, 1, stop)
		assert.Equal(t, out.Decision.ID, kept[0].ID)
		assert.Equal(t, decisions.Subject("report-1"), kept[0].Subject)
		assert.Equal(t, stop, kept[0].StopReason)
		assert.Equal(t, at, kept[0].AskedAt)
	}
}

func TestWhatTheModelNeverAnsweredRecordsNothing(t *testing.T) {
	for name, err := range map[string]error{
		"no key":         cpanthropic.ErrNoKey,
		"invalidRequest": decisions.ErrInvalidRequest,
		"unavailable":    decisions.ErrUnavailable,
	} {
		store := decisions.NewMemoryStore()

		_, failed := useCase(&model{err: err}, store, map[decisions.Task]decisions.Limiter{}).Execute(t.Context(), asked)

		require.ErrorIs(t, failed, err, name)
		assert.Empty(t, store.Kept(), name)
	}
}

func TestASpentCapAsksNothing(t *testing.T) {
	store := decisions.NewMemoryStore()
	api := &model{}

	_, err := useCase(api, store, map[decisions.Task]decisions.Limiter{decisions.Task("example.report"): none{}}).Execute(t.Context(), asked)

	require.ErrorIs(t, err, decisions.ErrCapped)
	assert.Zero(t, api.asked)
	assert.Empty(t, store.Kept())
}

func TestABadQuestionAsksNothing(t *testing.T) {
	api := &model{}
	broken := asked
	broken.Subject = ""

	_, err := useCase(api, decisions.NewMemoryStore(), map[decisions.Task]decisions.Limiter{}).Execute(t.Context(), broken)

	require.ErrorIs(t, err, decisions.ErrNoSubject)
	assert.Zero(t, api.asked)
}
