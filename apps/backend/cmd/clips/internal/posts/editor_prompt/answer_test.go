package editor_prompt_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/editor_prompt"
)

func TestResponsesConstrainsCaptionsAndLetsTheVoiceTellANarratedStory(t *testing.T) {
	offer := posts.Offer{Lab: posts.LabSlot{At: 1, Experiment: posts.Experiment{Narrated: true}}}
	encoded, err := json.Marshal(editor_prompt.ResponsesSchema(offer))
	require.NoError(t, err)
	assert.Contains(t, string(encoded), `"line":{"maxLength":60,"minLength":0,"type":"string"}`)
	assert.Contains(t, string(encoded), `"line":{"enum":[""],"type":"string"}`)
	assert.Contains(t, string(encoded), `"call":{"maxLength":30,"minLength":1,"type":"string"}`)
	original, err := json.Marshal(editor_prompt.Schema(offer))
	require.NoError(t, err)
	assert.NotContains(t, string(original), "maxLength")
	assert.NotContains(t, string(original), `"line":{"enum"`)
}

func TestResponsesOffersFlagCodesRatherThanCountryNamesAndOnlyAvailableAnthems(t *testing.T) {
	offer := posts.Offer{Findings: posts.Findings{
		Names:      map[string]string{"fr": "France", "de": "Germany"},
		Continents: map[string]string{"Europe": "eu", "Asia": ""},
		Anthems:    []string{"fr", "eu"},
	}}
	encoded, err := json.Marshal(editor_prompt.ResponsesSchema(offer))
	require.NoError(t, err)
	assert.Contains(t, string(encoded), `"flag":{"enum":["de","eu","fr"],"type":"string"}`)
	assert.Contains(t, string(encoded), `"anthem":{"enum":["","eu","fr"],"type":"string"}`)
	assert.Contains(t, string(encoded), `"callFlags":{"items":{"$ref":"#/$defs/flag"},"type":"array"}`)
	assert.NotContains(t, string(encoded), "Germany")
	assert.Equal(t, []string{"fr", "eu"}, offer.Findings.Anthems)
}
