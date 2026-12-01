package a

import (
	"example.com/backend/generated/connect"
	bv1 "example.com/backend/generated/proto/b/v1"
	"example.com/backend/internal/shared/cpflags"
	"example.com/backend/internal/shared/cpredis"
)

func Wire() (*connect.Request[bv1.GetThingRequest], bv1.DoIt, bool) {
	cpredis.Subscribe("a-happened", func(*bv1.Happened) {})
	return &connect.Request[bv1.GetThingRequest]{Msg: &bv1.GetThingRequest{}}, bv1.DoIt{}, cpflags.Valid()
}
