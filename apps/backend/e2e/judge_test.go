package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1/antibotv1connect"
	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1/chatv1connect"
	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1/flagsv1connect"
	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1/supportv1connect"
)

var reportedMessage = regexp.MustCompile(`The message reported: \[([^\]]+)\]`)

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
		prompt := request.Messages[0].Content
		answer := map[string]any{"verdict": "reject", "reason": "exists", "note": "", "why": "duplicate"}
		switch {
		case len(prompt) > 0 && strings.HasPrefix(prompt[0].Text, "Report "):
			var offending []string
			if found := reportedMessage.FindStringSubmatch(prompt[0].Text); found != nil {
				offending = append(offending, found[1])
			}
			answer = map[string]any{
				"category": "offence", "severe": true, "offending": offending, "what": "an insult", "why": "It insults a player.",
			}
		case len(prompt) > 0 && strings.HasPrefix(prompt[0].Text, `{"window_hours":`):
			answer = map[string]any{"verdict": "review", "why": "too few takes"}
		case len(prompt) > 0 && strings.Contains(prompt[len(prompt)-1].Text, `{"name":"Approved `):
			answer = map[string]any{"verdict": "approve", "reason": "", "note": "", "why": "original flag"}
		}
		payload, err := json.Marshal(answer)
		assert.NoError(t, err)
		w.Header().Set("Content-Type", "application/json")
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_1", "type": "message", "role": "assistant", "model": request.Model,
			"content":     []map[string]any{{"type": "text", "text": string(payload)}},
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
	id := decided.GetDecisionId()
	require.NotEmpty(t, id)
	chat := chatv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	mute := connect.NewRequest(&chatv1.GetMuteRequest{AccountId: raider.account()})
	message := connect.NewRequest(&chatv1.GetMessageRequest{MessageId: said.GetId()})
	before, err := chat.GetMessage(t.Context(), message)
	require.NoError(t, err)
	require.NotNil(t, before.Msg.GetRemovedAt())
	require.Equal(t, id, before.Msg.GetDecisionId())
	muted, err := chat.GetMute(t.Context(), mute)
	require.NoError(t, err)
	require.Equal(t, id, muted.Msg.GetDecisionId())
	actions, err := chat.ListModeration(t.Context(), connect.NewRequest(&chatv1.ListModerationRequest{AccountId: raider.account()}))
	require.NoError(t, err)
	require.Len(t, actions.Msg.GetActions(), 2)
	for _, action := range actions.Msg.GetActions() {
		require.Equal(t, id, action.GetDecisionId())
	}
	db := s.game.schema(t, "chat")
	_, err = db.On(t.Context()).ExecContext(t.Context(), `
		WITH old_actions AS (UPDATE moderation SET decision_id = '' WHERE decision_id = $1),
		     old_mutes AS (UPDATE mutes SET muted_at = muted_at WHERE id IN (SELECT mute_id FROM judgements WHERE decision_id = $1)),
		     old_removals AS (UPDATE removals SET decision_id = '' WHERE decision_id = $1)
		UPDATE judgements SET decision_id = '', mute_id = NULL WHERE decision_id = $1
	`, id)
	require.NoError(t, err)
	support := s.game.schema(t, "support")
	_, err = support.On(t.Context()).ExecContext(t.Context(), "UPDATE report_decisions SET decision_id='' WHERE report_id=$1", reportID)
	require.NoError(t, err)
	for _, dry := range []bool{true, false} {
		result, err := chat.BackfillChatDecisionIds(t.Context(), connect.NewRequest(&chatv1.BackfillChatDecisionIdsRequest{DryRun: dry}))
		require.NoError(t, err)
		require.EqualValues(t, 1, result.Msg.GetFilled())
		var linked string
		require.NoError(t, support.On(t.Context()).QueryRowContext(t.Context(), "SELECT decision_id FROM report_decisions WHERE report_id=$1", reportID).Scan(&linked))
		if dry {
			require.Empty(t, linked)
		} else {
			require.Equal(t, id, linked)
		}
	}
	s.markWrong("chat.report", reportID, id, false)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		after, err := chat.GetMessage(t.Context(), message)
		require.NoError(c, err)
		require.Nil(c, after.Msg.GetRemovedAt())
		active, err := chat.GetMute(t.Context(), mute)
		require.NoError(c, err)
		require.Nil(c, active.Msg.GetMutedUntil())
		var offences int
		require.NoError(c, db.On(t.Context()).QueryRowContext(t.Context(), "SELECT count(*) FROM moderation WHERE decision_id=$1 AND NOT reversed", id).Scan(&offences))
		require.Zero(c, offences)
	}, 10*time.Second, 100*time.Millisecond)
}

func (s *testSuite) TestAFrozenReportGetsAdviceWithoutClosingIt() {
	t := s.T()
	ctx := t.Context()
	reported, reporter := s.game.newPlayer(t), s.game.newPlayer(t)
	account := reported.account()
	req := connect.NewRequest(&supportv1.ReportPlayerRequest{AccountId: account, Reason: supportv1.ReportReason_REPORT_REASON_CHEATING, Text: "Check this account"})
	reporter.send(req.Header())
	_, err := reporter.support().ReportPlayer(ctx, req)
	require.NoError(t, err)
	reports := supportv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	bot := antibotv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	var id, subject string
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		list, err := reports.ListReports(ctx, connect.NewRequest(&supportv1.ListReportsRequest{}))
		require.NoError(c, err)
		for _, report := range list.Msg.GetReports() {
			if report.GetReportedAccountId() == account {
				subject = report.GetId()
				require.Nil(c, report.GetDecision())
			}
		}
		require.NotEmpty(c, subject)
		frozen, err := bot.GetCheatingCase(ctx, connect.NewRequest(&antibotv1.GetCheatingCaseRequest{ReportId: subject}))
		require.NoError(c, err)
		require.Equal(c, "review", frozen.Msg.GetSuggestion())
		require.Equal(c, "too few takes", frozen.Msg.GetWhy())
		id = frozen.Msg.GetDecisionId()
		require.NotEmpty(c, id)
	}, 15*time.Second, 100*time.Millisecond)
	admin := arbitrationv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	res, err := admin.GetDecision(ctx, connect.NewRequest(&arbitrationv1.GetDecisionRequest{DecisionId: id}))
	require.NoError(t, err)
	require.Equal(t, "antibot.cheating_report", res.Msg.GetFacts().GetTaskName())
	require.Equal(t, subject, res.Msg.GetFacts().GetSubject())
	require.NotContains(t, fmt.Sprint(res.Msg.GetContent()), account)
	require.NotContains(t, fmt.Sprint(res.Msg.GetContent()), req.Msg.GetText())
	db := s.game.schema(t, "antibot")
	_, err = db.On(ctx).ExecContext(ctx, "UPDATE cheating_cases SET decision_id='' WHERE report_id=$1", subject)
	require.NoError(t, err)
	for _, dry := range []bool{true, false} {
		result, err := bot.BackfillCheatingReportDecisionIds(ctx, connect.NewRequest(&antibotv1.BackfillCheatingReportDecisionIdsRequest{DryRun: dry}))
		require.NoError(t, err)
		require.EqualValues(t, 1, result.Msg.GetFilled())
		require.Zero(t, result.Msg.GetUnmatched())
	}
	linked, err := bot.GetCheatingCase(ctx, connect.NewRequest(&antibotv1.GetCheatingCaseRequest{ReportId: subject}))
	require.NoError(t, err)
	require.Equal(t, id, linked.Msg.GetDecisionId())
}

func (s *testSuite) submitFlag(p *gamer, name string) string {
	t := s.T()
	page := flagsv1connect.NewFlagServiceClient(http.DefaultClient, s.game.baseURL)
	var data bytes.Buffer
	require.NoError(t, png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 600, 400))))
	upload := connect.NewRequest(&flagsv1.CreateSubmissionUploadRequest{ContentType: "image/png", SizeBytes: uint64(data.Len())})
	p.send(upload.Header())
	target, err := page.CreateSubmissionUpload(t.Context(), upload)
	require.NoError(t, err)
	put, err := http.NewRequestWithContext(t.Context(), http.MethodPut, target.Msg.GetUploadUrl(), &data)
	require.NoError(t, err)
	put.Header.Set("Content-Type", "image/png")
	res, err := http.DefaultClient.Do(put)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	require.Equal(t, http.StatusOK, res.StatusCode)
	submit := connect.NewRequest(&flagsv1.SubmitFlagRequest{Name: name, UploadId: target.Msg.GetUploadId(), Pin: &flagsv1.Pin{Latitude: 48, Longitude: 2}})
	p.send(submit.Header())
	sent, err := page.SubmitFlag(t.Context(), submit)
	require.NoError(t, err)
	return sent.Msg.GetSubmission().GetId()
}

func (s *testSuite) waitForSubmission(id string, state flagsv1.SubmissionState) *flagsv1.KeptSubmission {
	t := s.T()
	admin := flagsv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	var found *flagsv1.KeptSubmission
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		list, err := admin.ListSubmissions(t.Context(), connect.NewRequest(&flagsv1.ListSubmissionsRequest{}))
		require.NoError(c, err)
		for _, entry := range list.Msg.GetSubmissions() {
			if entry.GetId() == id {
				found = entry
			}
		}
		require.Equal(c, state, found.GetState())
		require.NotEmpty(c, found.GetJudgement().GetDecisionId())
		if state != flagsv1.SubmissionState_SUBMISSION_STATE_OPENED {
			require.Empty(c, found.GetFlag())
		}
	}, 18*time.Second, 100*time.Millisecond)
	return found
}

func (s *testSuite) TestWrongApprovalBeforePaymentRejectsAndClosesCheckout() {
	t := s.T()
	p := s.game.newPlayer(t)
	p.link("unpaid-founder")
	id := s.submitFlag(p, "Approved Highlands")
	submission := s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_APPROVED)
	ctx := t.Context()
	_, err := s.game.schema(t, "shop").On(ctx).ExecContext(ctx, `
		INSERT INTO checkouts(session_id, target_kind, target, opened_at) VALUES ('cs_unpaid','submission',$1,now())`, id)
	require.NoError(t, err)
	s.markWrong("flags.submission", id, submission.GetJudgement().GetDecisionId(), false)
	rejected := s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_REJECTED)
	require.NotEmpty(t, rejected.GetRejection().GetNote())
	require.NotContains(t, rejected.GetRejection().GetNote(), "context overlooked")
	require.Eventually(t, func() bool { return s.game.provider.Expired("cs_unpaid") }, 10*time.Second, 100*time.Millisecond)
}

func (s *testSuite) TestWrongApprovalAfterPaymentClosesAndReturnsBothPurchases() {
	t := s.T()
	ctx := t.Context()
	p := s.game.newPlayer(t)
	p.link("paid-founder")
	id := s.submitFlag(p, "Approved Valley")
	submission := s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_APPROVED)
	db := s.game.schema(t, "shop").On(ctx)
	_, err := db.ExecContext(ctx, `WITH funded AS (
		INSERT INTO wallet_orders (id,account_id,request_id,kind,sku,quantity,cents,agreed_at,check_at,state,session_id,intent,paid_at)
		VALUES(gen_random_uuid(),$1,gen_random_uuid(),'topup','',350,1000,now(),'infinity','paid','cs_seed','pi_seed',now()) RETURNING *
	) INSERT INTO wallet_entries(account_id,order_id,reason,delta,recorded_at)
	SELECT account_id,id,'credit',quantity,now() FROM funded`, p.account())
	require.NoError(t, err)
	wallet := shopv1connect.NewWalletServiceClient(http.DefaultClient, s.game.baseURL)
	spend := func(order *shopv1.SpendShekelsRequest, balance int64) string {
		order.Sku, order.ExpectedShekels, order.OperationId, order.StartsNow = "flag.week", 125, uuid.NewString(), true
		req := connect.NewRequest(order)
		p.send(req.Header())
		res, err := wallet.SpendShekels(ctx, req)
		require.NoError(t, err)
		require.Equal(t, shopv1.WalletState_WALLET_STATE_DELIVERED, res.Msg.GetState())
		require.Equal(t, balance, res.Msg.GetBalance())
		return res.Msg.GetId()
	}
	first := spend(&shopv1.SpendShekelsRequest{Target: &shopv1.SpendShekelsRequest_SubmissionId{SubmissionId: id}}, 225)
	flag := s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_OPENED).GetFlag()
	require.NotEmpty(t, flag)
	added := spend(&shopv1.SpendShekelsRequest{Target: &shopv1.SpendShekelsRequest_Flag{Flag: flag}}, 100)
	_, err = db.ExecContext(ctx, `INSERT INTO checkouts(session_id,target_kind,target,opened_at)
		VALUES ('cs_added','flag',$1,now())`, flag)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO renewals(id,account_id,plan,target_kind,target,agreed_at,state,period_ends_at,decided_at)
		VALUES ('sub_original',$1,'month','submission',$2,now(),'renewing',now()+interval '1 month',now())`, p.account(), id)
	require.NoError(t, err)
	// A sequence survives rollback. Fail the second posting once and let the normal consumer recover it.
	_, err = db.ExecContext(ctx, `CREATE SEQUENCE attempts;
		CREATE TRIGGER interrupt_return BEFORE INSERT ON wallet_entries FOR EACH ROW
		WHEN (NEW.reason = 'flag_withdrawn' AND nextval('attempts')=2) EXECUTE FUNCTION keep_wallet_history()`)
	require.NoError(t, err)
	s.markWrong("flags.submission", id, submission.GetJudgement().GetDecisionId(), false)
	page := flagsv1connect.NewFlagServiceClient(http.DefaultClient, s.game.baseURL)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		req := connect.NewRequest(&flagsv1.ListMySubmissionsRequest{})
		p.send(req.Header())
		mine, err := page.ListMySubmissions(ctx, req)
		require.NoError(c, err)
		require.Len(c, mine.Msg.GetClosures(), 1)
		closed := mine.Msg.GetClosures()[0]
		require.Equal(c, flag, closed.GetFlag())
		require.NotEmpty(c, closed.GetNote())
		require.NotContains(c, closed.GetNote(), "context overlooked")
		balance := connect.NewRequest(&shopv1.GetMyWalletRequest{})
		p.send(balance.Header())
		res, err := wallet.GetMyWallet(ctx, balance)
		require.NoError(c, err)
		require.EqualValues(c, 350, res.Msg.GetBalance())
		var returned []string
		for _, entry := range res.Msg.GetActivity() {
			if entry.GetReturnedShekels() > 0 {
				require.EqualValues(c, 125, entry.GetReturnedShekels())
				returned = append(returned, entry.GetId())
			}
		}
		require.ElementsMatch(c, []string{first, added}, returned)
		require.True(c, s.game.provider.Expired("cs_added"))
		require.True(c, s.game.provider.Cancelled("sub_original"))
		require.False(c, s.game.provider.Refunded())
	}, 15*time.Second, 100*time.Millisecond)
	var attempts int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT last_value FROM attempts").Scan(&attempts))
	require.Equal(t, 3, attempts)
}

func (s *testSuite) TestWrongRejectionApprovesWithoutOpening() {
	t := s.T()
	p := s.game.newPlayer(t)
	p.link("submission-founder")
	admin := flagsv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	id := s.submitFlag(p, "Example Valley")
	decision := s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_REJECTED).GetJudgement().GetDecisionId()
	db := s.game.schema(t, "flags")
	_, err := db.On(t.Context()).ExecContext(t.Context(), "UPDATE judgements SET decision_id='' WHERE submission_id=$1", id)
	require.NoError(t, err)
	for _, dry := range []bool{true, false} {
		result, err := admin.BackfillSubmissionDecisionIds(t.Context(), connect.NewRequest(&flagsv1.BackfillSubmissionDecisionIdsRequest{DryRun: dry}))
		require.NoError(t, err)
		require.EqualValues(t, 1, result.Msg.GetFilled())
	}
	s.markWrong("flags.submission", id, decision, true)
	approved := s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_APPROVED)
	require.Nil(t, approved.GetAppeal())
	var count int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), "SELECT count(*) FROM appeals WHERE submission_id=$1", id).Scan(&count))
	require.Zero(t, count)
	page := flagsv1connect.NewFlagServiceClient(http.DefaultClient, s.game.baseURL)
	req := connect.NewRequest(&flagsv1.ListMySubmissionsRequest{})
	p.send(req.Header())
	mine, err := page.ListMySubmissions(t.Context(), req)
	require.NoError(t, err)
	require.Len(t, mine.Msg.GetSubmissions(), 1)
	require.Nil(t, mine.Msg.GetSubmissions()[0].GetAppeal())
	require.Equal(t, flagsv1.SubmissionState_SUBMISSION_STATE_APPROVED, mine.Msg.GetSubmissions()[0].GetState())
}

func (s *testSuite) markWrong(task, subject, id string, learn bool) {
	t := s.T()
	ctx := t.Context()
	admin := arbitrationv1connect.NewAdminServiceClient(http.DefaultClient, s.game.consoleURL)
	list, err := admin.ListDecisions(ctx, connect.NewRequest(&arbitrationv1.ListDecisionsRequest{TaskName: task, Subject: subject}))
	require.NoError(t, err)
	require.Len(t, list.Msg.GetDecisions(), 1)
	require.Equal(t, id, list.Msg.GetDecisions()[0].GetDecisionId())
	_, err = admin.MarkDecisionWrong(ctx, connect.NewRequest(&arbitrationv1.MarkDecisionWrongRequest{DecisionId: id, Note: strings.Repeat("x", 501)}))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	mark := func(note string, feedback bool) *arbitrationv1.WrongMark {
		res, err := admin.MarkDecisionWrong(ctx, connect.NewRequest(&arbitrationv1.MarkDecisionWrongRequest{DecisionId: id, Note: note, Learn: feedback}))
		require.NoError(t, err)
		return res.Msg.GetFacts().GetMark()
	}
	first := mark("context overlooked", learn)
	require.Equal(t, "context overlooked", first.GetNote())
	require.Equal(t, learn, first.GetLearn())
	require.True(t, proto.Equal(first, mark("second note", !learn)))
	read, err := admin.GetDecision(ctx, connect.NewRequest(&arbitrationv1.GetDecisionRequest{DecisionId: id}))
	require.NoError(t, err)
	require.True(t, proto.Equal(first, read.Msg.GetFacts().GetMark()))
	wrong, err := admin.ListDecisions(ctx, connect.NewRequest(&arbitrationv1.ListDecisionsRequest{TaskName: task, Subject: subject, MarkedWrongOnly: true}))
	require.NoError(t, err)
	require.Len(t, wrong.Msg.GetDecisions(), 1)
	require.True(t, proto.Equal(first, wrong.Msg.GetDecisions()[0].GetMark()))
	tasks, err := admin.ListTasks(ctx, connect.NewRequest(&arbitrationv1.ListTasksRequest{}))
	require.NoError(t, err)
	var stats *arbitrationv1.TaskStats
	for _, item := range tasks.Msg.GetTasks() {
		if item.GetTaskName() == task {
			stats = item
		}
	}
	require.Positive(t, stats.GetDecisions())
	require.Positive(t, stats.GetMarkedWrong())
	require.Positive(t, stats.GetDollars())
	require.NotNil(t, stats.GetLastDecisionAt())
	client := redis.NewClient(&redis.Options{Addr: s.game.redis.Address, Password: s.game.redis.Password})
	defer func() { _ = client.Close() }()
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		events, err := client.XRange(ctx, "events:arbitration.v1.DecisionMarkedWrong", "-", "+").Result()
		require.NoError(c, err)
		count := 0
		for _, entry := range events {
			var event arbitrationv1.DecisionMarkedWrong
			payload, ok := entry.Values["payload"].(string)
			require.True(c, ok)
			require.NoError(c, proto.Unmarshal([]byte(payload), &event))
			if event.GetDecisionId() == id {
				count++
				require.Equal(c, task, event.GetTaskName())
				require.Equal(c, subject, event.GetSubject())
				require.True(c, proto.Equal(first.GetMarkedAt(), event.GetMarkedAt()))
			}
		}
		require.Equal(c, 1, count)
	}, 10*time.Second, 100*time.Millisecond)
}

func (s *testSuite) TestOnlyAnAdminSessionCanReadOrMarkADecisionOnThePage() {
	t := s.T()
	player := s.game.newPlayer(t)
	page := arbitrationv1connect.NewAdminServiceClient(http.DefaultClient, s.game.adminURL)
	read := connect.NewRequest(&arbitrationv1.ListTasksRequest{})
	player.fromThePage(read.Header())
	_, err := page.ListTasks(t.Context(), read)
	require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	mark := connect.NewRequest(&arbitrationv1.MarkDecisionWrongRequest{})
	player.fromThePage(mark.Header())
	_, err = page.MarkDecisionWrong(t.Context(), mark)
	require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	player.link("decision-operator")
	player.becomeOperator()
	player.adminSignIn("decision-operator")
	player.fromThePage(read.Header())
	_, err = page.ListTasks(t.Context(), read)
	require.NoError(t, err)
	player.fromThePage(mark.Header())
	mark.Msg.DecisionId = "00000000-0000-0000-0000-000000000001"
	mark.Msg.Note = strings.Repeat("x", 501)
	_, err = page.MarkDecisionWrong(t.Context(), mark)
	require.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
}

func (s *testSuite) TestWrongRejectionAnswersThePlayersPendingAppeal() {
	t := s.T()
	p := s.game.newPlayer(t)
	p.link("appealing-founder")
	id := s.submitFlag(p, "Example Hills")
	rejected := s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_REJECTED)
	page := flagsv1connect.NewFlagServiceClient(http.DefaultClient, s.game.baseURL)
	req := connect.NewRequest(&flagsv1.AppealSubmissionRequest{SubmissionId: id})
	p.send(req.Header())
	_, err := page.AppealSubmission(t.Context(), req)
	require.NoError(t, err)
	waiting := s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_WAITING)
	asked := waiting.GetAppeal().GetAskedAt()
	require.NotNil(t, asked)
	require.Nil(t, waiting.GetAppeal().GetAnsweredAt())
	s.markWrong("flags.submission", id, rejected.GetJudgement().GetDecisionId(), false)
	s.waitForSubmission(id, flagsv1.SubmissionState_SUBMISSION_STATE_APPROVED)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		list := connect.NewRequest(&flagsv1.ListMySubmissionsRequest{})
		p.send(list.Header())
		mine, err := page.ListMySubmissions(t.Context(), list)
		require.NoError(c, err)
		require.Len(c, mine.Msg.GetSubmissions(), 1)
		approved := mine.Msg.GetSubmissions()[0]
		require.Equal(c, flagsv1.SubmissionState_SUBMISSION_STATE_APPROVED, approved.GetState())
		require.True(c, proto.Equal(asked, approved.GetAppeal().GetAskedAt()))
		require.NotNil(c, approved.GetAppeal().GetAnsweredAt())
	}, 10*time.Second, 100*time.Millisecond)
}
