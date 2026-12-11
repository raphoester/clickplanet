package mark_guides_handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"

	guidesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/guidemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
)

var ErrUnknownGuide = errors.New("a guide this server does not know")

type Projection interface {
	Keep(ctx context.Context, account marks.AccountID, given []marks.Mark) error
}

func New(projection Projection) MarkGuidesHandler {
	return MarkGuidesHandler{projection: projection}
}

type MarkGuidesHandler struct {
	projection Projection
}

func (h MarkGuidesHandler) MarkGuides(
	ctx context.Context,
	req *connect.Request[guidesv1.MarkGuidesRequest],
) (*connect.Response[guidesv1.MarkGuidesResponse], error) {
	account, err := caller.AccountOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	given := req.Msg.GetMarks()
	if len(given) > marks.MaxMarks {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: %d", marks.ErrTooManyMarks, len(given)))
	}
	kept := make([]marks.Mark, 0, len(given))
	for _, message := range given {
		guide, ok := guidemessage.GuideOf(message.GetGuide())
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: %s", ErrUnknownGuide, message.GetGuide()))
		}
		mark, err := marks.MarkOf(guide, message.GetKey(), time.UnixMilli(message.GetAtUnixMs()))
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		kept = append(kept, mark)
	}
	if err := h.projection.Keep(ctx, account, kept); err != nil {
		return nil, fmt.Errorf("failed to keep the marks: %w", err)
	}
	return connect.NewResponse(&guidesv1.MarkGuidesResponse{}), nil
}
