// Package claude_flag_judge asks a Claude model whether a regional flag sent for the game opens.
package claude_flag_judge

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
)

// The game's review rule, sent first.
//
//go:embed instructions.md
var Instructions string

var ErrCapped = errors.New("the hourly cap of judge calls is spent")

type Arbitration interface {
	Arbitrate(
		ctx context.Context, req *connect.Request[arbitrationv1.ArbitrateRequest],
	) (*connect.Response[arbitrationv1.ArbitrateResponse], error)
}

type Judge struct {
	arbitration Arbitration
}

func New(arbitration Arbitration) *Judge {
	return &Judge{arbitration: arbitration}
}

// Judge rules on a case. A refusal, or an answer the game cannot read, is unsure: the operator decides.
func (j *Judge) Judge(ctx context.Context, sent judgements.Case) (judgements.Ruling, error) {
	request, err := RequestOf(sent)
	if err != nil {
		return judgements.Ruling{}, err
	}
	response, err := j.arbitration.Arbitrate(ctx, connect.NewRequest(request))
	if err != nil {
		return judgements.Ruling{}, fmt.Errorf("the model could not be asked: %w", err)
	}
	id := judgements.DecisionID(response.Msg.GetDecisionId())
	switch outcome := response.Msg.GetOutcome().(type) {
	case *arbitrationv1.ArbitrateResponse_Answered:
		ruling := rulingOf(outcome.Answered)
		ruling.DecisionID = id
		return ruling, nil
	case *arbitrationv1.ArbitrateResponse_Refused:
		return judgements.Ruling{DecisionID: id, Verdict: judgements.Unsure, Why: "the model refused to judge it"}, nil
	case *arbitrationv1.ArbitrateResponse_Stopped:
		return judgements.Ruling{DecisionID: id, Verdict: judgements.Unsure, Why: "the model stopped on " + outcome.Stopped.GetStopReason()}, nil
	case *arbitrationv1.ArbitrateResponse_NoKey:
		return judgements.Ruling{}, judgements.ErrNoJudge
	case *arbitrationv1.ArbitrateResponse_Capped:
		return judgements.Ruling{}, ErrCapped
	case *arbitrationv1.ArbitrateResponse_InvalidRequest:
		return judgements.Ruling{}, fmt.Errorf("the model could not be asked: %s", outcome.InvalidRequest.GetWhy())
	default:
		return judgements.Ruling{}, fmt.Errorf("%w: %T", errUnknownOutcome, outcome)
	}
}

var errUnknownOutcome = errors.New("an outcome the judge does not know")

// What arbitration sends the model of a case: the picture, then the case as JSON.
func RequestOf(sent judgements.Case) (*arbitrationv1.ArbitrateRequest, error) {
	prompt, err := promptOf(sent)
	if err != nil {
		return nil, err
	}
	return &arbitrationv1.ArbitrateRequest{
		TaskName:     judgements.Task,
		Subject:      sent.Submission.String(),
		Instructions: []*arbitrationv1.Instruction{{Text: Instructions}},
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{
			{Kind: &arbitrationv1.Block_Picture{Picture: &arbitrationv1.Picture{MediaType: "image/png", Data: sent.Picture}}},
			{Kind: &arbitrationv1.Block_Text{Text: prompt}},
		}},
		AnswerSchema: answerSchema,
	}, nil
}

type asked struct {
	Name    string   `json:"name"`
	Capital capital  `json:"capital"`
	Taken   []string `json:"flags_in_the_game"`
}

type capital struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// The case as JSON beside the picture: a name may hold any character.
func promptOf(sent judgements.Case) (string, error) {
	taken := make([]string, 0, len(sent.Taken))
	for _, name := range sent.Taken {
		taken = append(taken, name.String())
	}
	encoded, err := json.Marshal(asked{
		Name: sent.Name.String(), Capital: capital{Latitude: sent.Pin.Latitude, Longitude: sent.Pin.Longitude},
		Taken: taken,
	})
	if err != nil {
		return "", fmt.Errorf("failed to write the case: %w", err)
	}
	return "The flag sent, its picture above:\n" + string(encoded), nil
}

type answer struct {
	Verdict string `json:"verdict"`
	Reason  string `json:"reason"`
	Note    string `json:"note"`
	Why     string `json:"why"`
}

const answerSchema = `{"additionalProperties":false,"properties":{"note":{"type":"string"},` +
	`"reason":{"enum":["","not_a_place","exists","unreadable","hateful","other"],"type":"string"},` +
	`"verdict":{"enum":["approve","reject","unsure"],"type":"string"},"why":{"type":"string"}},` +
	`"required":["verdict","reason","note","why"],"type":"object"}`

func rulingOf(answered *arbitrationv1.Answered) judgements.Ruling {
	if answered.Text == nil {
		return judgements.Ruling{Verdict: judgements.Unsure, Why: "no answer"}
	}
	var read answer
	if err := json.Unmarshal([]byte(answered.GetText()), &read); err != nil {
		return judgements.Ruling{Verdict: judgements.Unsure, Why: "an answer the game cannot read"}
	}
	return judgements.ParseRuling(read.Verdict, read.Reason, read.Note, read.Why)
}
