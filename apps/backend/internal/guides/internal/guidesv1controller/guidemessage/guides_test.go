package guidemessage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	guidesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/guidemessage"
)

func TestEveryGuideTheWireNamesHasAGuideAndBack(t *testing.T) {
	for value, name := range guidesv1.Guide_name {
		message := guidesv1.Guide(value)
		guide, ok := guidemessage.GuideOf(message)
		if message == guidesv1.Guide_GUIDE_UNSPECIFIED {
			assert.False(t, ok, name)
			continue
		}
		back, known := guidemessage.MessageOf(guide)
		assert.True(t, ok && known, name)
		assert.Equal(t, message, back, name)
	}
}
