package e2e_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1/chatv1connect"
	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1/supportv1connect"
)

var reportedMessage = regexp.MustCompile(`The message reported: \[([^\]]+)\]`)

const comparisonModel = "claude-sonnet-5-5"

// A stand-in for the Messages API: every message reported is an offence, so a report travels the whole way. A flag sent
// is left to the operator.
func startJudge(t *testing.T) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Model    string `json:"model"`
			Messages []struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"messages"`
		}
		if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&request)) || len(request.Messages) == 0 {
			http.Error(w, "no prompt", http.StatusBadRequest)
			return
		}
		var answer []byte
		var err error
		if prompt := request.Messages[0].Content; len(prompt) > 0 && strings.HasPrefix(prompt[0].Text, "Report ") {
			var offending []string
			if found := reportedMessage.FindStringSubmatch(prompt[0].Text); found != nil {
				offending = append(offending, found[1])
			}
			// A hypothetical new model overreacts to this same message and would mute a first offender.
			answer, err = json.Marshal(map[string]any{
				"category": "offence", "severe": request.Model == comparisonModel, "offending": offending, "what": "an insult", "why": "It insults a player.",
			})
		} else {
			answer, err = json.Marshal(map[string]any{"verdict": "unsure", "reason": "", "note": "", "why": "no flag is judged here"})
		}
		assert.NoError(t, err)
		w.Header().Set("Content-Type", "application/json")
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_1", "type": "message", "role": "assistant", "model": request.Model,
			"content":     []map[string]any{{"type": "text", "text": string(answer)}},
			"stop_reason": "end_turn",
			"usage":       map[string]any{"input_tokens": 3000, "output_tokens": 100},
		}))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func (p *gamer) reportPlayer(account string, message string) {
	p.t.Helper()

	req := connect.NewRequest(&supportv1.ReportPlayerRequest{
		AccountId: account, MessageId: message, Reason: supportv1.ReportReason_REPORT_REASON_CHAT_ABUSE,
	})
	p.send(req.Header())
	_, err := p.support().ReportPlayer(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (s *testSuite) TestAReportIsJudgedTheMessageRemovedAndTheReportClosed() {
	t := s.T()
	raider, reporter := s.game.newPlayer(t), s.game.newPlayer(t)
	said := raider.post(fmt.Sprintf("you are all idiots %d", time.Now().UnixNano()))

	reporter.reportPlayer(raider.account(), said.GetId())

	reports := supportv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	var decided *supportv1.ReportDecision
	var reportID string
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		res, err := reports.ListReports(t.Context(), connect.NewRequest(&supportv1.ListReportsRequest{}))
		require.NoError(c, err)
		for _, report := range res.Msg.GetReports() {
			if report.GetMessageId() == said.GetId() {
				reportID = report.GetId()
				decided = report.GetDecision()
			}
		}
		require.NotNil(c, decided)
	}, 15*time.Second, 50*time.Millisecond,
		"support tells PlayerReported, the chat judges it, tells ReportJudged and calls support's DecideReport")
	assert.Equal(t, supportv1.ReportOutcome_REPORT_OUTCOME_ACTED, decided.GetOutcome())
	assert.True(t, strings.HasPrefix(decided.GetComment(), "Claude judge: offence 1 (chat): an insult"), decided.GetComment())

	moderation, err := chatv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL).ListModeration(t.Context(),
		connect.NewRequest(&chatv1.ListModerationRequest{AccountId: raider.account()}))
	require.NoError(t, err)
	require.Len(t, moderation.Msg.GetActions(), 1, "a first offence removes, and mutes nobody")
	action := moderation.Msg.GetActions()[0]
	assert.Equal(t, said.GetId(), action.GetRemoval().GetMessageId())
	assert.Equal(t, "Claude judge", action.GetClient())
	assert.Equal(t, "offence 1 (chat): an insult", action.GetReason())

	for _, message := range reporter.history().GetMessages() {
		if message.GetId() == said.GetId() {
			assert.True(t, message.GetRemoved(), "everybody reads it removed")
		}
	}

	s.reviewFromThePage(reportID)
	s.compareChatModels()
	after, err := chatv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL).ListModeration(t.Context(),
		connect.NewRequest(&chatv1.ListModerationRequest{AccountId: raider.account()}))
	require.NoError(t, err)
	require.Len(t, after.Msg.GetActions(), 1, "a different reference cannot change the live decision")
	unchanged, err := reports.ListReports(t.Context(), connect.NewRequest(&supportv1.ListReportsRequest{}))
	require.NoError(t, err)
	for _, report := range unchanged.Msg.GetReports() {
		if report.GetId() == reportID {
			assert.Equal(t, decided.GetOutcome(), report.GetDecision().GetOutcome())
			assert.Equal(t, decided.GetComment(), report.GetDecision().GetComment())
			return
		}
	}
	t.Fatal("review and replay must leave the live report in place")
}

func (s *testSuite) reviewFromThePage(reportID string) {
	t := s.T()
	ctx := t.Context()
	const task = arbitrationv1.Task_TASK_CHAT_REPORT
	console := arbitrationv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	res, err := console.ListCalls(ctx, connect.NewRequest(&arbitrationv1.ListCallsRequest{Task: task, Subject: reportID}))
	require.NoError(t, err)
	require.Len(t, res.Msg.GetCalls(), 1)
	id := res.Msg.GetCalls()[0].GetCallId()
	operator := s.game.newPlayer(t)
	operator.link("review-operator")
	operator.becomeOperator()
	operator.adminSignIn("review-operator")
	page := arbitrationv1connect.NewAdminServiceClient(http.DefaultClient, s.game.adminURL)
	var blind *arbitrationv1.ReviewItem
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		request := connect.NewRequest(&arbitrationv1.ListEvaluationsRequest{Task: task})
		operator.fromThePage(request.Header())
		list, err := page.ListEvaluations(ctx, request)
		require.NoError(c, err)
		for _, item := range list.Msg.GetItems() {
			if item.GetId() == id && item.GetCanPin() {
				blind = item
			}
		}
		require.NotNil(c, blind)
	}, 45*time.Second, 250*time.Millisecond, "the chat and arbitration synchronize the applied outcome")
	assert.True(t, blind.GetHasContext())
	assert.Zero(t, blind.GetOriginal())
	read := connect.NewRequest(&arbitrationv1.GetEvaluationRequest{Id: id})
	operator.fromThePage(read.Header())
	evidence, err := page.GetEvaluation(ctx, read)
	require.NoError(t, err)
	require.NotEmpty(t, evidence.Msg.GetEvidence().GetBlocks())
	assert.Empty(t, evidence.Msg.GetExplanation())
	assert.Empty(t, evidence.Msg.GetSubject())
	save := connect.NewRequest(&arbitrationv1.ReviewEvaluationRequest{Id: id, Revision: blind.GetRevision(), Reference: arbitrationv1.Decision_DECISION_DISMISS})
	operator.fromThePage(save.Header())
	answer, err := page.ReviewEvaluation(ctx, save)
	require.NoError(t, err)
	assert.Equal(t, arbitrationv1.Decision_DECISION_REMOVE, answer.Msg.GetReview().GetItem().GetOriginal())
	assert.Equal(t, "blind", answer.Msg.GetReview().GetItem().GetSource())
	// After seeing the answer the reviewer agrees that removal alone was appropriate.
	save.Msg.Revision = answer.Msg.GetReview().GetItem().GetRevision()
	save.Msg.Reference = arbitrationv1.Decision_DECISION_REMOVE
	corrected, err := page.ReviewEvaluation(ctx, save)
	require.NoError(t, err)
	assert.Equal(t, "correction", corrected.Msg.GetReview().GetItem().GetSource())
	paid := connect.NewRequest(&arbitrationv1.StartEvaluationRunRequest{Task: task})
	operator.fromThePage(paid.Header())
	_, err = page.StartEvaluationRun(ctx, paid)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
}

func (s *testSuite) compareChatModels() {
	t := s.T()
	ctx := t.Context()
	console := arbitrationv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	proposal := &arbitrationv1.StartEvaluationRunRequest{
		Id: uuid.NewString(), Task: arbitrationv1.Task_TASK_CHAT_REPORT,
		Model: comparisonModel, MaxDollars: 1, DryRun: true,
	}
	preview, err := console.StartEvaluationRun(ctx, connect.NewRequest(proposal))
	require.NoError(t, err)
	require.EqualValues(t, 1, preview.Msg.GetRun().GetExactSteps())
	require.EqualValues(t, 6, preview.Msg.GetRun().GetCalls())
	proposal.DryRun = false
	proposal.BasePolicy = preview.Msg.GetRun().GetBasePolicy()
	_, err = console.StartEvaluationRun(ctx, connect.NewRequest(proposal))
	require.NoError(t, err)
	var result *arbitrationv1.EvaluationRun
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		read, err := console.GetEvaluationRun(ctx, connect.NewRequest(&arbitrationv1.GetEvaluationRunRequest{Id: proposal.GetId()}))
		require.NoError(c, err)
		result = read.Msg.GetRun()
		require.NotEqual(c, "running", result.GetStatus())
	}, 65*time.Second, 500*time.Millisecond)
	require.Equal(t, "fail", result.GetStatus())
	assert.EqualValues(t, 6, result.GetComplete())
	assert.EqualValues(t, 3, result.GetBaseline().GetCorrect())
	assert.EqualValues(t, 3, result.GetCandidate().GetWrongMutes())
	assert.EqualValues(t, 1, result.GetRegressions())
	assert.Empty(t, result.GetFlips(), "a private comparison only returns numbers")
}
