package arbitrate_handler_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/arbitrate_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

type useCase struct {
	out   arbitrate_usecase.Out
	err   error
	asked calls.Question
}

func (u *useCase) Execute(_ context.Context, asked calls.Question) (arbitrate_usecase.Out, error) {
	u.asked = asked
	return u.out, u.err
}

func request() *connect.Request[arbitrationv1.ArbitrateRequest] {
	return connect.NewRequest(&arbitrationv1.ArbitrateRequest{
		Task: arbitrationv1.Task_TASK_FLAG_SUBMISSION, Subject: "sub-1",
		Instructions: []*arbitrationv1.Instruction{{Text: "Judge it.", Cached: true}},
		Content:      &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Bavaria"}}}},
		AnswerSchema: `{"type":"object"}`,
	})
}

func TestTheQuestionIsPassedAsTheGameModuleWroteIt(t *testing.T) {
	asked := &useCase{out: arbitrate_usecase.Out{Reply: calls.Reply{StopReason: "end_turn", Text: "{}", Texted: true}}}

	answer, err := arbitrate_handler.New(asked).Arbitrate(t.Context(), request())
	require.NoError(t, err)

	assert.Equal(t, calls.FlagSubmission, asked.asked.Task)
	assert.Equal(t, calls.Subject("sub-1"), asked.asked.Subject)
	assert.Equal(t, []calls.Instruction{{Text: "Judge it.", Cached: true}}, asked.asked.Instructions)
	assert.JSONEq(t, `{"type":"object"}`, asked.asked.Schema)
	assert.Equal(t, "{}", answer.Msg.GetAnswered().GetText())
}

func TestEachEndingIsItsOutcome(t *testing.T) {
	for name, check := range map[string]struct {
		reply calls.Reply
		check func(*arbitrationv1.ArbitrateResponse) bool
	}{
		"no text": {calls.Reply{StopReason: "end_turn"}, func(r *arbitrationv1.ArbitrateResponse) bool {
			return r.GetAnswered() != nil && r.GetAnswered().Text == nil
		}},
		"refused": {calls.Reply{StopReason: "refusal", Category: "cyber"}, func(r *arbitrationv1.ArbitrateResponse) bool {
			return r.GetRefused().GetCategory() == "cyber"
		}},
		"stopped": {calls.Reply{StopReason: "max_tokens"}, func(r *arbitrationv1.ArbitrateResponse) bool {
			return r.GetStopped().GetStopReason() == "max_tokens"
		}},
	} {
		answer, err := arbitrate_handler.New(&useCase{out: arbitrate_usecase.Out{Reply: check.reply}}).
			Arbitrate(t.Context(), request())

		require.NoError(t, err, name)
		assert.True(t, check.check(answer.Msg), name)
	}
}

func TestWhyNoAnswerIsAnOutcomeOrACode(t *testing.T) {
	for name, err := range map[string]error{
		"no key":   cpanthropic.ErrNoKey,
		"capped":   calls.ErrCapped,
		"rejected": fmt.Errorf("%w: HTTP 400", calls.ErrRejected),
	} {
		answer, failed := arbitrate_handler.New(&useCase{err: err}).Arbitrate(t.Context(), request())

		require.NoError(t, failed, name)
		assert.NotNil(t, answer.Msg.GetOutcome(), name)
	}
	_, err := arbitrate_handler.New(&useCase{err: calls.ErrUnavailable}).Arbitrate(t.Context(), request())
	assert.Equal(t, connect.CodeUnavailable, connect.CodeOf(err))
	_, err = arbitrate_handler.New(&useCase{err: calls.ErrNoSubject}).Arbitrate(t.Context(), request())
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	_, err = arbitrate_handler.New(&useCase{err: errors.New("postgres is down")}).Arbitrate(t.Context(), request())
	require.Error(t, err)
	assert.NotEqual(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
