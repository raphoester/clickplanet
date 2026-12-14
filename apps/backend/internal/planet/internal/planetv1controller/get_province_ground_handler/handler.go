package get_province_ground_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_ground_handler/province_ground_query"
)

type Query interface {
	Ground(board clicks.BoardName, province clicks.ProvinceID) (*planetv1.GetProvinceGroundResponse, error)
}

func New(query Query) GetProvinceGroundHandler {
	return GetProvinceGroundHandler{query: query}
}

type GetProvinceGroundHandler struct {
	query Query
}

func (h GetProvinceGroundHandler) GetProvinceGround(
	_ context.Context,
	req *connect.Request[planetv1.GetProvinceGroundRequest],
) (*connect.Response[planetv1.GetProvinceGroundResponse], error) {
	id := req.Msg.GetProvinceId()
	if id == 0 || id > uint32(^clicks.ProvinceID(0)) {
		return nil, connect.NewError(connect.CodeNotFound, province_ground_query.ErrNoProvince)
	}
	answer, err := h.query.Ground(clicks.BoardName(req.Msg.GetBoard()), clicks.ProvinceID(id))
	if errors.Is(err, province_ground_query.ErrNoProvince) || errors.Is(err, province_ground_query.ErrNoBoard) {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(answer), nil
}
