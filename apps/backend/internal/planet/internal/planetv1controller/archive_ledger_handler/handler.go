package archive_ledger_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/order_archive_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
)

type UseCase interface {
	Execute(ctx context.Context, command order_archive_usecase.Command) (archives.Count, error)
}

func New(useCase UseCase) ArchiveLedgerHandler {
	return ArchiveLedgerHandler{useCase: useCase}
}

type ArchiveLedgerHandler struct {
	useCase UseCase
}

func (h ArchiveLedgerHandler) ArchiveLedger(
	ctx context.Context, req *connect.Request[planetv1.ArchiveLedgerRequest],
) (*connect.Response[planetv1.ArchiveLedgerResponse], error) {
	count, err := h.useCase.Execute(ctx, order_archive_usecase.Command{
		Reset: resets.ID(req.Msg.GetResetId()), DryRun: req.Msg.GetDryRun(),
	})
	switch {
	case err == nil:
		return connect.NewResponse(&planetv1.ArchiveLedgerResponse{
			Before: uint64(count.Before), Left: uint64(count.Left), Archived: uint64(count.Archived), //nolint:gosec // counts are never negative.
		}), nil
	case errors.Is(err, resets.ErrUnknown):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, archives.ErrTooRecent), errors.Is(err, archives.ErrOff):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	default:
		return nil, err
	}
}
