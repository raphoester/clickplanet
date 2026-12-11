package calls_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/list_calls_handler/calls_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/postgres_call_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func TestASubjectsCallsAreListedTheLatestFirst(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)
	store := postgres_call_store.New(db)
	for _, seeded := range []calls.Snapshot{
		calls.TestCall(calls.CallID{15: 1}, calls.ChatReport, "report-1", at),
		calls.TestCall(calls.CallID{15: 2}, calls.ChatReport, "report-1", at.Add(time.Hour)),
		calls.TestCall(calls.CallID{15: 3}, calls.ChatReport, "report-2", at),
		calls.TestCall(calls.CallID{15: 4}, calls.FlagSubmission, "report-1", at),
	} {
		call, err := seeded.Restore()
		require.NoError(t, err)
		require.NoError(t, store.Save(t.Context(), call))
	}

	found, err := calls_query.NewPostgresQuery(db).Calls(t.Context(), calls.ChatReport, "report-1")
	require.NoError(t, err)

	require.Len(t, found, 2)
	assert.Equal(t, calls.CallID{15: 2}.String(), found[0].GetCallId())
	assert.Equal(t, calls.CallID{15: 1}.String(), found[1].GetCallId())
	assert.InDelta(t, 0.0005, found[0].GetDollars(), 1e-12)
}
