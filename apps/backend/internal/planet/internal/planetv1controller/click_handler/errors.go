package click_handler

import (
	"errors"

	"connectrpc.com/connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/allegiancemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/clickbudget"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/planetrefusal"
)

var callerErrors = []error{
	clicks.ErrUnknownCountry,
	clicks.ErrTileOutOfRange,
	clicks.ErrBonusesTogether,
}

func toConnect(err error, out click_usecase.Out) error {
	if errors.Is(err, clicks.ErrOccupationTarget) || errors.Is(err, clicks.ErrBonusesDisabled) {
		refused := connect.NewError(connect.CodeAborted, err)
		if feedback := advanceFeedback(out.Advance); feedback != nil {
			if detail, detailErr := connect.NewErrorDetail(feedback); detailErr == nil {
				refused.AddDetail(detail)
			}
		}
		return refused
	}
	if errors.Is(err, clicks.ErrThrottled) {
		return throttled(err, out)
	}

	if refused, ok := planetrefusal.Refusal(err); ok {
		return refused
	}

	if refused, ok := planetrefusal.Locked(err); ok {
		return refused
	}

	if refused, ok := allegiancemessage.Refusal(err); ok {
		return refused
	}

	if errors.Is(err, clicks.ErrOutOfReach) {
		refused := connect.NewError(connect.CodeFailedPrecondition, err)
		if detail, detailErr := connect.NewErrorDetail(&planetv1.ReachRefusal{}); detailErr == nil {
			refused.AddDetail(detail)
		}
		return refused
	}

	for _, callerError := range callerErrors {
		if errors.Is(err, callerError) {
			return connect.NewError(connect.CodeInvalidArgument, err)
		}
	}

	return err
}

func throttled(err error, out click_usecase.Out) error {
	refusal := connect.NewError(connect.CodeResourceExhausted, err)
	if !out.Limited {
		return refusal
	}

	if detail, detailErr := connect.NewErrorDetail(clickbudget.Encode(out.Budget)); detailErr == nil {
		refusal.AddDetail(detail)
	}

	return refusal
}
