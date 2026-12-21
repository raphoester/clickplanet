package judgements

import (
	"strings"
	"unicode/utf8"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
)

// What the model may answer of a report, and nothing else: the schema of its structured output lists these.
type Category string

const (
	// Nothing the rules take out: the report is dismissed.
	CategoryNone Category = "none"
	// What goes: a racial, ethnic or religious slur, a Nazi symbol or slogan, a threat, sexual content, personal
	// information, hateful politics, a shock GIF.
	CategoryOffence Category = "offence"
	CategorySpam    Category = "spam"
	// Never acted on: the operator's.
	CategoryChildSafety Category = "child_safety"
	CategorySelfHarm    Category = "self_harm"
	CategoryCheating    Category = "cheating"
	CategoryUnsure      Category = "unsure"
)

var Categories = []Category{
	CategoryNone, CategoryOffence, CategorySpam, CategoryChildSafety, CategorySelfHarm, CategoryCheating, CategoryUnsure,
}

// The model's judgement of a report. What it leads to is Decide's, by the policy's steps.
type Answer struct {
	DecisionID moderation.DecisionID

	Category Category
	// A racial, ethnic or religious slur, a Nazi symbol or slogan, a threat, sexual content aimed at a player, personal
	// information, porn or gore.
	Severe bool
	// The reported player's messages that break the rules: only those may be removed.
	Offending []messages.MessageID
	// A few words of what was said, never a quote of it: the reason every action carries.
	What string
	// One line of why, for the decision and the log.
	Why string
}

const maxWhat = 120

// One line, short, and never empty: the model writes it, and it goes into every reason.
func whatOf(answered string) string {
	what := strings.Join(strings.Fields(answered), " ")
	if utf8.RuneCountInString(what) > maxWhat {
		what = string([]rune(what)[:maxWhat])
	}
	if what == "" {
		return "a message against the rules"
	}
	return what
}

func whyOf(answered string) string {
	why := strings.Join(strings.Fields(answered), " ")
	if utf8.RuneCountInString(why) > maxWhy {
		why = string([]rune(why)[:maxWhy])
	}
	return why
}

const maxWhy = 300
