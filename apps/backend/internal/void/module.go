// Package void runs the world organism and the isolated rehearsal room.
package void

import (
	"context"
	"fmt"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1/voidv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/lab/terrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/control_void_rehearsal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/control_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/get_void_front_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/get_void_rehearsal_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/get_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/strike_void_handler"
)

func NewModule(requireSessions bool) cpbootstrap.Module {
	return cpbootstrap.Module{
		Name: "void", Enabled: true,
		DiSequence: func(_ context.Context, props cpbootstrap.Props) error {
			internal, baseURL, err := props.Internal.Dial()
			if err != nil {
				return fmt.Errorf("dial Planet: %w", err)
			}
			loop := live.New(planetv1connect.NewInternalServiceClient(internal, baseURL), embedded.Shipped, props.Logger)
			practice := rehearsal.New(terrain.Europe)
			props.Runners.Add(loop)
			props.Runners.Add(practice)
			admin := voidv1controller.AdminService{
				GetWorldVoidHandler:         get_world_void_handler.New(loop),
				ControlWorldVoidHandler:     control_world_void_handler.New(loop),
				GetVoidRehearsalHandler:     get_void_rehearsal_handler.New(practice),
				ControlVoidRehearsalHandler: control_void_rehearsal_handler.New(practice),
			}
			if err := props.AdminRPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
				return voidv1connect.NewAdminServiceHandler(admin, options...)
			}); err != nil {
				return err
			}
			public := voidv1controller.RehearsalService{
				GetVoidFrontHandler: get_void_front_handler.New(practice),
				StrikeVoidHandler:   strike_void_handler.New(practice),
			}
			var interceptors []connect.Interceptor
			if requireSessions {
				interceptors = append(interceptors, voidv1controller.SessionInterceptor(props.Sessions))
			}
			return props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
				return voidv1connect.NewRehearsalServiceHandler(public, options...)
			}, interceptors...)
		},
	}
}
