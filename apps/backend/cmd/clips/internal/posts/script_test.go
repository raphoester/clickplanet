package posts_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
)

func TestAScriptsTitleIsInCapitalsAndEachLineOnOneLine(t *testing.T) {
	script, err := posts.PhasedScriptOf(" Day 25: Palau still rules Russia ", []posts.PhasedLine{{Phase: 1, Text: "Day twenty five."}, {Phase: 1, Text: ""}, {Phase: 1, Text: "Palau  still\nrules Russia."}}, 1)

	require.NoError(t, err)
	assert.Equal(t, posts.Script{Title: "DAY 25: PALAU STILL RULES RUSSIA", Lines: []string{"Day twenty five.", "Palau still rules Russia."}, Phases: []int{1, 1}}, script)
	assert.True(t, script.Voiced())
}

func TestAScriptWithNoTitleOrOneTooLongForYouTubeCannotBeVoiced(t *testing.T) {
	for _, title := range []string{"", "  ", strings.Repeat("A", 87)} {
		_, err := posts.PhasedScriptOf(title, []posts.PhasedLine{{Phase: 1, Text: "Day twenty five."}}, 1)

		require.ErrorIs(t, err, posts.ErrInvalidScript, title)
	}
}

func TestAScriptThatSaysNothingCannotBeVoiced(t *testing.T) {
	_, err := posts.PhasedScriptOf("DAY 25", []posts.PhasedLine{{Phase: 1, Text: " "}}, 1)

	require.ErrorIs(t, err, posts.ErrInvalidScript)
	assert.False(t, posts.Script{}.Voiced())
}

func TestAScriptLongerThanAClipOf30SecondsSaysCannotBeVoiced(t *testing.T) {
	_, err := posts.PhasedScriptOf("DAY 25", []posts.PhasedLine{{Phase: 1, Text: strings.Repeat("word ", 80)}}, 1)
	require.NoError(t, err, "80 words fit")

	_, err = posts.PhasedScriptOf("DAY 25", []posts.PhasedLine{{Phase: 1, Text: strings.Repeat("word ", 40)}, {Phase: 2, Text: strings.Repeat("word ", 41)}}, 2)
	require.ErrorIs(t, err, posts.ErrInvalidScript)
}

func TestAScriptInPhasesTellsEveryPhaseInOrderAndKeepsThePhaseOfEachLine(t *testing.T) {
	script, err := posts.PhasedScriptOf("Day 3: Italy takes Greece", []posts.PhasedLine{
		{Phase: 1, Text: "Turkey stormed into Greece."},
		{Phase: 1, Text: "It took hundreds of tiles."},
		{Phase: 2, Text: " "},
		{Phase: 2, Text: "Then Italy came in."},
	}, 2)

	require.NoError(t, err)
	assert.Equal(t, []string{"Turkey stormed into Greece.", "It took hundreds of tiles.", "Then Italy came in."}, script.Lines)
	assert.Equal(t, []int{1, 1, 2}, script.Phases)
}

func TestAScriptInPhasesThatSkipsGoesBackOrLeavesOneOutCannotBeVoiced(t *testing.T) {
	for name, lines := range map[string][]posts.PhasedLine{
		"skips":               {{Phase: 1, Text: "One."}, {Phase: 3, Text: "Three."}},
		"goes back":           {{Phase: 1, Text: "One."}, {Phase: 2, Text: "Two."}, {Phase: 1, Text: "One."}, {Phase: 3, Text: "Three."}},
		"leaves the last out": {{Phase: 1, Text: "One."}, {Phase: 2, Text: "Two."}},
		"past the front's":    {{Phase: 1, Text: "One."}, {Phase: 2, Text: "Two."}, {Phase: 3, Text: "Three."}, {Phase: 4, Text: "Four."}},
	} {
		_, err := posts.PhasedScriptOf("Day 3", lines, 3)

		assert.ErrorIs(t, err, posts.ErrInvalidScript, name)
	}
}
