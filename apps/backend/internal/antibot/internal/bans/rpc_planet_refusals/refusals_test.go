package rpc_planet_refusals_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans/rpc_planet_refusals"
)

type planet struct {
	asked []proto.Message
	err   error
}

func (p *planet) RefuseCaller(
	_ context.Context, req *connect.Request[planetv1.RefuseCallerRequest],
) (*connect.Response[planetv1.RefuseCallerResponse], error) {
	p.asked = append(p.asked, req.Msg)
	if p.err != nil {
		return nil, p.err
	}
	return connect.NewResponse(&planetv1.RefuseCallerResponse{}), nil
}

func (p *planet) AdmitCaller(
	_ context.Context, req *connect.Request[planetv1.AdmitCallerRequest],
) (*connect.Response[planetv1.AdmitCallerResponse], error) {
	p.asked = append(p.asked, req.Msg)
	if p.err != nil {
		return nil, p.err
	}
	return connect.NewResponse(&planetv1.AdmitCallerResponse{}), nil
}

const account = "01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e5f"

var at = time.Date(2026, 10, 26, 20, 0, 0, 0, time.UTC)

func TestARunningBanAsksPlanetToRefuseItsCallerUntilItEnds(t *testing.T) {
	asked := &planet{}

	require.NoError(t, rpc_planet_refusals.New(asked).Enforce(t.Context(), bans.Caller{Scope: "2001:db8::/64"}, at.Add(time.Hour), at))

	require.Len(t, asked.asked, 1)
	assert.True(t, proto.Equal(&planetv1.RefuseCallerRequest{
		Caller:    &planetv1.RefuseCallerRequest_Scope{Scope: "2001:db8::/64"},
		Until:     timestamppb.New(at.Add(time.Hour)),
		DecidedAt: timestamppb.New(at),
	}, asked.asked[0]), "%v", asked.asked[0])
}

func TestABanThatEndedAsksPlanetToAdmitItsCaller(t *testing.T) {
	asked := &planet{}

	require.NoError(t, rpc_planet_refusals.New(asked).Enforce(t.Context(), bans.Caller{Account: account}, at, at))

	require.Len(t, asked.asked, 1)
	assert.True(t, proto.Equal(&planetv1.AdmitCallerRequest{
		Caller:    &planetv1.AdmitCallerRequest_AccountId{AccountId: account},
		DecidedAt: timestamppb.New(at),
	}, asked.asked[0]), "%v", asked.asked[0])
}

func TestARefusalForGoodIsTold(t *testing.T) {
	for _, code := range []connect.Code{connect.CodeInvalidArgument, connect.CodeFailedPrecondition} {
		err := rpc_planet_refusals.New(&planet{err: connect.NewError(code, errors.New("no"))}).
			Enforce(t.Context(), bans.Caller{Account: account}, at.Add(time.Hour), at)

		require.ErrorIs(t, err, bans.ErrRefused, code)
	}
}

func TestAnyOtherErrorIsNoAnswer(t *testing.T) {
	err := rpc_planet_refusals.New(&planet{err: connect.NewError(connect.CodeUnavailable, errors.New("down"))}).
		Enforce(t.Context(), bans.Caller{Account: account}, at.Add(time.Hour), at)

	require.Error(t, err)
	assert.NotErrorIs(t, err, bans.ErrRefused)
}
