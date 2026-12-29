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
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

type useCase struct {
	out   arbitrate_usecase.Out
	err   error
	asked decisions.Question
}

func (u *useCase) Execute(_ context.Context, asked decisions.Question) (arbitrate_usecase.Out, error) {
	u.asked = asked
	return u.out, u.err
}

func request() *connect.Request[arbitrationv1.ArbitrateRequest] {
	return connect.NewRequest(&arbitrationv1.ArbitrateRequest{
		TaskName: "example.submission", Subject: "sub-1",
		Instructions: []*arbitrationv1.Instruction{{Text: "Judge it.", Cached: true}},
		Content:      &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{{Kind: &arbitrationv1.Block_Text{Text: "Bavaria"}}}},
		AnswerSchema: `{"type":"object"}`,
	})
}

func TestTheQuestionIsPassedAsTheGameModuleWroteIt(t *testing.T) {
	asked := &useCase{out: arbitrate_usecase.Out{Reply: decisions.Reply{StopReason: "end_turn", Text: "{}", Texted: true}}}

	answer, err := arbitrate_handler.New(asked).Arbitrate(t.Context(), request())
	require.NoError(t, err)

	assert.Equal(t, decisions.Task("example.submission"), asked.asked.Task)
	assert.Equal(t, decisions.Subject("sub-1"), asked.asked.Subject)
	assert.Equal(t, []decisions.Instruction{{Text: "Judge it.", Cached: true}}, asked.asked.Instructions)
	assert.JSONEq(t, `{"type":"object"}`, asked.asked.Schema)
	assert.Equal(t, "{}", answer.Msg.GetAnswered().GetText())
}

func TestEachEndingIsItsOutcome(t *testing.T) {
	for name, check := range map[string]struct {
		reply decisions.Reply
		check func(*arbitrationv1.ArbitrateResponse) bool
	}{
		"no text": {decisions.Reply{StopReason: "end_turn"}, func(r *arbitrationv1.ArbitrateResponse) bool {
			return r.GetAnswered() != nil && r.GetAnswered().Text == nil
		}},
		"refused": {decisions.Reply{StopReason: "refusal", Category: "cyber"}, func(r *arbitrationv1.ArbitrateResponse) bool {
			return r.GetRefused().GetCategory() == "cyber"
		}},
		"stopped": {decisions.Reply{StopReason: "max_tokens"}, func(r *arbitrationv1.ArbitrateResponse) bool {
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
		"no Claude key":  cpanthropic.ErrNoKey,
		"no OpenAI key":  cpopenai.ErrNoKey,
		"capped":         decisions.ErrCapped,
		"invalidRequest": fmt.Errorf("%w: HTTP 400", decisions.ErrInvalidRequest),
	} {
		answer, failed := arbitrate_handler.New(&useCase{err: err}).Arbitrate(t.Context(), request())

		require.NoError(t, failed, name)
		assert.NotNil(t, answer.Msg.GetOutcome(), name)
	}
	_, err := arbitrate_handler.New(&useCase{err: decisions.ErrUnavailable}).Arbitrate(t.Context(), request())
	assert.Equal(t, connect.CodeUnavailable, connect.CodeOf(err))
	_, err = arbitrate_handler.New(&useCase{err: decisions.ErrNoSubject}).Arbitrate(t.Context(), request())
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	_, err = arbitrate_handler.New(&useCase{err: errors.New("postgres is down")}).Arbitrate(t.Context(), request())
	require.Error(t, err)
	assert.NotEqual(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
