package drawing_test

import (
	"encoding/xml"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/drawing"
)

var (
	before = arrows.Map{
		Modules: []string{"flags", "promo", "shop"},
		Arrows:  []arrows.Arrow{{From: "shop", To: "flags", Kind: arrows.Calls, Items: []string{"InternalService/GetPayable"}}},
	}
	after = arrows.Map{
		Modules: []string{"flags", "promo", "shop"},
		Arrows: []arrows.Arrow{
			{From: "promo", To: "shop", Kind: arrows.Calls, Items: []string{"InternalService/GetSale"}},
			{From: "shop", To: "flags", Kind: arrows.Calls, Items: []string{"InternalService/GetPayable"}},
		},
	}
)

func TestTheLocalMapLabelsTheNewArrow(t *testing.T) {
	svg := drawing.Local(arrows.Compare(before, after).Local())

	require.NoError(t, xml.Unmarshal(svg, new(struct{})))
	assert.Contains(t, string(svg), "NEW · calls")
	assert.Contains(t, string(svg), ">GetSale<")
	assert.Contains(t, string(svg), ">shop<")
}

func TestTheFullMapDrawsEveryModule(t *testing.T) {
	svg := drawing.Full(after)

	require.NoError(t, xml.Unmarshal(svg, new(struct{})))
	for _, module := range after.Modules {
		assert.Contains(t, string(svg), ">"+module+"<")
	}
}
