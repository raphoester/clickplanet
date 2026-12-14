package record_journey_handler

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/journeys"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/walletmessage"
)

type Recorder interface {
	Record(ctx context.Context, account uuid.UUID, linked bool, created time.Time, report *shopv1.RecordJourneyRequest) error
}

type Handler struct {
	store   Recorder
	selling bool
}

func New(store Recorder, selling bool) Handler {
	return Handler{store: store, selling: selling}
}

func randomID(s string) bool {
	id, err := uuid.Parse(s)
	return err == nil && id.Version() == 4 && id.Variant() == uuid.RFC4122 && id.String() == s
}

func valid(r *shopv1.RecordJourneyRequest, linked bool) bool {
	if !randomID(r.GetJourneyId()) || !randomID(r.GetEventId()) || r.GetEventId() == r.GetJourneyId() ||
		!journeys.Valid(r) || r.GetSource() == "" || r.GetDevice() == "" {
		return false
	}
	if _, known := walletmessage.Method(r.GetMethod()); !known ||
		(r.GetMethod() != shopv1.WalletPaymentMethod_WALLET_PAYMENT_METHOD_UNSPECIFIED &&
			(r.GetEvent() != "checkout" || r.GetProduct() != "shekels")) {
		return false
	}
	switch r.GetEvent() {
	case "eligible":
		return r.GetProduct() == "" && r.GetEntry() == "" && r.GetExperiment() == "" && r.Promo == nil
	case "auth_required":
		return !linked
	case "exposure", "visit", "cancel":
		return true
	case "impression", "detail", "preview", "intent":
		return r.GetProduct() != ""
	case "auth_return", "checkout", "equip":
		return linked
	}
	return false
}

func (h Handler) RecordJourney(ctx context.Context, req *connect.Request[shopv1.RecordJourneyRequest]) (*connect.Response[shopv1.RecordJourneyResponse], error) {
	id, err := uuid.Parse(cpctx.GetAccount(ctx))
	if err != nil || id == uuid.Nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("an account is required"))
	}
	if !h.selling {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the shop is off"))
	}
	linked := cpctx.GetLinked(ctx)
	if !valid(req.Msg, linked) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid shop observation"))
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	err = h.store.Record(ctx, id, linked, cpctx.GetAccountCreated(ctx), req.Msg)
	if errors.Is(err, journeys.ErrFull) {
		return nil, connect.NewError(connect.CodeResourceExhausted, err)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&shopv1.RecordJourneyResponse{}), nil
}
