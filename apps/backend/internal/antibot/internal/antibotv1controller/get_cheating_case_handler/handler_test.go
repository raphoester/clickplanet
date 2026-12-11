package get_cheating_case_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_cheating_case_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/get_cheating_case_handler/cheating_case_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

const reportID = "00000000-0000-4000-8000-0000000000f1"

var (
	until    = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	since    = until.Add(-1000 * time.Second)
	reporter = account("00000000-0000-4000-8000-00000000000c")
	reported = account("00000000-0000-4000-8000-00000000000a")
	sibling  = account("00000000-0000-4000-8000-00000000000b")
)

func account(id string) cheating_cases.AccountID {
	parsed, err := cheating_cases.AccountIDOf(id)
	if err != nil {
		panic(err)
	}
	return parsed
}

func second(n int) time.Time { return since.Add(time.Duration(n) * time.Second) }

func keep(t *testing.T, db *cppg.Postgres) {
	t.Helper()
	id, err := cheating_cases.ReportIDOf(reportID)
	require.NoError(t, err)
	require.NoError(t, cheating_cases.NewPostgresProjection(db).Keep(t.Context(), cheating_cases.Case{
		Report:   cheating_cases.Report{ID: id, Reporter: reporter, Reported: reported, Text: "a bot", At: until},
		FrozenAt: until.Add(time.Second), Capture: cheating_cases.Backfill, Since: since, Until: until,
		Accounts: []cheating_cases.Account{
			{Label: "A1", Account: reported, Reported: true, MadeAt: until.Add(-48 * time.Hour), Takes: []cheating_cases.Take{
				{At: second(10), Scope: "S1"},
				{At: second(10), Scope: "S1"},
				{At: second(20), Scope: "S2"},
				{At: second(100), Scope: "S1"},
			}},
			{Label: "A2", Account: sibling, Takes: []cheating_cases.Take{
				{At: second(20), Scope: "S1"},
				{At: second(50), Scope: "S1"},
				{At: second(130), Scope: "S1"},
				{At: second(500), Scope: "S1"},
			}},
			{Label: "A3"},
		},
	}))
}

func TestTheCaseReadsAsNumbersNeverAsTakes(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	keep(t, db)
	handler := get_cheating_case_handler.New(cheating_case_query.NewPostgresQuery(db))

	res, err := handler.GetCheatingCase(t.Context(), connect.NewRequest(&antibotv1.GetCheatingCaseRequest{ReportId: reportID}))

	require.NoError(t, err)
	over := func(from, to string, left, took int) *antibotv1.HandOver {
		return &antibotv1.HandOver{From: from, To: to, LeftAt: timestamppb.New(second(left)), TookAt: timestamppb.New(second(took))}
	}
	want := &antibotv1.GetCheatingCaseResponse{
		ReportId: reportID, ReporterAccountId: reporter.String(), Text: "a bot",
		ReportedAt: timestamppb.New(until), FrozenAt: timestamppb.New(until.Add(time.Second)), Backfilled: true,
		Since: timestamppb.New(since), Until: timestamppb.New(until),
		Accounts: []*antibotv1.CaseAccount{
			{
				Label: "A1", AccountId: reported.String(), Reported: true, MadeAt: timestamppb.New(until.Add(-48 * time.Hour)),
				FirstTakeAt: timestamppb.New(second(10)), LastTakeAt: timestamppb.New(second(100)), Takes: 4, ActiveSeconds: 3,
				Scopes: []string{"S1", "S2"},
			},
			{
				Label: "A2", AccountId: sibling.String(),
				FirstTakeAt: timestamppb.New(second(20)), LastTakeAt: timestamppb.New(second(500)), Takes: 4, ActiveSeconds: 4,
				Scopes: []string{"S1"},
			},
			{Label: "A3"},
		},
		Pairs: []*antibotv1.CasePair{
			{
				First: "A1", Second: "A2", SharedSeconds: 1, ChanceSeconds: 3.0 * 4.0 / 1000.0, HandOverCount: 3,
				HandOvers: []*antibotv1.HandOver{over("A1", "A2", 20, 20), over("A1", "A2", 100, 130), over("A2", "A1", 50, 100)},
			},
			{First: "A1", Second: "A3"},
			{First: "A2", Second: "A3"},
		},
	}
	assert.True(t, proto.Equal(want, res.Msg), "got %v", res.Msg)
}

func TestAForgottenAccountReadsWithNoID(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	keep(t, db)
	require.NoError(t, cheating_cases.NewPostgresProjection(db).Forget(t.Context(), reporter))
	require.NoError(t, cheating_cases.NewPostgresProjection(db).Forget(t.Context(), sibling))
	handler := get_cheating_case_handler.New(cheating_case_query.NewPostgresQuery(db))

	res, err := handler.GetCheatingCase(t.Context(), connect.NewRequest(&antibotv1.GetCheatingCaseRequest{ReportId: reportID}))

	require.NoError(t, err)
	assert.Empty(t, res.Msg.GetReporterAccountId())
	assert.Empty(t, res.Msg.GetAccounts()[1].GetAccountId())
	assert.Equal(t, uint32(4), res.Msg.GetAccounts()[1].GetTakes())
}

func TestAReportWithNoCaseIsNotFound(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	handler := get_cheating_case_handler.New(cheating_case_query.NewPostgresQuery(db))

	_, err := handler.GetCheatingCase(t.Context(), connect.NewRequest(&antibotv1.GetCheatingCaseRequest{ReportId: reportID}))

	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
}

func TestABadReportIDIsRefused(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	handler := get_cheating_case_handler.New(cheating_case_query.NewPostgresQuery(db))

	_, err := handler.GetCheatingCase(t.Context(), connect.NewRequest(&antibotv1.GetCheatingCaseRequest{ReportId: "nope"}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
