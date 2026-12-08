package message_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
)

var banned = message.Banned()

func TestABannedPhraseIsFoundHoweverItIsWritten(t *testing.T) {
	for text, phrase := range map[string]string{
		"nigger":                     "nigger",
		"NIGGER":                     "nigger",
		"Nígger":                     "nigger",
		"nіgger":                     "nigger", // a Cyrillic і
		"ηιggεr":                     "nigger", // Greek
		"n1gg3r":                     "nigger",
		"n!99er":                     "nigger",
		"n|gger":                     "nigger",
		"n.i.g.g.e.r":                "nigger",
		"n i g g e r":                "nigger",
		"n-i_g*g~e r":                "nigger",
		"niiiiggggerrrr":             "nigger",
		"ｎｉｇｇｅｒ":                     "nigger", // fullwidth
		"𝓷𝓲𝓰𝓰𝓮𝓻":                     "nigger", // mathematical script
		"ɴɪɢɢᴇʀ":                     "nigger", // small capitals
		"ⓝⓘⓖⓖⓔⓡ":                     "nigger", // circled
		"🇳🇮🇬🇬🇪🇷":                     "nigger", // regional indicators
		"n\u200bigger":               "nigger", // a zero-width space
		"n😀i😀g😀g😀e😀r":                "nigger",
		"niggers everywhere":         "nigger",
		"!nigger":                    "nigger",
		"@nigger":                    "nigger",
		"gg everyone, sieg heil lol": "sieg heil",
		"Sieg Heil!!!":               "sieg heil",
		"SIEG-HEIL":                  "sieg heil",
		"siegheil":                   "sieg heil",
		"s1eg h3il":                  "sieg heil",
		"ЅІЕG НЕІL":                  "sieg heil", // Cyrillic capitals
		"seig heil":                  "seig heil",
		"heil hitler":                "heil hitler",
		"he1l h1tler":                "heil hitler",
		"hei1 hit1er":                "heil hitler", // a 1 for an l
		"14 88":                      "1488",
		"WHITE POWER":                "white power",
		"WHITE POWER!!!":             "white power",
		"white powerrr brothers":     "white power",
		"whitepower88":               "white power",
		"1488!":                      "1488",
	} {
		said, ok := banned.Said(text)
		require.True(t, ok, "%q", text)
		assert.Equal(t, phrase, said, "%q", text)
	}
}

func TestAWordThatOnlyLooksLikeABannedPhrasePasses(t *testing.T) {
	for _, text := range []string{
		"Niger", "I live in Niger", "Nigeria attacks", "nigerian flag",
		"snigger", "sniggering", "niggle", "a niggling doubt",
		"hell yeah", "go to hell hitler", "Hitler was a monster", "the nazis lost the war",
		"white powder", "whitepaper", "a fagot is a bassoon",
		"the white powers of Europe", "white powerful", "white powerups", "14880 tiles", "148800",
		"nigga", "my niggas", "nga this IS a femboy", "faggot", "shut up f4gg0t", "you retard",
		"I have 88 tiles", "1489", "à la 88e minute", "gg France 🇫🇷🔥", "Привет", "東京タワー",
	} {
		said, ok := banned.Said(text)
		assert.False(t, ok, "%q said %q", text, said)
	}
}

func TestASymbolIsFoundAnywhere(t *testing.T) {
	for _, text := range []string{"卐", "ok卐ok", "a 卐 b", "࿕", "ϟϟ"} {
		_, ok := banned.Said(text)
		assert.True(t, ok, "%q", text)
	}
}

func TestALimitWithTheListRefusesABannedTextAsAnInvalidMessage(t *testing.T) {
	limits := message.NewLimits(0, banned)

	_, err := limits.Text("  s.i.e.g  h.e.i.l  ")

	require.ErrorIs(t, err, message.ErrInvalidMessage, "the sender is told what any other refusal tells")
	require.ErrorIs(t, err, message.ErrBanned)
	assert.Contains(t, err.Error(), `"sieg heil"`, "the log names the phrase")
}

func TestALimitWithTheListLetsAnyOtherTextGo(t *testing.T) {
	limits := message.NewLimits(0, banned)

	text, err := limits.Text("gg Niger, see you on the map")

	require.NoError(t, err)
	assert.Equal(t, "gg Niger, see you on the map", text)
}
