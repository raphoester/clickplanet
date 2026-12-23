package get_allegiance_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_allegiance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type stubQuery struct {
	asked []allegiances.Account
}

func (s *stubQuery) Allegiance(_ context.Context, account allegiances.Account) (*planetv1.GetAllegianceResponse, error) {
	s.asked = append(s.asked, account)
	return &planetv1.GetAllegianceResponse{}, nil
}

func TestARejectedSessionDoesNotReadAsNoFlag(t *testing.T) {
	query := &stubQuery{}
	req := connect.NewRequest(&planetv1.GetAllegianceRequest{})
	req.Header().Set(cpconnect.SessionHeader, "rejected")

	res, err := get_allegiance_handler.New(query).GetAllegiance(t.Context(), req)

	require.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	assert.Nil(t, res)
	assert.Empty(t, query.asked)
}

func TestACallerWithoutATokenCanReadAnEmptyAllegiance(t *testing.T) {
	query := &stubQuery{}
	req := connect.NewRequest(&planetv1.GetAllegianceRequest{})

	res, err := get_allegiance_handler.New(query).GetAllegiance(t.Context(), req)

	require.NoError(t, err)
	assert.Nil(t, res.Msg.GetAllegiance())
	assert.Equal(t, []allegiances.Account{allegiances.NoAccount}, query.asked)
}

func TestAnIdentifiedPlayerMayHaveNoFlag(t *testing.T) {
	const account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	query := &stubQuery{}
	req := connect.NewRequest(&planetv1.GetAllegianceRequest{})
	req.Header().Set(cpconnect.SessionHeader, "accepted")

	res, err := get_allegiance_handler.New(query).GetAllegiance(cpctx.AddAccountToContext(t.Context(), account), req)

	require.NoError(t, err)
	assert.Nil(t, res.Msg.GetAllegiance())
	assert.Equal(t, []allegiances.Account{account}, query.asked)
}
