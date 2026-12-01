package get_source_funnel_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

// MaxSources is the most one call asks: promo lists 500 mails at most.
const MaxSources = 1000

var (
	ErrTooManySources = fmt.Errorf("at most %d sources a call", MaxSources)
	ErrNoSource       = errors.New("an empty source counts nothing")
)

type Query interface {
	// One funnel per source, in the order given.
	Funnel(ctx context.Context, sources []orders.Source) (*shopv1.GetSourceFunnelResponse, error)
}

func New(query Query) GetSourceFunnelHandler {
	return GetSourceFunnelHandler{query: query}
}

// What promo asks for its mails' funnel: the pages opened and paid per source. The shop never reads a source.
type GetSourceFunnelHandler struct {
	query Query
}

func (h GetSourceFunnelHandler) GetSourceFunnel(
	ctx context.Context, req *connect.Request[shopv1.GetSourceFunnelRequest],
) (*connect.Response[shopv1.GetSourceFunnelResponse], error) {
	if len(req.Msg.GetSources()) > MaxSources {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrTooManySources)
	}
	asked := make([]orders.Source, 0, len(req.Msg.GetSources()))
	seen := cpcolls.NewSetWithCapacity[orders.Source](len(req.Msg.GetSources()))
	for _, tag := range req.Msg.GetSources() {
		source, err := orders.ParseSource(tag)
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		if source == "" {
			return nil, connect.NewError(connect.CodeInvalidArgument, ErrNoSource)
		}
		if seen.Contains(source) {
			continue
		}
		seen.Add(source)
		asked = append(asked, source)
	}
	if len(asked) == 0 {
		return connect.NewResponse(&shopv1.GetSourceFunnelResponse{}), nil
	}
	funnels, err := h.query.Funnel(ctx, asked)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(funnels), nil
}
