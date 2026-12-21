// Package claude_judge asks a Claude model to judge a report of a player, against the moderation policy.
package claude_judge

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"connectrpc.com/connect"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

// How the judge judges, sent first with the policy and cached.
//
//go:embed instructions.md
var Instructions string

// The reported player's GIFs it is shown, the reported one first: each is an image the API fetches.
const maxImages = 3

type Arbitration interface {
	Arbitrate(
		ctx context.Context, req *connect.Request[arbitrationv1.ArbitrateRequest],
	) (*connect.Response[arbitrationv1.ArbitrateResponse], error)
}

type Judge struct {
	arbitration Arbitration
	policy      string
}

func New(arbitration Arbitration, policy string) *Judge {
	return &Judge{arbitration: arbitration, policy: policy}
}

var errUnknownOutcome = errors.New("an outcome the judge does not know")

func (j *Judge) Judge(
	ctx context.Context, report judgements.Report, conversation judgements.Conversation,
) (judgements.Answer, error) {
	request := j.RequestOf(report, conversation)
	response, err := j.arbitration.Arbitrate(ctx, connect.NewRequest(request))
	if err != nil {
		return judgements.Answer{}, fmt.Errorf("the model could not be asked: %w", err)
	}
	id := moderation.DecisionID(response.Msg.GetDecisionId())
	switch outcome := response.Msg.GetOutcome().(type) {
	case *arbitrationv1.ArbitrateResponse_Answered:
		if outcome.Answered.Text == nil {
			return judgements.Answer{}, fmt.Errorf("%w: no text", judgements.ErrNoAnswer)
		}
		answer, err := answerOf(outcome.Answered.GetText())
		answer.DecisionID = id
		return answer, err
	case *arbitrationv1.ArbitrateResponse_Refused:
		category := outcome.Refused.GetCategory()
		if category == "" {
			category = "no category"
		}
		return judgements.Answer{DecisionID: id}, fmt.Errorf("%w (%s)", judgements.ErrRefused, category)
	case *arbitrationv1.ArbitrateResponse_Stopped:
		return judgements.Answer{}, fmt.Errorf("%w: it stopped on %s", judgements.ErrNoAnswer, outcome.Stopped.GetStopReason())
	case *arbitrationv1.ArbitrateResponse_NoKey:
		return judgements.Answer{}, fmt.Errorf("%w: %w", judgements.ErrNoJudge, cpanthropic.ErrNoKey)
	case *arbitrationv1.ArbitrateResponse_Capped:
		return judgements.Answer{}, judgements.ErrCapped
	case *arbitrationv1.ArbitrateResponse_InvalidRequest:
		return judgements.Answer{}, fmt.Errorf("%w: %s", judgements.ErrRejected, outcome.InvalidRequest.GetWhy())
	default:
		return judgements.Answer{}, fmt.Errorf("%w: %T", errUnknownOutcome, outcome)
	}
}

// What arbitration sends the model of a report: the instructions, the policy cached, then the content.
func (j *Judge) RequestOf(report judgements.Report, conversation judgements.Conversation) *arbitrationv1.ArbitrateRequest {
	return &arbitrationv1.ArbitrateRequest{
		TaskName: judgements.Task,
		Subject:  report.ID.String(),
		Instructions: []*arbitrationv1.Instruction{
			{Text: Instructions},
			{Text: "# The moderation policy\n\n" + j.policy, Cached: true},
		},
		Content:      ContentOf(report, conversation),
		AnswerSchema: answerSchema,
	}
}

// What the model reads of a report: the prompt, then the reported player's GIFs as images.
func ContentOf(report judgements.Report, conversation judgements.Conversation) *arbitrationv1.Content {
	prompt, images := PromptOf(report, conversation)
	blocks := make([]*arbitrationv1.Block, 0, 1+2*len(images))
	blocks = append(blocks, &arbitrationv1.Block{Kind: &arbitrationv1.Block_Text{Text: prompt}})
	for _, line := range images {
		blocks = append(blocks,
			&arbitrationv1.Block{Kind: &arbitrationv1.Block_Text{Text: fmt.Sprintf("The GIF of [%s]:", line.ID)}},
			&arbitrationv1.Block{Kind: &arbitrationv1.Block_PictureLink{
				PictureLink: &arbitrationv1.PictureLink{Url: line.Gif.URL},
			}})
	}
	return &arbitrationv1.Content{Blocks: blocks}
}

// The report and the conversation as text, every author a label and never a name, and the GIFs shown as images.
func PromptOf(report judgements.Report, conversation judgements.Conversation) (string, []judgements.Line) {
	labels := labelsOf(report, conversation)
	images := imagesOf(report, conversation)

	var b strings.Builder
	fmt.Fprintf(&b, "Report %s, for %s.\n", report.ID, reasonOf(report.Reason))
	if text := strings.TrimSpace(report.Text); text != "" {
		fmt.Fprintf(&b, "What the reporter wrote: %q\n", text)
	}
	if conversation.Reported != nil {
		fmt.Fprintf(&b, "The message reported: [%s].\n", conversation.Reported.ID)
	} else {
		b.WriteString("The report names no message: it is of the player.\n")
	}

	anchor, what := conversation.Reported, "the message reported"
	if anchor == nil {
		anchor, what = conversation.Latest, "the reported player's latest message"
	}
	if anchor != nil {
		fmt.Fprintf(&b, "\nThe room %s around %s, oldest first:\n", roomOf(anchor.Room), what)
		for _, line := range slices.Concat(conversation.Before, []judgements.Line{*anchor}, conversation.After) {
			b.WriteString(lineOf(line, labels, images))
		}
	}
	b.WriteString("\nThe reported player's own latest messages, oldest first:\n")
	if len(conversation.Own) == 0 {
		b.WriteString("(none kept)\n")
	}
	for _, line := range conversation.Own {
		b.WriteString(lineOf(line, labels, images))
	}
	return b.String(), images
}

func labelsOf(report judgements.Report, conversation judgements.Conversation) map[messages.AccountID]string {
	labels := map[messages.AccountID]string{report.Reported: "REPORTED", report.Reporter: "REPORTER"}
	for _, line := range conversation.Lines() {
		if _, named := labels[line.Account]; !named {
			labels[line.Account] = fmt.Sprintf("P%d", len(labels)-1)
		}
	}
	return labels
}

func imagesOf(report judgements.Report, conversation judgements.Conversation) []judgements.Line {
	var candidates []judgements.Line
	if conversation.Reported != nil {
		candidates = append(candidates, *conversation.Reported)
	}
	for i := len(conversation.Own) - 1; i >= 0; i-- {
		candidates = append(candidates, conversation.Own[i])
	}
	var images []judgements.Line
	for _, line := range candidates {
		if len(images) == maxImages {
			break
		}
		shown := false
		for _, image := range images {
			shown = shown || image.ID == line.ID
		}
		if !shown && !line.Removed && !line.Gif.None() && line.Account == report.Reported {
			images = append(images, line)
		}
	}
	return images
}

func lineOf(line judgements.Line, labels map[messages.AccountID]string, images []judgements.Line) string {
	body := line.Text
	if !line.Gif.None() {
		body = "[GIF]"
		for _, image := range images {
			if image.ID == line.ID {
				body = "[GIF, shown below]"
			}
		}
	}
	removed := ""
	if line.Removed {
		removed = " (removed)"
	}
	return fmt.Sprintf("[%s] %s %s %s%s: %s\n",
		line.ID, line.SentAt.UTC().Format("Jan 2 15:04"), roomOf(line.Room), labels[line.Account], removed, body)
}

func roomOf(room messages.Room) string {
	if room == messages.World {
		return "world"
	}
	return "room:" + string(room)
}

func reasonOf(reason judgements.Reason) string {
	switch reason {
	case judgements.ReasonChatAbuse:
		return "abuse in the chat"
	case judgements.ReasonCheating:
		return "cheating"
	case judgements.ReasonBadName:
		return "a bad name"
	default:
		return "another reason"
	}
}

// What the model answers, as the schema of its structured output holds it to.
type answer struct {
	Category  string   `json:"category"`
	Severe    bool     `json:"severe"`
	Offending []string `json:"offending"`
	What      string   `json:"what"`
	Why       string   `json:"why"`
}

var answerSchema = `{"additionalProperties":false,"properties":{` +
	`"category":{"enum":["` + strings.Join(categories(), `","`) + `"],"type":"string"},` +
	`"offending":{"items":{"type":"string"},"type":"array"},"severe":{"type":"boolean"},` +
	`"what":{"type":"string"},"why":{"type":"string"}},` +
	`"required":["category","severe","offending","what","why"],"type":"object"}`

func categories() []string {
	names := make([]string, 0, len(judgements.Categories))
	for _, category := range judgements.Categories {
		names = append(names, string(category))
	}
	return names
}

func answerOf(text string) (judgements.Answer, error) {
	var answered answer
	if err := json.Unmarshal([]byte(text), &answered); err != nil {
		return judgements.Answer{}, fmt.Errorf("%w: %w", judgements.ErrNoAnswer, err)
	}
	offending := make([]messages.MessageID, 0, len(answered.Offending))
	for _, id := range answered.Offending {
		offending = append(offending, messages.MessageID(id))
	}
	return judgements.Answer{
		Category: judgements.Category(answered.Category), Severe: answered.Severe, Offending: offending,
		What: answered.What, Why: answered.Why,
	}, nil
}
