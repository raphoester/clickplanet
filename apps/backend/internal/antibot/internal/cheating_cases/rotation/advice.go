package rotation

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"connectrpc.com/connect"

	bot "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_cheating_case_handler/cheating_case_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

//go:embed instructions.md
var instructions string

const schema = `{"type":"object","additionalProperties":false,"properties":{"verdict":{"type":"string","enum":["investigate","clear","review"]},"why":{"type":"string"}},"required":["verdict","why"]}`

const Task = "antibot.cheating_report"

type Client interface {
	Arbitrate(context.Context, *connect.Request[v1.ArbitrateRequest]) (*connect.Response[v1.ArbitrateResponse], error)
}

type Advisor struct {
	Client Client
	Cases  *cheating_case_query.PostgresQuery
	DB     cppg.Conn
}

func (a Advisor) Advise(ctx context.Context, id cheating_cases.ReportID) error {
	c, err := a.Cases.CheatingCase(ctx, id)
	if err != nil {
		return fmt.Errorf("read evidence: %w", err)
	}
	if c.GetBackfilled() || c.GetDecisionId() != "" || !eligible(c.GetAccounts()) {
		return nil
	}
	facts, err := summarize(c)
	if err != nil {
		return err
	}
	request := &v1.ArbitrateRequest{
		TaskName: Task, Subject: id.String(), AnswerSchema: schema,
		Instructions: []*v1.Instruction{{Text: instructions}},
		Content:      &v1.Content{Blocks: []*v1.Block{{Kind: &v1.Block_Text{Text: facts}}}},
	}
	res, err := a.Client.Arbitrate(ctx, connect.NewRequest(request))
	if err != nil {
		return fmt.Errorf("ask for advice: %w", err)
	}
	if res.Msg.GetDecisionId() == "" {
		return nil
	}
	verdict, why := suggestion(res.Msg.GetAnswered().GetText())
	if _, err := a.DB.On(ctx).ExecContext(ctx, `
UPDATE cheating_cases SET decision_id = $2, suggestion = $3::advice, why = $4
WHERE report_id = $1 AND decision_id = ''
`, id.String(), res.Msg.GetDecisionId(), verdict, why); err != nil {
		return fmt.Errorf("keep advice: %w", err)
	}
	return nil
}

func eligible(accounts []*bot.CaseAccount) bool {
	if len(accounts) > 20 {
		return false
	}
	for _, a := range accounts {
		if a.GetReported() && a.GetAccountId() != "" {
			return true
		}
	}
	return false
}

func suggestion(text string) (string, string) {
	var out struct {
		Verdict string
		Why     string
	}
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return "", ""
	}
	switch out.Verdict {
	case "investigate", "clear", "review":
		return out.Verdict, out.Why
	}
	return "", ""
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
