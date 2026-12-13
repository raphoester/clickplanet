package list_lobbies_handler

import (
	"context"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
)

type Query interface {
	Open(ctx context.Context) ([]*lobbiesv1.Lobby, error)
}

func New(query Query) ListLobbiesHandler {
	return ListLobbiesHandler{query: query}
}

type ListLobbiesHandler struct {
	query Query
}

func (h ListLobbiesHandler) ListLobbies(
	ctx context.Context,
	_ *connect.Request[lobbiesv1.ListLobbiesRequest],
) (*connect.Response[lobbiesv1.ListLobbiesResponse], error) {
	lobbies, err := h.query.Open(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&lobbiesv1.ListLobbiesResponse{Lobbies: lobbies}), nil
}
