package rpc_planet_grants_test

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/rpc_planet_grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type planet struct {
	asked []*planetv1.InternalGrantChargesRequest
	kept  uint32
	err   error
}

func (p *planet) GrantCharges(
	_ context.Context, req *connect.Request[planetv1.InternalGrantChargesRequest],
) (*connect.Response[planetv1.InternalGrantChargesResponse], error) {
	p.asked = append(p.asked, req.Msg)
	if p.err != nil {
		return nil, p.err
	}
	return connect.NewResponse(&planetv1.InternalGrantChargesResponse{Kept: p.kept}), nil
}

var grant = purchases.Grant{Purchase: purchases.ID{15: 1}, Account: wallets.AccountID{15: 2}, Item: "mine", Quantity: 2}

func TestAPurchaseIsGrantedForGoodUnderItsIDAndAnswersWhatWasKept(t *testing.T) {
	asked := &planet{kept: 1}

	kept, err := rpc_planet_grants.New(asked).Grant(t.Context(), grant)
	require.NoError(t, err)

	assert.Equal(t, uint32(1), kept)
	require.Len(t, asked.asked, 1)
	assert.True(t, proto.Equal(&planetv1.InternalGrantChargesRequest{
		GrantId: "00000000-0000-0000-0000-000000000001", AccountId: "00000000-0000-0000-0000-000000000002",
		Kind: planetv1.BonusKind_BONUS_KIND_MINE, Amount: 2, Lasting: true,
	}, asked.asked[0]), "%v", asked.asked[0])
}

func TestARefusalForGoodIsTold(t *testing.T) {
	_, err := rpc_planet_grants.New(&planet{err: connect.NewError(connect.CodeInvalidArgument, errors.New("no"))}).Grant(t.Context(), grant)

	require.ErrorIs(t, err, purchases.ErrRefused)
}

func TestStorageGoesToPlanetAsALastingCapacityGrant(t *testing.T) {
	asked := &planet{kept: 2}
	upgrade := grant
	upgrade.Item = offers.SpreadCapacity
	kept, err := rpc_planet_grants.New(asked).Grant(t.Context(), upgrade)
	require.NoError(t, err)
	assert.Equal(t, uint32(2), kept)
	require.Len(t, asked.asked, 1)
	req := asked.asked[0]
	assert.True(t, req.GetLasting())
	assert.True(t, req.GetCapacity())
	assert.Equal(t, planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS, req.GetKind())
	assert.Equal(t, uint32(2), req.GetAmount())
}

func TestAnyOtherErrorIsNoAnswer(t *testing.T) {
	_, err := rpc_planet_grants.New(&planet{err: connect.NewError(connect.CodeUnavailable, errors.New("down"))}).Grant(t.Context(), grant)

	require.Error(t, err)
	assert.NotErrorIs(t, err, purchases.ErrRefused)
}
