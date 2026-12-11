package cheating_cases

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	ErrInvalidReport  = errors.New("not a report id")
	ErrInvalidAccount = errors.New("not an account id")
	ErrNoTime         = errors.New("the report has no time")
)

type ReportID uuid.UUID

func ReportIDOf(value string) (ReportID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return ReportID{}, fmt.Errorf("%w: %q", ErrInvalidReport, value)
	}
	return ReportID(id), nil
}

func (r ReportID) String() string { return uuid.UUID(r).String() }

type AccountID uuid.UUID

var NoAccount = AccountID{}

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return NoAccount, fmt.Errorf("%w: %q", ErrInvalidAccount, value)
	}
	return AccountID(id), nil
}

func (a AccountID) String() string { return uuid.UUID(a).String() }

type Report struct {
	ID ReportID
	// NoAccount once the reporter is forgotten.
	Reporter AccountID
	Reported AccountID
	Text     string
	At       time.Time
}

// ReportOf reads a report as support tells it, or as the operator copies it from support's list.
func ReportOf(id, reporter, reported, text string, at *timestamppb.Timestamp) (Report, error) {
	report, err := ReportIDOf(id)
	if err != nil {
		return Report{}, err
	}
	by, err := AccountIDOf(reporter)
	if err != nil {
		return Report{}, fmt.Errorf("the reporter: %w", err)
	}
	about, err := AccountIDOf(reported)
	if err != nil {
		return Report{}, fmt.Errorf("the reported account: %w", err)
	}
	if err := at.CheckValid(); err != nil {
		return Report{}, fmt.Errorf("%w: %w", ErrNoTime, err)
	}
	return Report{ID: report, Reporter: by, Reported: about, Text: text, At: at.AsTime()}, nil
}

type Capture string

const (
	// Frozen as the report came: the ledger as it was then.
	AtReport Capture = "report"
	// Frozen later, by the operator's backfill: the ledger as it was at FrozenAt.
	Backfill Capture = "backfill"
)

// Ledger is what planet's memory holds of the reported account's ring: the window, and every take, oldest first.
type Ledger struct {
	Since time.Time
	Until time.Time
	Takes []LedgerTake
}

type LedgerTake struct {
	Account AccountID
	At      time.Time
	Tile    uint32
	Flag    string
	Scope   string
	Board   string
}

// Take is a take as a case keeps it: its scope by label, never the address.
type Take struct {
	At    time.Time
	Tile  uint32
	Flag  string
	Scope string
	Board string
}

type Account struct {
	Label string
	// NoAccount once the account is forgotten.
	Account  AccountID
	Reported bool
	// Zero when player does not know it.
	MadeAt time.Time
	Takes  []Take
}

type Case struct {
	Report   Report
	FrozenAt time.Time
	Capture  Capture
	Since    time.Time
	Until    time.Time
	Accounts []Account
}

// Freeze names each scope and each account of the ring by a label, the reported account's scopes and the reported
// account first, then the others in the order they first took.
func Freeze(report Report, ledger Ledger, made map[AccountID]time.Time, capture Capture, now time.Time) Case {
	takes := slices.Clone(ledger.Takes)
	slices.SortStableFunc(takes, func(a, b LedgerTake) int { return a.At.Compare(b.At) })

	scopes := labels{prefix: "S", of: map[string]string{}}
	order := labels{prefix: "A", of: map[string]string{}}
	ids := map[string]AccountID{}
	join := func(account AccountID) {
		ids[order.label(account.String())] = account
	}
	join(report.Reported)
	for _, take := range takes {
		if take.Account == report.Reported {
			scopes.label(take.Scope)
		}
	}
	for _, take := range takes {
		scopes.label(take.Scope)
		join(take.Account)
	}

	accounts := make(map[string]*Account, len(ids))
	for label, account := range ids {
		accounts[label] = &Account{Label: label, Account: account, Reported: account == report.Reported, MadeAt: made[account]}
	}
	for _, take := range takes {
		account := accounts[order.of[take.Account.String()]]
		account.Takes = append(account.Takes, Take{
			At: take.At.UTC(), Tile: take.Tile, Flag: take.Flag, Scope: scopes.of[take.Scope], Board: take.Board,
		})
	}

	frozen := Case{
		Report: report, FrozenAt: now.UTC(), Capture: capture, Since: ledger.Since.UTC(), Until: ledger.Until.UTC(),
		Accounts: make([]Account, 0, len(accounts)),
	}
	for _, account := range accounts {
		frozen.Accounts = append(frozen.Accounts, *account)
	}
	slices.SortFunc(frozen.Accounts, func(a, b Account) int { return cmp.Compare(LabelRank(a.Label), LabelRank(b.Label)) })
	return frozen
}

func (c Case) Takes() int {
	takes := 0
	for _, account := range c.Accounts {
		takes += len(account.Takes)
	}
	return takes
}

type labels struct {
	prefix string
	of     map[string]string
}

func (l labels) label(key string) string {
	if label, ok := l.of[key]; ok {
		return label
	}
	label := l.prefix + strconv.Itoa(len(l.of)+1)
	l.of[key] = label
	return label
}

// LabelRank orders A2 before A10.
func LabelRank(label string) int {
	rank, _ := strconv.Atoi(label[1:])
	return rank
}
