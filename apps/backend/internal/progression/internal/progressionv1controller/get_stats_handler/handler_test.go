package get_stats_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_stats_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type stubQuery struct {
	asked []accounts.AccountID
}

func (s *stubQuery) Stats(_ context.Context, account accounts.AccountID) (*progressionv1.GetStatsResponse, error) {
	s.asked = append(s.asked, account)
	return &progressionv1.GetStatsResponse{Stats: &progressionv1.Stats{TilesTaken: 7}}, nil
}

func TestTheCallerReadsItsOwnStats(t *testing.T) {
	query := &stubQuery{}
	ctx := cpctx.AddAccountToContext(t.Context(), accounts.AccountID{15: 1}.String())

	res, err := get_stats_handler.New(query).GetStats(ctx, connect.NewRequest(&progressionv1.GetStatsRequest{}))

	require.NoError(t, err)
	assert.Equal(t, uint64(7), res.Msg.GetStats().GetTilesTaken())
	assert.Equal(t, []accounts.AccountID{{15: 1}}, query.asked)
	assert.Empty(t, res.Header().Get("Cache-Control"), "the answer is the caller's own")
}

func TestNoCallerReadsNothing(t *testing.T) {
	query := &stubQuery{}

	_, err := get_stats_handler.New(query).GetStats(t.Context(), connect.NewRequest(&progressionv1.GetStatsRequest{}))

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	assert.Empty(t, query.asked)
}
