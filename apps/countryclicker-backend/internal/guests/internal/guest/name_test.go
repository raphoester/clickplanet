package guest_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/guests/internal/guest"
)

func TestANameIsThreeToFifteenCharactersNotBytes(t *testing.T) {
	for _, value := range []string{"abc", strings.Repeat("a", guest.MaxNameLength), strings.Repeat("é", guest.MaxNameLength), "李小龍"} {
		_, err := guest.NameOf(value)
		require.NoError(t, err, "%q", value)
	}

	for _, value := range []string{"", "ab", "李龍", strings.Repeat("a", guest.MaxNameLength+1), strings.Repeat("é", guest.MaxNameLength+1)} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}
}

func TestANameTakesLettersOfAnyScriptDigitsUnderscoresAndSpaces(t *testing.T) {
	for _, value := range []string{
		"Ada Lovelace", "Émile Zola", "Жанна Д", "東京タワー", "محمد", "שלום", "Ελένη", "नमस्ते", "김민수", "Ken太郎", "ПУТНИК_7", "٣٤ علي",
	} {
		_, err := guest.NameOf(value)
		require.NoError(t, err, "%q", value)
	}
}

func TestANameRefusesTheLettersOfAHistoricScript(t *testing.T) {
	for _, value := range []string{"𒁜𒁝𒁞", "Ada𒁜", "𓀀𓀁𓀂", "ᚠᚢᚦ"} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}
}

func TestANameIsPutInNFC(t *testing.T) {
	name, err := guest.NameOf("E\u0301mile")

	require.NoError(t, err)
	assert.Equal(t, guest.Name("\u00c9mile"), name)
}

func TestTheSpacesAtBothEndsAreCutAndTwoInARowAreRefused(t *testing.T) {
	name, err := guest.NameOf("  Ada L ")
	require.NoError(t, err)
	assert.Equal(t, guest.Name("Ada L"), name)

	for _, value := range []string{"Ada  L", " a ", "   "} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}
}

func TestANameRefusesEmojisPunctuationAndSymbols(t *testing.T) {
	for _, value := range []string{"🌍🌍🌍", "Ada🌍", "Ada-L", "Ada.L", "Ada!", "Ada@x", "Ada™", "Ada²", "Ada€", "a⃣bc", "Ada、L", string([]byte{0xff, 0xfe, 0xfd})} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}
}

func TestANameRefusesControlsAndInvisibleCharacters(t *testing.T) {
	for _, value := range []string{
		"Ada\n", "Ada\tL", "Ada\u200bL", "Ada\u200dL", "Ada\u200cL", "\u202eAda", "Ada\u2066L", "Ada\ufeff", "Ada\u00adL",
		"Ada\u00a0L", "Ada\u3000L", "Ada\u3164", "Ada\ufe0f", "Ada\u2800",
	} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}
}

func TestAMarkFollowsALetterAndNeverStacksHigh(t *testing.T) {
	for _, value := range []string{"\u0301Ada", "Ada \u0301", "Ad1\u0301", "Adx" + strings.Repeat("\u0301", 4)} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}
}

func TestANameDoesNotMixScriptsThatLookAlike(t *testing.T) {
	for _, value := range []string{"Adа", "guеst_ada", "Pаypal", "Ελένη Ada"} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}
}

func TestANameNeverStartsWithTheGuestPrefixInAnyCase(t *testing.T) {
	for _, value := range []string{"guest_ada", "GUEST_ada", "Guest_", "gUeSt_1", "ＧＵＥＳＴ_ada", "gueſt_ada", " guest_ada"} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}

	for _, value := range []string{"guest", "guestada", "ada_guest_", "guest ada"} {
		_, err := guest.NameOf(value)
		require.NoError(t, err, "%q", value)
	}
}

func TestTwoNamesThatDifferOnlyInCaseFoldTheSame(t *testing.T) {
	for _, pair := range [][2]guest.Name{
		{"ada_L", "ADA_l"}, {"Émile", "éMILE"}, {"Straße", "STRASSE"}, {"Жанна", "жАННА"}, {"Ａｄａ", "ada"}, {"ΣΊΣΥΦΟΣ", "σίσυφος"},
	} {
		assert.Equal(t, pair[0].Folded(), pair[1].Folded(), "%q and %q", pair[0], pair[1])
	}

	assert.NotEqual(t, guest.Name("Ada").Folded(), guest.Name("Adá").Folded())
}

func TestANameRefusesASlurOrANaziReferenceHoweverItIsSpelledAndWherever(t *testing.T) {
	for _, value := range []string{
		"Hitler88", "xXHitlerXx", "H1tl3r", "h_i_t_l_e_r", "Shitler", "ＨＩＴＬＥＲ", "Sieg Heil", "SiegHeil_88",
		"WhitePower", "Aryan1488", "N1gg3r", "niiiggerz", "卐卐卐",
	} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
		require.ErrorIs(t, err, guest.ErrBannedName, "%q", value)
	}
}

func TestANameRefusesTheNWordHoweverItIsSpelled(t *testing.T) {
	for _, value := range []string{
		"nigga", "NIGGA", "Nigga", "n1gga", "nigg4", "n1gg4", "niiigga", "nigggaaa", "n i g g a", "n_i_g_g_a",
		"niggas", "niggaz", "Niggah", "xXniggaXx", "Snigga", "nigga420", "ｎｉｇｇａ",
		"nigguh", "NIGGUH", "Nigguh", "n1gguh", "ni99uh", "niiigguhhh", "n i g g u h", "n_i_g_g_u_h", "nigguhs",
		"xXnigguhXx", "Snigguh", "ｎｉｇｇｕｈ",
		"niqqa", "NIQQA", "Niqqa", "n1qqa", "niqq4", "n1qq4", "niiiqqqa", "n i q q a", "n_i_q_q_a", "niqqas", "niqqaz",
		"xXniqqaXx", "Sniqqa", "ｎｉｑｑａ",
		"nigger", "niggers", "n1gg3r", "NIGGERRR", "n i g g e r", "Snigger",
	} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrBannedName, "%q", value)
	}

	for _, value := range []string{"n.i.g.g.a", "n-i-g-g-a", "nigg@", "N|gga", "nіgga"} {
		_, err := guest.NameOf(value)
		require.ErrorIs(t, err, guest.ErrInvalidName, "%q", value)
	}

	for _, value := range []string{
		"Niger", "Nigeria", "Nigerian_Fan", "Nigar", "Niga", "Nigel", "Nightingale", "Niqab",
	} {
		_, err := guest.NameOf(value)
		require.NoError(t, err, "%q", value)
	}
}

func TestAWordThatHidesASlurIsRefusedAsAName(t *testing.T) {
	_, err := guest.NameOf("Snigger")

	require.ErrorIs(t, err, guest.ErrBannedName, "the slur's usual disguise in a name; the chat, where a word starts, lets it pass")
}

func TestARefusedNameNeverSaysWhichPhrase(t *testing.T) {
	_, err := guest.NameOf("xXHitlerXx")

	require.Error(t, err)
	assert.NotContains(t, strings.ToLower(err.Error()), "hitler", "nobody is told which spelling to try next")
}

func TestANameThatOnlyLooksLikeABannedOneIsKept(t *testing.T) {
	for _, value := range []string{
		"Niger", "NigerFan", "Nigeria_42", "Nazir", "Whitley", "Player88", "Hitchcock", "Grape Ape",
		"White_Wolf", "Che Guevara", "the_faggot",
	} {
		_, err := guest.NameOf(value)
		require.NoError(t, err, "%q", value)
	}
}
