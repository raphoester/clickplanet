package bv1connect

import (
	"context"

	"example.com/backend/generated/connect"
	bv1 "example.com/backend/generated/proto/b/v1"
)

type InternalServiceClient interface {
	GetThing(context.Context, *connect.Request[bv1.GetThingRequest]) (*connect.Response[bv1.GetThingResponse], error)
}
