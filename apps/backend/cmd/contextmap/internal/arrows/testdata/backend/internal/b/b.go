package b

import (
	bv1 "example.com/backend/generated/proto/b/v1"
	"example.com/backend/internal/shared/cpredis"
)

func Wire() bv1.Happened {
	cpredis.Subscribe("b-commands", func(*bv1.DoIt) {})
	return bv1.Happened{}
}
