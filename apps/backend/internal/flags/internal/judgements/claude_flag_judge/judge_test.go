package claude_flag_judge_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/claude_flag_judge"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
)

type fake struct {
	answer   *arbitrationv1.ArbitrateResponse
	err      error
	requests []*arbitrationv1.ArbitrateRequest
}

func (f *fake) Arbitrate(
	_ context.Context, req *connect.Request[arbitrationv1.ArbitrateRequest],
) (*connect.Response[arbitrationv1.ArbitrateResponse], error) {
	f.requests = append(f.requests, req.Msg)
	if f.err != nil {
		return nil, f.err
	}
	return connect.NewResponse(f.answer), nil
}

func answered(text string) *arbitrationv1.ArbitrateResponse {
	return &arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_Answered{
		Answered: &arbitrationv1.Answered{Text: proto.String(text)},
	}}
}

var bavaria = judgements.Case{
	Submission: submissions.SubmissionID{15: 7},
	Name:       "Bavaria", Pin: catalog.Pin{Latitude: 48.1374, Longitude: 11.5755}, Picture: []byte("png"),
	Taken: []catalog.Name{"Brittany", "Tyrol"},
}

// The body the judge sent the API before arbitration, captured from the old path: the model must read the same.
func TestTheModelReceivesWhatTheJudgeSentBeforeArbitration(t *testing.T) {
	golden, err := os.ReadFile("testdata/sent_body.json")
	require.NoError(t, err)
	request, err := claude_flag_judge.RequestOf(bavaria)
	require.NoError(t, err)

	sent := arbitration.SentBody(t, request, arbitration.TaskConfig{
		Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000, Timeout: 45 * time.Second, Retries: 1,
	})

	assert.JSONEq(t, string(golden), string(sent))
}

func TestTheJudgeAsksArbitrationOfTheSubmission(t *testing.T) {
	api := &fake{answer: answered(`{"verdict":"approve","reason":"","note":"","why":"Bavaria's lozenges"}`)}

	ruling, err := claude_flag_judge.New(api).Judge(t.Context(), bavaria)
	require.NoError(t, err)

	assert.Equal(t, judgements.Ruling{Verdict: judgements.Approve, Why: "Bavaria's lozenges"}, ruling)
	require.Len(t, api.requests, 1)
	assert.Equal(t, "flags.submission", api.requests[0].GetTaskName())
	assert.Equal(t, submissions.SubmissionID{15: 7}.String(), api.requests[0].GetSubject())
}

func TestARejectionCarriesItsReasonAndTheNoteThePlayerReads(t *testing.T) {
	api := &fake{answer: answered(
		`{"verdict":"reject","reason":"not_a_place","note":"A football club is not a state.","why":"a club's crest"}`)}

	ruling, err := claude_flag_judge.New(api).Judge(t.Context(), bavaria)
	require.NoError(t, err)

	assert.Equal(t, judgements.Reject, ruling.Verdict)
	assert.Equal(t, submissions.Rejection{Reason: submissions.NotAPlace, Note: "A football club is not a state."},
		ruling.Rejection)
}

func TestWhatTheGameCannotActOnIsLeftToTheOperator(t *testing.T) {
	for name, answer := range map[string]*arbitrationv1.ArbitrateResponse{
		"a refusal": {Outcome: &arbitrationv1.ArbitrateResponse_Refused{Refused: &arbitrationv1.Refused{}}},
		"cut short": {Outcome: &arbitrationv1.ArbitrateResponse_Stopped{
			Stopped: &arbitrationv1.Stopped{StopReason: "max_tokens"},
		}},
		"no text":                 {Outcome: &arbitrationv1.ArbitrateResponse_Answered{Answered: &arbitrationv1.Answered{}}},
		"no JSON":                 answered("Approve it."),
		"other with no note":      answered(`{"verdict":"reject","reason":"other","note":"","why":"odd"}`),
		"a reason the game lacks": answered(`{"verdict":"reject","reason":"ugly","note":"","why":"ugly"}`),
	} {
		ruling, err := claude_flag_judge.New(&fake{answer: answer}).Judge(t.Context(), bavaria)

		require.NoError(t, err, name)
		assert.Equal(t, judgements.Unsure, ruling.Verdict, name)
	}
}

func TestNoKeyIsNoJudge(t *testing.T) {
	_, err := claude_flag_judge.New(&fake{answer: &arbitrationv1.ArbitrateResponse{
		Outcome: &arbitrationv1.ArbitrateResponse_NoKey{NoKey: &arbitrationv1.NoKey{}},
	}}).Judge(t.Context(), bavaria)

	require.ErrorIs(t, err, judgements.ErrNoJudge)
}

func TestWhatArbitrationCouldNotAskIsAnErrorToTryAgain(t *testing.T) {
	for name, api := range map[string]*fake{
		"unavailable": {err: connect.NewError(connect.CodeUnavailable, errors.New("HTTP 529: overloaded_error"))},
		"rejected": {answer: &arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_InvalidRequest{
			InvalidRequest: &arbitrationv1.InvalidRequest{Why: "HTTP 400: invalid_request_error"},
		}}},
		"capped": {answer: &arbitrationv1.ArbitrateResponse{
			Outcome: &arbitrationv1.ArbitrateResponse_Capped{Capped: &arbitrationv1.Capped{}},
		}},
	} {
		_, err := claude_flag_judge.New(api).Judge(t.Context(), bavaria)

		require.Error(t, err, name)
		assert.NotErrorIs(t, err, judgements.ErrNoJudge, name)
	}
}
