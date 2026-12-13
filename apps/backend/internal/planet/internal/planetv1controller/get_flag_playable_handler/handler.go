package get_flag_playable_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
)

type Flags interface {
	Playable(ctx context.Context, flag string) (bool, error)
}

func New(flags Flags) GetFlagPlayableHandler {
	return GetFlagPlayableHandler{flags: flags}
}

type GetFlagPlayableHandler struct {
	flags Flags
}

func (h GetFlagPlayableHandler) GetFlagPlayable(
	ctx context.Context,
	req *connect.Request[planetv1.GetFlagPlayableRequest],
) (*connect.Response[planetv1.GetFlagPlayableResponse], error) {
	playable, err := h.flags.Playable(ctx, req.Msg.GetCountryId())
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.GetFlagPlayableResponse{Playable: playable}), nil
}
