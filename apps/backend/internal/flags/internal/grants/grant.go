package grants

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
)

var (
	ErrInvalidGrant   = errors.New("not the id of a payment")
	ErrInvalidPeriod  = errors.New("not a period of time sold")
	ErrInvalidTarget  = errors.New("time goes to a submission or a flag")
	ErrNotTheFlag     = errors.New("the flag is not the one the submission opened")
	ErrInvalidGranted = errors.New("a grant kept in no state it can be in")
	ErrNotHeld        = errors.New("the payment's time is not held for a review")
	ErrStillWaiting   = errors.New("held time is released once its submission is decided")
	ErrRefused        = errors.New("the rules refused the payment: it bought no time")
)

// Refuses is true for what makes a payment buy nothing for good: a submission rejected or gone, a name another flag
// took since, a removed flag, an open flag another account holds, a flag whose time ended after the order.
func Refuses(err error) bool {
	for _, refusal := range []error{
		submissions.ErrUnknownSubmission, submissions.ErrNotApproved, catalog.ErrUnknownFlag, catalog.ErrRemoved,
		catalog.ErrHeld, catalog.ErrOrderedBefore, catalog.ErrNameTaken, catalog.ErrEnded, ErrNotTheFlag,
	} {
		if errors.Is(err, refusal) {
			return true
		}
	}
	return false
}

const maxGrantID = 255

// GrantID names the payment a grant is for: told twice, a payment grants once.
type GrantID string

func ParseGrantID(s string) (GrantID, error) {
	if s == "" || len(s) > maxGrantID || strings.IndexFunc(s, unicode.IsSpace) >= 0 {
		return "", fmt.Errorf("%w: %q", ErrInvalidGrant, s)
	}
	return GrantID(s), nil
}

func (id GrantID) String() string {
	return string(id)
}

// Period is how much time a payment buys: a week, or a calendar month or year, as a plan renews.
type Period string

const (
	Week  Period = "week"
	Month Period = "month"
	Year  Period = "year"
)

func (p Period) After(t time.Time) time.Time {
	switch p {
	case Week:
		return t.AddDate(0, 0, 7)
	case Month:
		return t.AddDate(0, 1, 0)
	case Year:
		return t.AddDate(1, 0, 0)
	}
	return t
}

func (p Period) check() error {
	switch p {
	case Week, Month, Year:
		return nil
	}
	return fmt.Errorf("%w: %q", ErrInvalidPeriod, p)
}

// Target is what paid time goes to: a submission of a new flag, or a flag opened since.
type Target struct {
	submission submissions.SubmissionID
	flag       catalog.FlagID
}

func ParseTarget(submission, flag string) (Target, error) {
	switch {
	case submission != "" && flag == "":
		id, err := submissions.ParseSubmissionID(submission)
		if err != nil {
			return Target{}, err //nolint:wrapcheck // the parse names it.
		}
		return Target{submission: id}, nil
	case flag != "" && submission == "":
		id, err := catalog.ParseFlagID(flag)
		if err != nil {
			return Target{}, err //nolint:wrapcheck // the parse names it.
		}
		return Target{flag: id}, nil
	}
	return Target{}, fmt.Errorf("%w: submission %q, flag %q", ErrInvalidTarget, submission, flag)
}

func SubmissionTarget(id submissions.SubmissionID) Target {
	return Target{submission: id}
}

func FlagTarget(id catalog.FlagID) Target {
	return Target{flag: id}
}

// Submission is the submission the time is for, when it is for one.
func (t Target) Submission() (submissions.SubmissionID, bool) {
	return t.submission, t.flag == ""
}

// Flag is the flag the time is for, when it is for one rather than a submission.
func (t Target) Flag() (catalog.FlagID, bool) {
	return t.flag, t.flag != ""
}

// Paid is a payment as the shop tells it: what it is for, how much time it bought, who paid, when the order was
// placed and when it was paid.
type Paid struct {
	Grant     GrantID
	Target    Target
	Period    Period
	By        catalog.AccountID
	OrderedAt time.Time
	At        time.Time
	// The flag stays open at least until then, whatever the period would end it at: a renewal's period runs from its
	// first payment, not from the grant. Zero: the period alone.
	OpenAtLeastUntil time.Time
}

// Span is the time the payment adds to a flag: its period, and never an end before the time the flag stays open at
// least until.
func (p Paid) Span() catalog.Span {
	return span{period: p.Period, openAtLeastUntil: p.OpenAtLeastUntil}
}

type span struct {
	period           Period
	openAtLeastUntil time.Time
}

// After is the later of t plus the period, and the time the flag stays open at least until.
func (s span) After(t time.Time) time.Time {
	end := s.period.After(t)
	if s.openAtLeastUntil.After(end) {
		return s.openAtLeastUntil
	}
	return end
}

func ParsePaid(grant, submission, flag string, period Period, by string, orderedAt, at time.Time) (Paid, error) {
	id, err := ParseGrantID(grant)
	if err != nil {
		return Paid{}, err
	}
	target, err := ParseTarget(submission, flag)
	if err != nil {
		return Paid{}, err
	}
	if err := period.check(); err != nil {
		return Paid{}, err
	}
	account, err := catalog.ParseAccountID(by)
	if err != nil {
		return Paid{}, err //nolint:wrapcheck // the parse names it.
	}
	return Paid{Grant: id, Target: target, Period: period, By: account, OrderedAt: orderedAt, At: at}, nil
}

// Grant is a payment's time, on the flag it went to, from its payment to a refund that takes it back. A payment taken
// back before it was heard grants nothing. One for a submission that waits is held until its approval. One the rules
// refuse is kept refused, with why: asked again, it answers the same.
type Grant struct {
	id GrantID
	// Held.
	held             bool
	submission       submissions.SubmissionID
	period           Period
	heldAt           time.Time
	openAtLeastUntil time.Time
	// Granted.
	granted   bool
	flag      catalog.FlagID
	added     time.Duration
	grantedAt time.Time
	// Taken back.
	takenBack   bool
	takenBackAt time.Time
	// Refused.
	refused   bool
	why       string
	refusedAt time.Time
}

// Unheard is a payment no grant was kept for yet.
func Unheard(id GrantID) Grant {
	return Grant{id: id}
}

// Heard is true once the payment's time was held, granted, taken back or refused: the next word of it changes nothing,
// and answers what the first did (RefusalError).
func (g Grant) Heard() bool {
	return g.held || g.granted || g.takenBack || g.refused
}

// RefusalError is why the rules refused the payment, as it was answered when they did; nil for one they did not.
func (g Grant) RefusalError() error {
	if !g.refused {
		return nil
	}
	return RefusalOf(g.id, errors.New(g.why))
}

// RefusalOf is the answer to a payment the rules refused, with why: the same text the first time and every time after.
func RefusalOf(id GrantID, why error) error {
	return fmt.Errorf("%w: %s: %w", ErrRefused, id, why)
}

// TakenBackAlready is true once the payment was taken back: told again, it takes back nothing more.
func (g Grant) TakenBackAlready() bool {
	return g.takenBack
}

// ToSubmission grants the time of a payment for a submission: one that waits holds it until its approval, an approved
// one opens its flag for the period from now, an opened one pays for its flag, read beside it (the zero flag
// otherwise), as a payment for the flag.
func (g Grant) ToSubmission(
	submission submissions.Submission, flag catalog.Flag, opening catalog.Opening, names catalog.Names, paid Paid,
	now time.Time,
) (Grant, submissions.Submission, catalog.Flag, []proto.Message, error) {
	if submission.Waiting() {
		g.held, g.submission, g.period, g.heldAt = true, submission.TakeSnapshot().ID, paid.Period, now
		g.openAtLeastUntil = paid.OpenAtLeastUntil
		return g, submission.PaidFor(), flag, nil, nil
	}
	return g.toDecided(submission, flag, opening, names, paid, now)
}

// Released grants the time held for a submission once it is approved, from now: its flag opens for the period, or ends
// that much later when another payment opened it first, and never before the time it stays open at least until.
func (g Grant) Released(
	submission submissions.Submission, flag catalog.Flag, opening catalog.Opening, names catalog.Names, now time.Time,
) (Grant, submissions.Submission, catalog.Flag, []proto.Message, error) {
	if !g.held || g.granted || g.takenBack || g.refused {
		return g, submission, flag, nil, fmt.Errorf("%w: %s", ErrNotHeld, g.id)
	}
	if submission.Waiting() {
		return g, submission, flag, nil, fmt.Errorf("%w: %s", ErrStillWaiting, g.submission)
	}
	founded := Paid{
		Grant: g.id, Target: SubmissionTarget(g.submission), Period: g.period,
		By: submission.TakeSnapshot().Account, OrderedAt: g.heldAt, At: g.heldAt, OpenAtLeastUntil: g.openAtLeastUntil,
	}
	return g.toDecided(submission, flag, opening, names, founded, now)
}

func (g Grant) toDecided(
	submission submissions.Submission, flag catalog.Flag, opening catalog.Opening, names catalog.Names, paid Paid,
	now time.Time,
) (Grant, submissions.Submission, catalog.Flag, []proto.Message, error) {
	opened, ok := submission.OpenedFlag()
	if ok {
		if flag.TakeSnapshot().ID != opened {
			return g, submission, flag, nil, fmt.Errorf("%w: %s", ErrNotTheFlag, opened)
		}
		granted, extended, facts, err := g.ToFlag(flag, paid, now)
		return granted, submission, extended, facts, err
	}
	end := paid.Span().After(now)
	submission, flag, err := submission.Open(opening, names, end)
	if err != nil {
		return g, submission, flag, nil, err //nolint:wrapcheck // the submission names it.
	}
	g.granted, g.flag, g.added, g.grantedAt = true, flag.TakeSnapshot().ID, end.Sub(now), now
	return g, submission, flag, flag.Facts(), nil
}

// ToFlag grants the time of a payment to a flag: its holder's open flag ends a period later; a closed one opens again
// for the period, held by its payer, and is told opened. Either never ends before the time it stays open at least until.
func (g Grant) ToFlag(flag catalog.Flag, paid Paid, now time.Time) (Grant, catalog.Flag, []proto.Message, error) {
	extended, added, err := flag.Paid(paid.By, paid.OrderedAt, paid.Span(), now)
	if err != nil {
		return g, flag, nil, err //nolint:wrapcheck // the flag names it.
	}
	g.granted, g.flag, g.added, g.grantedAt = true, flag.TakeSnapshot().ID, added, now
	if flag.TakeSnapshot().State == extended.TakeSnapshot().State {
		return g, extended, nil, nil
	}
	return g, extended, extended.Facts(), nil
}

// TakenBack is the grant once its payment was refunded or lost in a dispute. Once granted, the flag it went to is read
// beside it and ends that much sooner, told closed when that end is past, unless it opened again since: that time was
// spent. Before, held or not, the grant comes to nothing.
func (g Grant) TakenBack(flag catalog.Flag, now time.Time) (Grant, catalog.Flag, []proto.Message, error) {
	g.takenBack, g.takenBackAt = true, now
	if !g.granted {
		return g, flag, nil, nil
	}
	if flag.TakeSnapshot().ID != g.flag {
		return g, flag, nil, fmt.Errorf("%w: %s", ErrNotTheFlag, g.flag)
	}
	shortened := flag.Shortened(g.added, g.grantedAt, now)
	if flag.TakeSnapshot().State == shortened.TakeSnapshot().State {
		return g, shortened, nil, nil
	}
	return g, shortened, shortened.Facts(), nil
}

// Refused is the payment the rules refused for good, kept with why so it never grants and a repeat answers the same,
// and the fact that tells it.
func (g Grant) Refused(why error, now time.Time) (Grant, *flagsv1.TimeRefused) {
	g.refused, g.why, g.refusedAt = true, why.Error(), now
	return g, &flagsv1.TimeRefused{GrantId: g.id.String(), RefusedAt: timestamppb.New(now), Why: g.why}
}

// GrantedFlag is the flag the payment's time went to, once granted.
func (g Grant) GrantedFlag() (catalog.FlagID, bool) {
	return g.flag, g.granted
}

func (g Grant) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: g.id, Held: g.held, Submission: g.submission, Period: g.period, HeldAt: g.heldAt,
		OpenAtLeastUntil: g.openAtLeastUntil, Granted: g.granted, Flag: g.flag, Added: g.added, GrantedAt: g.grantedAt,
		TakenBack: g.takenBack, TakenBackAt: g.takenBackAt, Refused: g.refused, Why: g.why, RefusedAt: g.refusedAt,
	}
}

type Snapshot struct {
	ID GrantID
	// The payment's Period was held for Submission while it waited for its review; released once Granted too. The
	// flag it opens stays open at least until OpenAtLeastUntil, unless zero.
	Held             bool
	Submission       submissions.SubmissionID
	Period           Period
	HeldAt           time.Time
	OpenAtLeastUntil time.Time
	// The payment's time went to Flag, and Added was its length there.
	Granted   bool
	Flag      catalog.FlagID
	Added     time.Duration
	GrantedAt time.Time
	// The payment was refunded or lost in a dispute.
	TakenBack   bool
	TakenBackAt time.Time
	// The rules refused the payment for good, and Why.
	Refused   bool
	Why       string
	RefusedAt time.Time
}

func (s Snapshot) Restore() (Grant, error) {
	if _, err := ParseGrantID(s.ID.String()); err != nil {
		return Grant{}, err
	}
	if s.Granted && (s.Flag == "" || s.Added <= 0) {
		return Grant{}, fmt.Errorf("%w: %s granted no time to no flag", ErrInvalidGranted, s.ID)
	}
	if !s.Granted && (s.Flag != "" || s.Added != 0) {
		return Grant{}, fmt.Errorf("%w: %s not granted, with a flag or a length", ErrInvalidGranted, s.ID)
	}
	if s.Held {
		if s.Submission == (submissions.SubmissionID{}) {
			return Grant{}, fmt.Errorf("%w: %s held for no submission", ErrInvalidGranted, s.ID)
		}
		if err := s.Period.check(); err != nil {
			return Grant{}, fmt.Errorf("%w: %s held: %w", ErrInvalidGranted, s.ID, err)
		}
	}
	if !s.Held && (s.Submission != (submissions.SubmissionID{}) || s.Period != "" || !s.OpenAtLeastUntil.IsZero()) {
		return Grant{}, fmt.Errorf("%w: %s not held, with a submission, a period or an end", ErrInvalidGranted, s.ID)
	}
	if s.Refused && (s.Granted || s.Why == "") {
		return Grant{}, fmt.Errorf("%w: %s refused, granted or with no why", ErrInvalidGranted, s.ID)
	}
	if !s.Refused && s.Why != "" {
		return Grant{}, fmt.Errorf("%w: %s not refused, with a why", ErrInvalidGranted, s.ID)
	}
	return Grant{
		id: s.ID, held: s.Held, submission: s.Submission, period: s.Period, heldAt: s.HeldAt,
		openAtLeastUntil: s.OpenAtLeastUntil, granted: s.Granted, flag: s.Flag, added: s.Added, grantedAt: s.GrantedAt,
		takenBack: s.TakenBack, takenBackAt: s.TakenBackAt, refused: s.Refused, why: s.Why, refusedAt: s.RefusedAt,
	}, nil
}
