package rpc_planet_refusals

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
)

type Planet interface {
	RefuseCaller(context.Context, *connect.Request[planetv1.RefuseCallerRequest],
	) (*connect.Response[planetv1.RefuseCallerResponse], error)
	AdmitCaller(context.Context, *connect.Request[planetv1.AdmitCallerRequest],
	) (*connect.Response[planetv1.AdmitCallerResponse], error)
}

func New(planet Planet) Refusals {
	return Refusals{planet: planet}
}

// The one place the antibot speaks planet's words: a running ban is a caller refused, an ended one a caller admitted.
type Refusals struct {
	planet Planet
}

var _ bans.Enforcer = Refusals{}

func (r Refusals) Enforce(ctx context.Context, caller bans.Caller, until, at time.Time) error {
	var err error
	if until.After(at) {
		_, err = r.planet.RefuseCaller(ctx, connect.NewRequest(refused(caller, until, at)))
	} else {
		_, err = r.planet.AdmitCaller(ctx, connect.NewRequest(admitted(caller, at)))
	}
	if code := connect.CodeOf(err); code == connect.CodeInvalidArgument || code == connect.CodeFailedPrecondition {
		return fmt.Errorf("%w: %w", bans.ErrRefused, err)
	}
	if err != nil {
		return fmt.Errorf("planet did not take the ban: %w", err)
	}
	return nil
}

func refused(caller bans.Caller, until, at time.Time) *planetv1.RefuseCallerRequest {
	req := &planetv1.RefuseCallerRequest{Until: timestamppb.New(until), DecidedAt: timestamppb.New(at)}
	if caller.Account != "" {
		req.Caller = &planetv1.RefuseCallerRequest_AccountId{AccountId: caller.Account}
	} else {
		req.Caller = &planetv1.RefuseCallerRequest_Scope{Scope: caller.Scope}
	}
	return req
}

func admitted(caller bans.Caller, at time.Time) *planetv1.AdmitCallerRequest {
	req := &planetv1.AdmitCallerRequest{DecidedAt: timestamppb.New(at)}
	if caller.Account != "" {
		req.Caller = &planetv1.AdmitCallerRequest_AccountId{AccountId: caller.Account}
	} else {
		req.Caller = &planetv1.AdmitCallerRequest_Scope{Scope: caller.Scope}
	}
	return req
}
