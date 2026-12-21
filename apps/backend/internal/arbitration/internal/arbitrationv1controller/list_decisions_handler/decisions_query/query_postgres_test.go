package decisions_query_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/list_decisions_handler/decisions_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/postgres_decision_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func TestASubjectsDecisionsAreListedTheLatestFirst(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)
	store := postgres_decision_store.New(db)
	for _, seeded := range []decisions.Snapshot{
		decisions.TestDecision(decisions.DecisionID{15: 1}, decisions.Task("example.report"), "report-1", at),
		decisions.TestDecision(decisions.DecisionID{15: 2}, decisions.Task("example.report"), "report-1", at.Add(time.Hour)),
		decisions.TestDecision(decisions.DecisionID{15: 3}, decisions.Task("example.report"), "report-2", at),
		decisions.TestDecision(decisions.DecisionID{15: 4}, decisions.Task("example.submission"), "report-1", at),
	} {
		blocks := seeded.Content.Blocks
		blocks[0], blocks[1] = blocks[1], blocks[0]
		blocks[1].Kind = &arbitrationv1.Block_Text{Text: strings.Repeat("é", 121)}
		decision, err := seeded.Restore()
		require.NoError(t, err)
		require.NoError(t, store.Save(t.Context(), decision))
	}

	found, err := decisions_query.NewPostgresQuery(db).Decisions(t.Context(), decisions.Task("example.report"), "report-1", false, "", 50)
	require.NoError(t, err)

	require.Len(t, found, 2)
	assert.Equal(t, strings.Repeat("é", 120), found[0].GetExcerpt())
	assert.Equal(t, decisions.DecisionID{15: 2}.String(), found[0].GetDecisionId())
	assert.Equal(t, decisions.DecisionID{15: 1}.String(), found[1].GetDecisionId())
	assert.InDelta(t, 0.0005, found[0].GetDollars(), 1e-12)
	query := decisions_query.NewPostgresQuery(db)
	page, err := query.Decisions(t.Context(), "example.report", "", false, found[0].GetDecisionId(), 1)
	require.NoError(t, err)
	require.Len(t, page, 1)
	assert.Equal(t, decisions.DecisionID{15: 3}.String(), page[0].GetDecisionId())
	page, err = query.Decisions(t.Context(), "example.report", "", false, page[0].GetDecisionId(), 1)
	require.NoError(t, err)
	require.Len(t, page, 1)
	assert.Equal(t, decisions.DecisionID{15: 1}.String(), page[0].GetDecisionId())
	wrong, err := query.Decisions(t.Context(), "example.report", "", true, "", 50)
	require.NoError(t, err)
	assert.Empty(t, wrong)
}
