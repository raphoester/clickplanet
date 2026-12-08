package scenariomessage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/scenariomessage"
)

func TestAScenarioReadsBackAsItWasWritten(t *testing.T) {
	written := scenarios.TestFlagWaiting()
	assert.Equal(t, written, scenariomessage.Decode(scenariomessage.Encode(written)))
}

func TestEveryVersionHasItsWireName(t *testing.T) {
	read := make([]scenarios.Kind, 0, len(scenarios.Kinds()))
	for _, kind := range []promov1.MailVersionKind{
		promov1.MailVersionKind_MAIL_VERSION_KIND_ONE, promov1.MailVersionKind_MAIL_VERSION_KIND_SEVERAL,
		promov1.MailVersionKind_MAIL_VERSION_KIND_SALE_ONE, promov1.MailVersionKind_MAIL_VERSION_KIND_SALE_SEVERAL,
	} {
		version, ok := scenariomessage.KindOf(kind)
		assert.True(t, ok)
		read = append(read, version)
	}
	assert.Equal(t, scenarios.Kinds(), read)
	_, ok := scenariomessage.KindOf(promov1.MailVersionKind_MAIL_VERSION_KIND_UNSPECIFIED)
	assert.False(t, ok)
}
