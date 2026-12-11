package calls_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func content() *arbitrationv1.Content {
	return &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}}}}
}

func question() calls.Question {
	return calls.Question{
		Task: calls.ChatReport, Subject: "report-1", Instructions: []calls.Instruction{{Text: "Judge it."}},
		Content: content(), Schema: `{"type":"object"}`,
	}
}

var haiku = calls.Settings{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute}

func TestACallAnsweredIsRecordedAsSentWithWhatItCost(t *testing.T) {
	reply := calls.Reply{
		Raw: `{"id":"msg_1"}`, StopReason: "end_turn", Usage: calls.Usage{Input: 3000, CacheRead: 2500, Output: 300},
	}

	call, err := calls.Answered(calls.CallID{15: 1}, question(), haiku, reply, at, at.Add(time.Second))
	require.NoError(t, err)

	kept := call.TakeSnapshot()
	assert.Equal(t, calls.Live, kept.Origin)
	assert.Equal(t, "claude-haiku-5-5", kept.Model)
	assert.Equal(t, "medium", kept.Effort)
	assert.Equal(t, int64(4000), kept.MaxTokens)
	assert.Equal(t, []calls.Instruction{{Text: "Judge it."}}, kept.Instructions)
	assert.JSONEq(t, `{"id":"msg_1"}`, kept.Answer)
	// 3,000 in at $0.10, 2,500 read from the cache at $0.01, 300 out at $0.50, a million each.
	assert.InDelta(t, 0.0003+0.000025+0.00015, kept.Dollars, 1e-9)
}

func TestAQuestionNeedsAKnownTaskASubjectContentAndASchema(t *testing.T) {
	for name, broken := range map[string]func(*calls.Question){
		"no task":    func(q *calls.Question) { q.Task = "clip_names" },
		"no subject": func(q *calls.Question) { q.Subject = "" },
		"no content": func(q *calls.Question) { q.Content = &arbitrationv1.Content{} },
		"no schema":  func(q *calls.Question) { q.Schema = "{" },
	} {
		asked := question()
		broken(&asked)

		require.Error(t, asked.Validate(), name)
	}
	require.NoError(t, question().Validate())
}

func TestTheStopReasonSaysHowTheModelEnded(t *testing.T) {
	assert.Equal(t, calls.Finished, calls.Reply{StopReason: "end_turn"}.Ending())
	assert.Equal(t, calls.Refused, calls.Reply{StopReason: "refusal"}.Ending())
	assert.Equal(t, calls.Stopped, calls.Reply{StopReason: "max_tokens"}.Ending())
}

func TestABackfilledCallIsMarkedAndHasOneIdPerSubject(t *testing.T) {
	first, err := calls.BackfilledCall(calls.FlagSubmission, "sub-1", content(), `{"verdict":"approve"}`, at, nil)
	require.NoError(t, err)
	again, err := calls.BackfilledCall(calls.FlagSubmission, "sub-1", content(), `{"verdict":"approve"}`, at, nil)
	require.NoError(t, err)
	other, err := calls.BackfilledCall(calls.ChatReport, "sub-1", content(), "{}", at, nil)
	require.NoError(t, err)

	kept := first.TakeSnapshot()
	assert.Equal(t, calls.Backfilled, kept.Origin)
	assert.Empty(t, kept.Model, "a backfilled call never passes for what was sent")
	assert.Empty(t, kept.Instructions)
	assert.Empty(t, kept.StopReason)
	assert.Equal(t, at, kept.AskedAt)
	assert.Equal(t, kept.ID, again.TakeSnapshot().ID)
	assert.NotEqual(t, kept.ID, other.TakeSnapshot().ID)

	_, err = calls.BackfilledCall(calls.FlagSubmission, "sub-1", content(), "{}", at, []calls.Call{first})
	require.ErrorIs(t, err, calls.ErrRecordedAlready)
}

func TestAnErasedCallKeepsItsFactsAndLosesItsContentForGood(t *testing.T) {
	call, err := calls.Answered(calls.CallID{15: 1}, question(), haiku,
		calls.Reply{Raw: `{"id":"msg_1"}`, StopReason: "end_turn"}, at, at)
	require.NoError(t, err)

	erased := call.Erased(at.Add(time.Hour))
	again := erased.Erased(at.Add(2 * time.Hour))

	kept := again.TakeSnapshot()
	assert.Empty(t, kept.Content.GetBlocks())
	assert.Empty(t, kept.Answer)
	assert.Equal(t, at.Add(time.Hour), kept.ErasedAt, "erased once")
	assert.Equal(t, "claude-haiku-5-5", kept.Model)
	assert.Equal(t, calls.Subject("report-1"), kept.Subject)
	assert.Len(t, call.TakeSnapshot().Content.GetBlocks(), 1, "the call erased is a new value")
}

func TestASettingTheAPIWouldRefuseIsRefusedAtBoot(t *testing.T) {
	require.NoError(t, haiku.Validate())
	for name, broken := range map[string]func(*calls.Settings){
		"a model with no price": func(s *calls.Settings) { s.Model = "claude-haiku-4-5" },
		"an unknown effort":     func(s *calls.Settings) { s.Effort = "huge" },
		"no max tokens":         func(s *calls.Settings) { s.MaxTokens = 0 },
		"no timeout":            func(s *calls.Settings) { s.Timeout = 0 },
	} {
		settings := haiku
		broken(&settings)

		require.Error(t, settings.Validate(), name)
	}
}

type limiter struct{ left int }

func (l *limiter) Take(string) (bool, cpratelimit.State) {
	if l.left == 0 {
		return false, cpratelimit.State{}
	}
	l.left--
	return true, cpratelimit.State{}
}

func TestOnlyACappedTaskRunsOutOfCalls(t *testing.T) {
	desk := calls.NewDesk(map[calls.Task]calls.Settings{calls.ChatReport: haiku, calls.FlagSubmission: haiku},
		map[calls.Task]calls.Limiter{calls.ChatReport: &limiter{left: 1}})

	require.NoError(t, desk.Take(calls.ChatReport))
	require.ErrorIs(t, desk.Take(calls.ChatReport), calls.ErrCapped)
	require.NoError(t, desk.Take(calls.FlagSubmission))
	require.NoError(t, desk.Take(calls.FlagSubmission))
	_, err := calls.NewDesk(map[calls.Task]calls.Settings{}, map[calls.Task]calls.Limiter{}).Settings(calls.ChatReport)
	require.ErrorIs(t, err, calls.ErrUnknownTask)
}
