package voidv1controller

import (
	"errors"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1/voidv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/control_void_rehearsal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/control_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/get_void_front_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/get_void_rehearsal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/get_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/strike_void_handler"
)

type AdminService struct {
	get_world_void_handler.GetWorldVoidHandler
	control_world_void_handler.ControlWorldVoidHandler
	get_void_rehearsal_handler.GetVoidRehearsalHandler
	control_void_rehearsal_handler.ControlVoidRehearsalHandler
}

type RehearsalService struct {
	get_void_front_handler.GetVoidFrontHandler
	strike_void_handler.StrikeVoidHandler
}

func SessionInterceptor(verifier cpconnect.SessionVerifier) connect.Interceptor {
	return cpconnect.NewSessionInterceptor(verifier, nil, errors.New("practice requires an attested click session"), nil,
		cpconnect.Attested(voidv1connect.RehearsalServiceGetVoidFrontProcedure),
		cpconnect.Attested(voidv1connect.RehearsalServiceStrikeVoidProcedure))
}
