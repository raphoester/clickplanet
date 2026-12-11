package grant_points_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	scoringv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/scoring/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books/usecases/grant_points_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, command grant_points_usecase.Command) (bool, error)
}

func New(useCase UseCase) GrantPointsHandler {
	return GrantPointsHandler{useCase: useCase}
}

type GrantPointsHandler struct {
	useCase UseCase
}

func (h GrantPointsHandler) GrantPoints(
	ctx context.Context,
	req *connect.Request[scoringv1.GrantPointsRequest],
) (*connect.Response[scoringv1.GrantPointsResponse], error) {
	grant, err := books.ParseGrantID(req.Msg.GetGrantId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := req.Msg.GetGrantedAt().CheckValid(); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("grant %s has no time: %w", grant, err))
	}
	_, err = h.useCase.Execute(ctx, grant_points_usecase.Command{
		Grant: grant, Country: books.Country(req.Msg.GetCountry()), Points: req.Msg.GetPoints(), At: req.Msg.GetGrantedAt().AsTime(),
	})
	if errors.Is(err, books.ErrRefused) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // a storage failure is the error net's to answer.
	}
	return connect.NewResponse(&scoringv1.GrantPointsResponse{}), nil
}
