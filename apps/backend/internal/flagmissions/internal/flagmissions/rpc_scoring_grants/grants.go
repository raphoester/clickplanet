package rpc_scoring_grants

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	scoringv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
)

type Scoring interface {
	GrantPoints(
		ctx context.Context,
		req *connect.Request[scoringv1.GrantPointsRequest],
	) (*connect.Response[scoringv1.GrantPointsResponse], error)
}

func New(scoring Scoring) Grants {
	return Grants{scoring: scoring}
}

type Grants struct {
	scoring Scoring
}

func (g Grants) Grant(ctx context.Context, grant flagmissions.Grant) error {
	_, err := g.scoring.GrantPoints(ctx, connect.NewRequest(&scoringv1.GrantPointsRequest{
		GrantId: grant.Mission.String(), Country: grant.Flag, Points: grant.Points, GrantedAt: timestamppb.New(grant.At),
	}))
	if code := connect.CodeOf(err); code == connect.CodeInvalidArgument || code == connect.CodeFailedPrecondition {
		return fmt.Errorf("%w: %w", flagmissions.ErrRefused, err)
	}
	if err != nil {
		return fmt.Errorf("scoring did not grant mission %s: %w", grant.Mission, err)
	}
	return nil
}
