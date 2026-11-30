package get_languages_handler

import (
	"context"

	"connectrpc.com/connect"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
)

type Query interface {
	Languages(ctx context.Context, accounts []players.AccountID) (*playerv1.GetLanguagesResponse, error)
}

func New(query Query) GetLanguagesHandler {
	return GetLanguagesHandler{query: query}
}

type GetLanguagesHandler struct {
	query Query
}

func (h GetLanguagesHandler) GetLanguages(
	ctx context.Context,
	req *connect.Request[playerv1.GetLanguagesRequest],
) (*connect.Response[playerv1.GetLanguagesResponse], error) {
	asked := make([]players.AccountID, 0, len(req.Msg.GetAccountIds()))
	for _, id := range req.Msg.GetAccountIds() {
		account, err := players.AccountIDOf(id)
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		asked = append(asked, account)
	}

	found, err := h.query.Languages(ctx, asked)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(found), nil
}
