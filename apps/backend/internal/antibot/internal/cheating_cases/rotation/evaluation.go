// Package rotation prepares a bounded, anonymous summary of a frozen case. It cannot issue sanctions.
package rotation

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	bot "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	support "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_cheating_case_handler/cheating_case_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/reviewclient"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

//go:embed instructions.md
var instructions string

const schema = `{"type":"object","additionalProperties":false,"properties":{"verdict":{"type":"string","enum":["investigate","clear","review"]},"why":{"type":"string"}},"required":["verdict","why"]}`

type Outcomes interface {
	GetReportOutcomes(context.Context, *connect.Request[support.GetReportOutcomesRequest]) (*connect.Response[support.GetReportOutcomesResponse], error)
}

type feed struct {
	db       cppg.Conn
	outcomes Outcomes
}

func Evaluations(client reviewclient.Client, db cppg.Conn, outcomes Outcomes, log *slog.Logger) reviewclient.Runner {
	f := feed{db: db, outcomes: outcomes}
	return reviewclient.Runner{
		Client: client, Logger: log, Task: v1.Task_TASK_CHEATING_REPORT,
		Instructions: []*v1.Instruction{{Text: instructions}}, Schema: schema, Observe: f.observe, Project: project,
	}
}

func project(a *v1.ToProject) (v1.Decision, string) {
	var output struct {
		Verdict string
		Why     string
	}
	if err := json.Unmarshal([]byte(a.GetAnswer()), &output); err != nil {
		return v1.Decision_DECISION_UNSPECIFIED, ""
	}
	switch output.Verdict {
	case "investigate":
		return v1.Decision_DECISION_INVESTIGATE, output.Why
	case "clear":
		return v1.Decision_DECISION_CLEAR, output.Why
	case "review":
		return v1.Decision_DECISION_REVIEW, output.Why
	default:
		return v1.Decision_DECISION_UNSPECIFIED, ""
	}
}

type account struct {
	Label    string `json:"label"`
	Takes    uint32 `json:"takes"`
	Active   uint32 `json:"active_seconds"`
	Networks int    `json:"networks"`
	AgeHours *int64 `json:"age_hours,omitempty"`
}
type pair struct {
	First    string  `json:"first"`
	Second   string  `json:"second"`
	Shared   uint32  `json:"shared_seconds"`
	Chance   float64 `json:"chance_seconds"`
	Switches uint32  `json:"switches_under_60s"`
	Gaps     []int64 `json:"shortest_gaps_seconds"`
}
type evidence struct {
	Window   int64     `json:"window_hours"`
	Accounts []account `json:"accounts"`
	Pairs    []pair    `json:"pairs"`
}

// Allowlist numeric facts. In particular do not serialize the admin response, even with selected fields blanked.
func summarize(c *bot.GetCheatingCaseResponse) (string, error) {
	summary := evidence{Window: int64(c.GetUntil().AsTime().Sub(c.GetSince().AsTime()).Hours())}
	for _, a := range c.GetAccounts() {
		item := account{Label: a.GetLabel(), Takes: a.GetTakes(), Active: a.GetActiveSeconds(), Networks: len(a.GetScopes())}
		if a.GetMadeAt() != nil {
			age := int64(c.GetUntil().AsTime().Sub(a.GetMadeAt().AsTime()).Hours())
			item.AgeHours = &age
		}
		summary.Accounts = append(summary.Accounts, item)
	}
	for _, p := range c.GetPairs() {
		if p.GetFirst() != "A1" && p.GetSecond() != "A1" {
			continue
		}
		item := pair{First: p.GetFirst(), Second: p.GetSecond(), Shared: p.GetSharedSeconds(), Chance: p.GetChanceSeconds(), Switches: p.GetHandOverCount()}
		for _, h := range p.GetHandOvers() {
			item.Gaps = append(item.Gaps, int64(h.GetTookAt().AsTime().Sub(h.GetLeftAt().AsTime()).Seconds()))
		}
		summary.Pairs = append(summary.Pairs, item)
	}
	encoded, err := json.Marshal(summary)
	if err != nil {
		return "", fmt.Errorf("encode the ring's counts: %w", err)
	}
	return string(encoded), nil
}

func (f feed) observe(ctx context.Context, work *v1.SyncEvaluationsResponse) ([]*v1.Observation, error) {
	// Reconstructed cases can describe a different day. Very large rings need manual investigation and
	// must not trigger a quadratic pair read on the game server.
	after := time.Unix(0, 0).UTC()
	if work.GetCapturedAt() != nil {
		after = work.GetCapturedAt().AsTime()
	}
	rows, err := f.db.On(ctx).QueryContext(ctx, `SELECT report_id,frozen_at FROM cheating_cases c
 WHERE capture='report' AND (frozen_at,report_id::text)>($1,$2)
 AND (SELECT count(*) FROM cheating_case_accounts a WHERE a.report_id=c.report_id) BETWEEN 1 AND 20
 AND EXISTS (SELECT 1 FROM cheating_case_accounts a WHERE a.report_id=c.report_id AND a.reported AND a.account IS NOT NULL)
 ORDER BY frozen_at,report_id::text LIMIT 4`, after, work.GetLastSubject())
	if err != nil {
		return nil, fmt.Errorf("read new cases: %w", err)
	}
	defer func() { _ = rows.Close() }()
	observations := make([]*v1.Observation, 0, len(work.GetSubjects())+4)
	for rows.Next() {
		var id string
		var at time.Time
		if err := rows.Scan(&id, &at); err != nil {
			return nil, fmt.Errorf("read a case: %w", err)
		}
		observations = append(observations, &v1.Observation{Subject: id, CapturedAt: timestamppb.New(at), NeedsOpinion: true})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read frozen cases: %w", err)
	}
	reader := cheating_case_query.NewPostgresQuery(f.db)
	for _, o := range observations {
		id, err := cheating_cases.ReportIDOf(o.GetSubject())
		if err != nil {
			return nil, fmt.Errorf("read the report id: %w", err)
		}
		c, err := reader.CheatingCase(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("read the frozen evidence: %w", err)
		}
		o.Evidence, err = summarize(c)
		if err != nil {
			return nil, err
		}
	}
	for _, id := range work.GetSubjects() {
		observations = append(observations, &v1.Observation{Subject: id, NeedsOpinion: true})
	}
	if len(observations) == 0 {
		return observations, nil
	}
	ids := make([]string, 0, len(observations))
	for _, o := range observations {
		ids = append(ids, o.GetSubject())
	}
	res, err := f.outcomes.GetReportOutcomes(ctx, connect.NewRequest(&support.GetReportOutcomesRequest{ReportIds: ids}))
	if err != nil {
		return nil, fmt.Errorf("ask about the reports: %w", err)
	}
	for _, o := range observations {
		switch res.Msg.GetOutcomes()[o.GetSubject()] {
		case support.ReportOutcome_REPORT_OUTCOME_ACTED:
			o.Resolved = v1.Decision_DECISION_INVESTIGATE
		case support.ReportOutcome_REPORT_OUTCOME_DISMISSED:
			o.Resolved = v1.Decision_DECISION_CLEAR
		}
	}
	return observations, nil
}
