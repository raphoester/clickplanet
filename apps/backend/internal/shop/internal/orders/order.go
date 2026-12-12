package orders

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

var (
	ErrGuest          = errors.New("only a signed-in account pays: a guest's is deleted after 90 days away")
	ErrInvalidAccount = errors.New("not the id of an account")
	ErrInvalidTarget  = errors.New("time is bought for one submission or one flag")
	ErrNoAgreement    = errors.New("the buyer must ask for the flag to start at once, and so end its right to cancel")
	ErrNotOurs        = errors.New("not an order of the shop's")
	ErrInvalidSource  = errors.New("a source is a short tag: 1 to 64 letters, digits, ':' and '-'")
)

// AccountID is the account that pays: the founder of the flag.
type AccountID uuid.UUID

func ParseAccountID(s string) (AccountID, error) {
	id, err := uuid.Parse(s)
	if err != nil || id == uuid.Nil {
		return AccountID{}, fmt.Errorf("%w: %q", ErrInvalidAccount, s)
	}
	return AccountID(id), nil
}

func (id AccountID) String() string {
	return uuid.UUID(id).String()
}

// BuyerOf is the account a call came from, when it may pay: a flag's time needs a founder that lasts.
func BuyerOf(account string, linked bool) (AccountID, error) {
	id, err := ParseAccountID(account)
	if err != nil {
		return AccountID{}, fmt.Errorf("%w: %w", ErrGuest, err)
	}
	if !linked {
		return AccountID{}, fmt.Errorf("%w: %s", ErrGuest, id)
	}
	return id, nil
}

// Target is what the time is bought for: the approved submission of a new flag, or a flag opened since. The shop keeps
// its id as the flags module gave it; the flags module checks it.
type Target struct {
	submission string
	flag       string
}

var (
	submissionShape = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	flagShape       = regexp.MustCompile(`^r-[a-z0-9]{10}$|^[a-z]{2}$|^gb-[a-z]{3}$`)
)

func ParseTarget(submission, flag string) (Target, error) {
	switch {
	case submission != "" && flag == "" && submissionShape.MatchString(submission):
		return Target{submission: submission}, nil
	case flag != "" && submission == "" && flagShape.MatchString(flag):
		return Target{flag: flag}, nil
	}
	return Target{}, fmt.Errorf("%w: submission %q, flag %q", ErrInvalidTarget, submission, flag)
}

// Submission is the submission's id, or empty for a flag.
func (t Target) Submission() string {
	return t.submission
}

// Flag is the flag's code, or empty for a submission.
func (t Target) Flag() string {
	return t.flag
}

// TargetKind names a target's kind where it is kept.
type TargetKind string

const (
	SubmissionTarget TargetKind = "submission"
	FlagTarget       TargetKind = "flag"
)

// Kept is the target's kind and id, as a store keeps them.
func (t Target) Kept() (TargetKind, string) {
	if t.submission != "" {
		return SubmissionTarget, t.submission
	}
	return FlagTarget, t.flag
}

func TargetOf(kind TargetKind, id string) (Target, error) {
	switch kind {
	case SubmissionTarget:
		return ParseTarget(id, "")
	case FlagTarget:
		return ParseTarget("", id)
	}
	return Target{}, fmt.Errorf("%w: a %q", ErrInvalidTarget, kind)
}

// Source is where a buyer came from, as the page tags its checkout (a marketing mail's visit sends "mail:<mail id>"):
// an opaque tag the shop keeps, tells Stripe and counts, and never reads. The zero Source is none.
type Source string

var sourceShape = regexp.MustCompile(`^[A-Za-z0-9:-]{1,64}$`)

// ParseSource is none for an empty tag.
func ParseSource(s string) (Source, error) {
	if s == "" {
		return "", nil
	}
	if !sourceShape.MatchString(s) {
		return "", fmt.Errorf("%w: %q", ErrInvalidSource, s)
	}
	return Source(s), nil
}

func (s Source) String() string {
	return string(s)
}

// Order is what a buyer asked for on the page: a plan, for a submission or a flag of its own.
type Order struct {
	checkout CheckoutID
	buyer    AccountID
	plan     plans.Plan
	target   Target
	// When the buyer asked for the flag to start at once: Stripe keeps it with the payment.
	agreedAt time.Time
	source   Source
}

// Place is the order, once the buyer asked for the flag to start at once and so ended its right to cancel: the EU's
// rule for digital content supplied at once, which Stripe's page does not ask.
func Place(buyer AccountID, plan plans.Plan, target Target, startsNow bool, source Source, at time.Time) (Order, error) {
	if !startsNow {
		return Order{}, ErrNoAgreement
	}
	return Order{
		checkout: CheckoutID(uuid.NewString()), buyer: buyer, plan: plan, target: target, agreedAt: at, source: source,
	}, nil
}

// Source is where its buyer came from, none for an order the page tagged with none.
func (o Order) Source() Source {
	return o.source
}

// CheckoutID links one page to its initial payment, including an invoice which lacks a session id.
type CheckoutID string

func ParseCheckoutID(s string) CheckoutID {
	id, err := uuid.Parse(s)
	if err != nil || id == uuid.Nil || id.String() != s {
		return ""
	}
	return CheckoutID(s)
}

func (o Order) Checkout() CheckoutID { return o.checkout }

// CheckoutOf leaves an older order or an unreadable reference unlinked without holding up delivery.
func CheckoutOf(metadata map[string]string) CheckoutID {
	return ParseCheckoutID(metadata[checkoutKey])
}

const (
	checkoutKey   = "checkout_id"
	accountKey    = "account_id"
	submissionKey = "submission_id"
	flagKey       = "flag"
	planKey       = "plan"
	agreedKey     = "starts_now_agreed_at"
	sourceKey     = "source"
)

// Metadata is what Stripe keeps of the order, on the session, and on the payment or the subscription that renews it:
// each payment it tells names the order by it, and the source it came from.
func (o Order) Metadata() map[string]string {
	metadata := map[string]string{
		checkoutKey: string(o.checkout), accountKey: o.buyer.String(), planKey: string(o.plan),
		agreedKey: o.agreedAt.UTC().Format(time.RFC3339),
	}
	if o.target.submission != "" {
		metadata[submissionKey] = o.target.submission
	} else {
		metadata[flagKey] = o.target.flag
	}
	if o.source != "" {
		metadata[sourceKey] = o.source.String()
	}
	return metadata
}

// SourceOf is the source Stripe tells an order came from. A tag that does not read is none: a payment's time never
// waits on what the funnel counts.
func SourceOf(metadata map[string]string) Source {
	source, err := ParseSource(metadata[sourceKey])
	if err != nil {
		return ""
	}
	return source
}

func (o Order) TakeSnapshot() Snapshot {
	return Snapshot{Buyer: o.buyer, Plan: o.plan, Target: o.target, AgreedAt: o.agreedAt}
}

type Snapshot struct {
	Buyer    AccountID
	Plan     plans.Plan
	Target   Target
	AgreedAt time.Time
}

// FromMetadata is the order Stripe tells of. ErrNotOurs for what the shop never sold: the account sells other things.
func FromMetadata(metadata map[string]string) (Snapshot, error) {
	if metadata[planKey] == "" || metadata[accountKey] == "" {
		return Snapshot{}, ErrNotOurs
	}
	buyer, err := ParseAccountID(metadata[accountKey])
	if err != nil {
		return Snapshot{}, err
	}
	plan, err := plans.ParsePlan(metadata[planKey])
	if err != nil {
		return Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	target, err := ParseTarget(metadata[submissionKey], metadata[flagKey])
	if err != nil {
		return Snapshot{}, err
	}
	agreedAt, err := time.Parse(time.RFC3339, metadata[agreedKey])
	if err != nil {
		return Snapshot{}, fmt.Errorf("the order's agreement: %w", err)
	}
	return Snapshot{Buyer: buyer, Plan: plan, Target: target, AgreedAt: agreedAt.UTC()}, nil
}

// Resume restores the same consent time, source and idempotency key after a connection loss.
func Resume(id CheckoutID, kept Snapshot, source Source) (Order, error) {
	if ParseCheckoutID(string(id)) == "" || kept.Buyer == (AccountID{}) || kept.AgreedAt.IsZero() {
		return Order{}, errors.New("invalid stored checkout")
	}
	if _, err := plans.ParsePlan(string(kept.Plan)); err != nil {
		return Order{}, fmt.Errorf("stored checkout plan: %w", err)
	}
	if _, err := ParseSource(source.String()); err != nil {
		return Order{}, err
	}
	return Order{checkout: id, buyer: kept.Buyer, plan: kept.Plan, target: kept.Target, agreedAt: kept.AgreedAt, source: source}, nil
}
