package rotation

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	bot "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
)

func TestOnlyBoundedCasesWithTheReportedAccountGetAdvice(t *testing.T) {
	accounts := make([]*bot.CaseAccount, 21)
	accounts[0] = &bot.CaseAccount{Reported: true, AccountId: "example"}
	require.True(t, eligible(accounts[:1]))
	require.False(t, eligible(accounts))
	accounts[0].AccountId = ""
	require.False(t, eligible(accounts[:1]))
}

func TestFrozenSummaryExcludesIdentifiersTimesFreeTextAndUnrelatedPairs(t *testing.T) {
	at := time.Date(2026, 1, 1, 12, 34, 56, 0, time.UTC)
	summary, err := summarize(&bot.GetCheatingCaseResponse{
		ReportId: "secret-report", ReporterAccountId: "secret-reporter", Text: "secret allegation",
		Since: timestamppb.New(at.Add(-72 * time.Hour)), Until: timestamppb.New(at),
		Accounts: []*bot.CaseAccount{{Label: "A1", Reported: true, AccountId: "secret-account", Takes: 23, ActiveSeconds: 12, Scopes: []string{"secret-network"}, MadeAt: timestamppb.New(at.Add(-2 * time.Hour))}},
		Pairs:    []*bot.CasePair{{First: "A1", Second: "A2", SharedSeconds: 4, ChanceSeconds: 2.5, HandOverCount: 14, HandOvers: []*bot.HandOver{{LeftAt: timestamppb.New(at.Add(-time.Second)), TookAt: timestamppb.New(at)}}}, {First: "A2", Second: "A3"}},
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"window_hours":72,"accounts":[{"label":"A1","takes":23,"active_seconds":12,"networks":1,"age_hours":2}],"pairs":[{"first":"A1","second":"A2","shared_seconds":4,"chance_seconds":2.5,"switches_under_60s":14,"shortest_gaps_seconds":[1]}]}`, summary)
}
