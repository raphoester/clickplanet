package decision_query_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_handler/decision_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/postgres_decision_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func TestADecisionIsShownAsSentWithItsPicturesAsTheirFingerprints(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)
	decision, err := decisions.TestDecision(decisions.DecisionID{15: 1}, decisions.Task("example.report"), "report-1", at).Restore()
	require.NoError(t, err)
	require.NoError(t, postgres_decision_store.New(db).Save(t.Context(), decision))

	shown, err := decision_query.NewPostgresQuery(db).Decision(t.Context(), uuid.UUID{15: 1})
	require.NoError(t, err)

	assert.Equal(t, "example.report", shown.GetFacts().GetTaskName())
	assert.Equal(t, arbitrationv1.Origin_ORIGIN_LIVE, shown.GetFacts().GetOrigin())
	assert.Equal(t, "report-1", shown.GetFacts().GetSubject())
	assert.Equal(t, uint64(3000), shown.GetFacts().GetInputTokens())
	assert.Nil(t, shown.GetFacts().GetErasedAt())
	assert.Equal(t, uint32(4000), shown.GetMaxTokens())
	assert.JSONEq(t, `{"type":"object"}`, shown.GetAnswerSchema())
	assert.JSONEq(t, `{"id":"msg_1"}`, shown.GetAnswer())
	require.Len(t, shown.GetInstructions(), 2)
	assert.True(t, proto.Equal(&arbitrationv1.Instruction{Text: "# The policy", Cached: true}, shown.GetInstructions()[1]))
	require.Len(t, shown.GetContent(), 3)
	assert.Equal(t, "Report 1.", shown.GetContent()[0].GetText())
	assert.Equal(t, "image/png", shown.GetContent()[1].GetPicture().GetMediaType())
	assert.Equal(t, uint64(3), shown.GetContent()[1].GetPicture().GetSize())
	sum := sha256.Sum256([]byte("png"))
	assert.Equal(t, hex.EncodeToString(sum[:]), shown.GetContent()[1].GetPicture().GetSha256())
	assert.Equal(t, "https://example.com/a.gif", shown.GetContent()[2].GetPictureLink().GetUrl())

	_, err = decision_query.NewPostgresQuery(db).Decision(t.Context(), uuid.UUID{15: 9})
	require.ErrorIs(t, err, decision_query.ErrUnknownDecision)
}

func TestAnErasedDecisionShowsItsFactsAlone(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)
	decision, err := decisions.TestDecision(decisions.DecisionID{15: 1}, decisions.Task("example.report"), "report-1", at).Restore()
	require.NoError(t, err)
	require.NoError(t, postgres_decision_store.New(db).Save(t.Context(), decision.Erased(at.Add(time.Hour))))

	shown, err := decision_query.NewPostgresQuery(db).Decision(t.Context(), uuid.UUID{15: 1})
	require.NoError(t, err)

	assert.Empty(t, shown.GetContent())
	assert.Empty(t, shown.GetAnswer())
	assert.Equal(t, at.Add(time.Hour), shown.GetFacts().GetErasedAt().AsTime())
	assert.Equal(t, "claude-haiku-5-5", shown.GetFacts().GetModel())
}
