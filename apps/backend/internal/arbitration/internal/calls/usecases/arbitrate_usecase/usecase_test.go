package arbitrate_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	at    = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	haiku = calls.Settings{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute}
	asked = calls.Question{
		Task: calls.ChatReport, Subject: "report-1", Instructions: []calls.Instruction{{Text: "Judge it."}},
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}}}},
		Schema:  `{"type":"object"}`,
	}
)

type model struct {
	reply calls.Reply
	err   error
	asked int
}

func (m *model) Ask(context.Context, calls.Settings, calls.Question) (calls.Reply, error) {
	m.asked++
	return m.reply, m.err
}

type none struct{}

func (none) Take(string) (bool, cpratelimit.State) { return false, cpratelimit.State{} }

func useCase(m *model, store *calls.MemoryStore, caps map[calls.Task]calls.Limiter) *arbitrate_usecase.UseCase {
	return arbitrate_usecase.New(calls.NewDesk(map[calls.Task]calls.Settings{calls.ChatReport: haiku}, caps),
		m, store, cptime.NewFixedClock(at))
}

func TestEachCallAnsweredIsRecorded(t *testing.T) {
	for _, stop := range []string{"end_turn", "refusal", "max_tokens"} {
		store := calls.NewMemoryStore()
		api := &model{reply: calls.Reply{Raw: `{"id":"msg_1"}`, StopReason: stop}}

		out, err := useCase(api, store, map[calls.Task]calls.Limiter{}).Execute(t.Context(), asked)
		require.NoError(t, err, stop)

		kept := store.Kept()
		require.Len(t, kept, 1, stop)
		assert.Equal(t, out.Call.ID, kept[0].ID)
		assert.Equal(t, calls.Subject("report-1"), kept[0].Subject)
		assert.Equal(t, stop, kept[0].StopReason)
		assert.Equal(t, at, kept[0].AskedAt)
	}
}

func TestWhatTheModelNeverAnsweredRecordsNothing(t *testing.T) {
	for name, err := range map[string]error{
		"no key":      cpanthropic.ErrNoKey,
		"rejected":    calls.ErrRejected,
		"unavailable": calls.ErrUnavailable,
	} {
		store := calls.NewMemoryStore()

		_, failed := useCase(&model{err: err}, store, map[calls.Task]calls.Limiter{}).Execute(t.Context(), asked)

		require.ErrorIs(t, failed, err, name)
		assert.Empty(t, store.Kept(), name)
	}
}

func TestASpentCapAsksNothing(t *testing.T) {
	store := calls.NewMemoryStore()
	api := &model{}

	_, err := useCase(api, store, map[calls.Task]calls.Limiter{calls.ChatReport: none{}}).Execute(t.Context(), asked)

	require.ErrorIs(t, err, calls.ErrCapped)
	assert.Zero(t, api.asked)
	assert.Empty(t, store.Kept())
}

func TestABadQuestionAsksNothing(t *testing.T) {
	api := &model{}
	broken := asked
	broken.Subject = ""

	_, err := useCase(api, calls.NewMemoryStore(), map[calls.Task]calls.Limiter{}).Execute(t.Context(), broken)

	require.ErrorIs(t, err, calls.ErrNoSubject)
	assert.Zero(t, api.asked)
}
