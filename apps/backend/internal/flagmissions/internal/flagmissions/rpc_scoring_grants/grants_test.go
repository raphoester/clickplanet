package rpc_scoring_grants_test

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

	scoringv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions/rpc_scoring_grants"
)

type scoring struct {
	asked []*scoringv1.GrantPointsRequest
	err   error
}

func (s *scoring) GrantPoints(
	_ context.Context, req *connect.Request[scoringv1.GrantPointsRequest],
) (*connect.Response[scoringv1.GrantPointsResponse], error) {
	s.asked = append(s.asked, req.Msg)
	if s.err != nil {
		return nil, s.err
	}
	return connect.NewResponse(&scoringv1.GrantPointsResponse{}), nil
}

var (
	at    = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	grant = flagmissions.Grant{Mission: flagmissions.MissionID{15: 7}, Flag: "fr", Points: 6, At: at}
)

func TestTheFlagsPointsAreAskedForUnderTheMissionsID(t *testing.T) {
	asked := &scoring{}

	require.NoError(t, rpc_scoring_grants.New(asked).Grant(t.Context(), grant))

	require.Len(t, asked.asked, 1)
	assert.True(t, proto.Equal(&scoringv1.GrantPointsRequest{
		GrantId: "00000000-0000-0000-0000-000000000007", Country: "fr", Points: 6, GrantedAt: timestamppb.New(at),
	}, asked.asked[0]), "%v", asked.asked[0])
}

func TestARefusalForGoodIsTold(t *testing.T) {
	for _, code := range []connect.Code{connect.CodeInvalidArgument, connect.CodeFailedPrecondition} {
		err := rpc_scoring_grants.New(&scoring{err: connect.NewError(code, errors.New("no"))}).Grant(t.Context(), grant)

		require.ErrorIs(t, err, flagmissions.ErrRefused, code.String())
	}
}

func TestAnyOtherErrorIsNoAnswer(t *testing.T) {
	err := rpc_scoring_grants.New(&scoring{err: connect.NewError(connect.CodeUnavailable, errors.New("down"))}).
		Grant(t.Context(), grant)

	require.Error(t, err)
	assert.NotErrorIs(t, err, flagmissions.ErrRefused)
}
