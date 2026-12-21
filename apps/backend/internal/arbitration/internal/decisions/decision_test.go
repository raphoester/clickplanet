package decisions_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func content() *arbitrationv1.Content {
	return &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}}}}
}

func question() decisions.Question {
	return decisions.Question{
		Task: decisions.Task("example.report"), Subject: "report-1", Instructions: []decisions.Instruction{{Text: "Judge it."}},
		Content: content(), Schema: `{"type":"object"}`,
	}
}

var haiku = decisions.Settings{Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: time.Minute}

func TestADecisionAnsweredIsRecordedAsSentWithWhatItCost(t *testing.T) {
	reply := decisions.Reply{
		Raw: `{"id":"msg_1"}`, StopReason: "end_turn", Usage: decisions.Usage{Input: 3000, CacheRead: 2500, Output: 300},
	}

	decision, err := decisions.Answered(decisions.DecisionID{15: 1}, question(), haiku, reply, at, at.Add(time.Second))
	require.NoError(t, err)

	kept := decision.TakeSnapshot()
	assert.Equal(t, decisions.Live, kept.Origin)
	assert.Equal(t, "claude-haiku-5-5", kept.Model)
	assert.Equal(t, "medium", kept.Effort)
	assert.Equal(t, int64(4000), kept.MaxTokens)
	assert.Equal(t, []decisions.Instruction{{Text: "Judge it."}}, kept.Instructions)
	assert.JSONEq(t, `{"id":"msg_1"}`, kept.Answer)
	assert.InDelta(t, 0.0003+0.000025+0.00015, kept.Dollars, 1e-9)
}

func TestAQuestionNeedsAValidTaskASubjectContentAndASchema(t *testing.T) {
	for name, broken := range map[string]func(*decisions.Question){
		"no task":    func(q *decisions.Question) { q.Task = "clip_names" },
		"no subject": func(q *decisions.Question) { q.Subject = "" },
		"no content": func(q *decisions.Question) { q.Content = &arbitrationv1.Content{} },
		"no schema":  func(q *decisions.Question) { q.Schema = "{" },
	} {
		asked := question()
		broken(&asked)

		require.Error(t, asked.Validate(), name)
	}
	require.NoError(t, question().Validate())
}

func TestTheStopReasonSaysHowTheModelEnded(t *testing.T) {
	assert.Equal(t, decisions.Finished, decisions.Reply{StopReason: "end_turn"}.Ending())
	assert.Equal(t, decisions.Refused, decisions.Reply{StopReason: "refusal"}.Ending())
	assert.Equal(t, decisions.Stopped, decisions.Reply{StopReason: "max_tokens"}.Ending())
}

func TestAnErasedDecisionKeepsItsFactsAndLosesItsContentForGood(t *testing.T) {
	decision, err := decisions.Answered(decisions.DecisionID{15: 1}, question(), haiku,
		decisions.Reply{Raw: `{"id":"msg_1"}`, StopReason: "end_turn"}, at, at)
	require.NoError(t, err)

	erased := decision.Erased(at.Add(time.Hour))
	again := erased.Erased(at.Add(2 * time.Hour))

	kept := again.TakeSnapshot()
	assert.Empty(t, kept.Content.GetBlocks())
	assert.Empty(t, kept.Answer)
	assert.Equal(t, at.Add(time.Hour), kept.ErasedAt, "erased once")
	assert.Equal(t, "claude-haiku-5-5", kept.Model)
	assert.Equal(t, decisions.Subject("report-1"), kept.Subject)
	assert.Len(t, decision.TakeSnapshot().Content.GetBlocks(), 1, "the decision erased is a new value")
}

func TestASettingTheAPIWouldRefuseIsRefusedAtBoot(t *testing.T) {
	require.NoError(t, haiku.Validate())
	for name, broken := range map[string]func(*decisions.Settings){
		"a model with no price": func(s *decisions.Settings) { s.Model = "claude-haiku-4-5" },
		"an unknown effort":     func(s *decisions.Settings) { s.Effort = "huge" },
		"no max tokens":         func(s *decisions.Settings) { s.MaxTokens = 0 },
		"no timeout":            func(s *decisions.Settings) { s.Timeout = 0 },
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

func TestOnlyACappedTaskRunsOutOfDecisions(t *testing.T) {
	desk := decisions.NewDesk(map[decisions.Task]decisions.Settings{decisions.Task("example.report"): haiku, decisions.Task("example.submission"): haiku},
		map[decisions.Task]decisions.Limiter{decisions.Task("example.report"): &limiter{left: 1}})

	require.NoError(t, desk.Take(decisions.Task("example.report")))
	require.ErrorIs(t, desk.Take(decisions.Task("example.report")), decisions.ErrCapped)
	require.NoError(t, desk.Take(decisions.Task("example.submission")))
	require.NoError(t, desk.Take(decisions.Task("example.submission")))
	settings, err := decisions.NewDesk(map[decisions.Task]decisions.Settings{"": haiku}, map[decisions.Task]decisions.Limiter{}).Settings("another.new_task")
	require.NoError(t, err)
	assert.Equal(t, haiku, settings)
}
