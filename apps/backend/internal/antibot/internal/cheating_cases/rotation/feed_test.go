package rotation

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	support "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

type outcomes map[string]support.ReportOutcome

func (o outcomes) GetReportOutcomes(_ context.Context, _ *connect.Request[support.GetReportOutcomesRequest]) (*connect.Response[support.GetReportOutcomesResponse], error) {
	return connect.NewResponse(&support.GetReportOutcomesResponse{Outcomes: o}), nil
}

func TestFeedReadsOnlyLiveFreezesAndOnlyReadsTheAggregatesOnce(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "antibot", migrations.FS)
	ctx := t.Context()
	at := time.Date(2026, 1, 1, 12, 34, 56, 0, time.UTC)
	subject := cheating_cases.AccountID(uuid.New())
	frozen := cheating_cases.NewPostgresProjection(db)
	add := func(kind cheating_cases.Capture) string {
		report := cheating_cases.ReportID(uuid.New())
		require.NoError(t, frozen.Keep(ctx, cheating_cases.Case{
			Report:   cheating_cases.Report{ID: report, Reporter: cheating_cases.AccountID(uuid.New()), Reported: subject, Text: "private", At: at},
			FrozenAt: at, Since: at.Add(-72 * time.Hour), Until: at, Capture: kind,
			Accounts: []cheating_cases.Account{{Label: "A1", Account: subject, Reported: true, Takes: []cheating_cases.Take{{At: at, Tile: 1, Flag: "fr", Scope: "S1"}}}},
		}))
		return report.String()
	}
	add(cheating_cases.Backfill)
	initial := add(cheating_cases.AtReport)
	source := feed{db: db, outcomes: outcomes{initial: support.ReportOutcome_REPORT_OUTCOME_DISMISSED}}
	obs, err := source.observe(ctx, &v1.SyncEvaluationsResponse{})
	require.NoError(t, err)
	require.Len(t, obs, 1)
	require.Equal(t, initial, obs[0].GetSubject())
	require.Equal(t, v1.Decision_DECISION_CLEAR, obs[0].GetResolved())
	require.Contains(t, obs[0].GetEvidence(), "A1")
	require.NotContains(t, obs[0].GetEvidence(), subject.String())
	require.NotContains(t, obs[0].GetEvidence(), "private")
	obs, err = source.observe(ctx, &v1.SyncEvaluationsResponse{CapturedAt: timestamppb.New(at), LastSubject: initial, Subjects: []string{initial}})
	require.NoError(t, err)
	require.Len(t, obs, 1)
	require.Empty(t, obs[0].GetEvidence())
}
