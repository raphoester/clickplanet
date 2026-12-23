package get_allegiance_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_allegiance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type stubQuery struct {
	asked []allegiances.Account
	flag  string
}

func (s *stubQuery) Allegiance(_ context.Context, account allegiances.Account) (*planetv1.GetAllegianceResponse, error) {
	s.asked = append(s.asked, account)
	if s.flag != "" {
		return &planetv1.GetAllegianceResponse{Allegiance: &planetv1.Allegiance{CountryId: s.flag}}, nil
	}
	return &planetv1.GetAllegianceResponse{}, nil
}

type supports string

func (s supports) SupportOf(account string) clicks.Support {
	if account != string(s) {
		return clicks.Support{}
	}
	return clicks.Support{Opening: clicks.MapVersion{Epoch: 20, Seq: 37}, Flag: "void", Supporting: true, ChangeableAt: time.Unix(60, 0)}
}

func TestActiveSideReplacesOnlyThePledgedAccountsFlag(t *testing.T) {
	h := get_allegiance_handler.New(&stubQuery{flag: "fr"})
	h.Support = supports("one")
	req := connect.NewRequest(&planetv1.GetAllegianceRequest{})
	res, err := h.GetAllegiance(cpctx.AddAccountToContext(t.Context(), "one"), req)
	require.NoError(t, err)
	require.Equal(t, "void", res.Msg.GetAllegiance().GetCountryId())
	require.True(t, res.Msg.GetAllegiance().GetPolicy().GetNoBonuses())
	require.True(t, res.Msg.GetAllegiance().GetPolicy().GetNoMissions())
	require.True(t, res.Msg.GetAllegiance().GetPolicy().GetNoStakes())
	side := res.Msg.GetAllegiance().GetOccupation()
	require.True(t, side.GetSupporting())
	require.EqualValues(t, 20, side.GetOpening().GetEpoch())
	require.EqualValues(t, 37, side.GetOpening().GetSeq())
	require.EqualValues(t, 60000, side.GetChangeableAtUnixMs())
	other, err := h.GetAllegiance(cpctx.AddAccountToContext(t.Context(), "two"), req)
	require.NoError(t, err)
	require.Nil(t, other.Msg.GetAllegiance().GetOccupation())
	require.Equal(t, "fr", other.Msg.GetAllegiance().GetCountryId())
	require.Nil(t, other.Msg.GetAllegiance().GetPolicy())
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
