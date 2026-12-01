package scenarios

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Tag is a language as the page names it: en, fr, pt-BR, zh-Hans.
type Tag string

const English Tag = "en"

var tagShape = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z]{2,4})?$`)

// Kind is one of a step's four versions: one item or several, and either while a sale runs.
type Kind string

const (
	One         Kind = "one"
	Several     Kind = "several"
	SaleOne     Kind = "saleOne"
	SaleSeveral Kind = "saleSeveral"
)

func Kinds() []Kind { return []Kind{One, Several, SaleOne, SaleSeveral} }

// KindOf is the version a mail about that many items goes in, with a sale running or none.
func KindOf(items int, sale bool) Kind {
	switch {
	case sale && items > 1:
		return SaleSeveral
	case sale:
		return SaleOne
	case items > 1:
		return Several
	default:
		return One
	}
}

func (k Kind) sale() bool    { return k == SaleOne || k == SaleSeveral }
func (k Kind) several() bool { return k == Several || k == SaleSeveral }

type words struct {
	versions map[Kind]Version
}

func (w words) of(kind Kind) Version { return w.versions[kind] }

// Version is what one version of a mail says, its placeholders unfilled.
type Version struct {
	subject, headline, line, button, fine, more string
}

func (v Version) TakeSnapshot() VersionSnapshot {
	return VersionSnapshot{
		Subject: v.subject, Headline: v.headline, Line: v.line, Button: v.button, Fine: v.fine, More: v.more,
	}
}

// Values fill a version's placeholders at a send.
type Values struct {
	// The one item's name, in the one versions alone.
	Flag  string
	Count int
	// The items past the ones a mail lists.
	More        int
	SalePercent uint32
	// "2 days", "5 hours".
	SaleEndsIn string
}

// Filled is a version as a mail says it.
type Filled struct {
	Subject, Headline, Line, Button, Fine, More string
}

func (v Version) Filled(values Values) Filled {
	named := map[string]string{
		"flag": values.Flag, "flags.count": strconv.Itoa(values.Count), "flags.more": strconv.Itoa(values.More),
		"sale.percent": strconv.FormatUint(uint64(values.SalePercent), 10), "sale.endsIn": values.SaleEndsIn,
	}
	fill := func(words string) string {
		return placeholder.ReplaceAllStringFunc(words, func(found string) string { return named[strings.Trim(found, "{}")] })
	}
	return Filled{
		// A subject is one header line, whatever a name holds.
		Subject:  strings.Join(strings.Fields(fill(v.subject)), " "),
		Headline: fill(v.headline), Line: fill(v.line), Button: fill(v.button), Fine: fill(v.fine), More: fill(v.more),
	}
}

var placeholder = regexp.MustCompile(`\{([^{}]*)\}`)

// placeholders is what each field of a version of that kind may name.
func placeholders(kind Kind, field string) []string {
	named := []string{"flags.count"}
	if !kind.several() {
		named = append(named, "flag")
	}
	if kind.sale() {
		named = append(named, "sale.percent", "sale.endsIn")
	}
	if field == "more" {
		named = append(named, "flags.more")
	}
	return named
}

// A field's bounds, in characters as written, a placeholder counted as it is written.
type bounds struct {
	field    string
	min, max int
}

// refusals is every reason a version is refused, each prefixed with where it is.
func (v VersionSnapshot) refusals(where string, kind Kind) []string {
	var reasons []string
	fields := []struct {
		bounds
		value string
	}{
		{bounds{"subject", 1, 120}, v.Subject},
		{bounds{"headline", 1, 120}, v.Headline},
		{bounds{"line", 1, 400}, v.Line},
		{bounds{"button", 1, 30}, v.Button},
		{bounds{"fine", 0, 300}, v.Fine},
	}
	if kind.several() {
		fields = append(fields, struct {
			bounds
			value string
		}{bounds{"more", 1, 60}, v.More})
	} else if v.More != "" {
		reasons = append(reasons, fmt.Sprintf("%s more: a version of one item lists every item, so it has none", where))
	}
	for _, field := range fields {
		at := where + " " + field.field
		if length := utf8.RuneCountInString(field.value); length < field.min || length > field.max {
			reasons = append(reasons, fmt.Sprintf("%s: %d characters, and %d to %d are taken", at, length, field.min, field.max))
		}
		if field.field == "subject" && strings.ContainsAny(field.value, "\r\n") {
			reasons = append(reasons, at+": a subject is one line")
		}
		allowed := placeholders(kind, field.field)
		for _, match := range placeholder.FindAllStringSubmatch(field.value, -1) {
			if !slices.Contains(allowed, match[1]) {
				reasons = append(reasons, fmt.Sprintf("%s: {%s} is not filled in a %s version's %s, which fills %s",
					at, match[1], kind, field.field, "{"+strings.Join(allowed, "}, {")+"}"))
			}
		}
		if strings.ContainsAny(placeholder.ReplaceAllString(field.value, ""), "{}") {
			reasons = append(reasons, at+": a brace opens or closes no placeholder")
		}
	}
	return reasons
}
