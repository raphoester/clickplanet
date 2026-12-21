package credits

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

var (
	ErrInvalidCredit = errors.New("not the id of a credit")
	ErrInvalidSource = errors.New("not what gives a credit")
	ErrUnknownCredit = errors.New("no such credit")
	ErrNotYours      = errors.New("the credit is another account's")
	ErrUsed          = errors.New("the credit was used already")
	ErrGrantedOther  = errors.New("the credit's id was given another account, period or source")
	ErrInvalidKept   = errors.New("a credit kept in no state it can be in")
)

const maxCreditID = 200

// CreditID names a credit, chosen by what gives it: given twice, a credit is kept once.
type CreditID string

func ParseCreditID(s string) (CreditID, error) {
	if s == "" || len(s) > maxCreditID || strings.IndexFunc(s, unicode.IsSpace) >= 0 {
		return "", fmt.Errorf("%w: %q", ErrInvalidCredit, s)
	}
	return CreditID(s), nil
}

func (id CreditID) String() string {
	return string(id)
}

// Grant is the payment a credit's time is granted as, once used.
func (id CreditID) Grant() grants.GrantID {
	return grants.GrantID("credit:" + string(id))
}

// Source is what gave a credit: coins earned by playing, or the operator. Euros give none yet.
type Source string

const (
	Coins    Source = "coins"
	Operator Source = "operator"
)

func (s Source) check() error {
	switch s {
	case Coins, Operator:
		return nil
	}
	return fmt.Errorf("%w: %q", ErrInvalidSource, s)
}

// Credit is flag time an account holds, from its grant to its use on a flag, once.
type Credit struct {
	id        CreditID
	account   catalog.AccountID
	period    grants.Period
	source    Source
	grantedAt time.Time
	used      bool
	usedAt    time.Time
}

// Granted is a credit held by the account from now.
func Granted(id CreditID, account catalog.AccountID, period grants.Period, source Source, now time.Time) (Credit, error) {
	return Snapshot{ID: id, Account: account, Period: period, Source: source, GrantedAt: now}.Restore()
}

// GivenAgain is nil when other is the credit given again under its id: given twice, it is kept once.
func (c Credit) GivenAgain(other Credit) error {
	if c.id != other.id || c.account != other.account || c.period != other.period || c.source != other.source {
		return fmt.Errorf("%w: %s", ErrGrantedOther, c.id)
	}
	return nil
}

// Spent is the credit used by its account on the target, and the payment its time is granted as, ordered now.
func (c Credit) Spent(by catalog.AccountID, target grants.Target, now time.Time) (Credit, grants.Paid, error) {
	if c.account != by {
		return c, grants.Paid{}, fmt.Errorf("%w: %s", ErrNotYours, c.id)
	}
	if c.used {
		return c, grants.Paid{}, fmt.Errorf("%w: %s", ErrUsed, c.id)
	}
	c.used, c.usedAt = true, now
	return c, grants.Paid{
		Grant: c.id.Grant(), Target: target, Period: c.period, By: by, OrderedAt: now, At: now,
	}, nil
}

func (c Credit) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: c.id, Account: c.account, Period: c.period, Source: c.source, GrantedAt: c.grantedAt, Used: c.used,
		UsedAt: c.usedAt,
	}
}

type Snapshot struct {
	ID        CreditID
	Account   catalog.AccountID
	Period    grants.Period
	Source    Source
	GrantedAt time.Time
	Used      bool
	UsedAt    time.Time
}

func (s Snapshot) Restore() (Credit, error) {
	if _, err := ParseCreditID(s.ID.String()); err != nil {
		return Credit{}, err
	}
	if s.Account == (catalog.AccountID{}) {
		return Credit{}, fmt.Errorf("%w: %s held by no account", ErrInvalidKept, s.ID)
	}
	if _, err := grants.ParsePeriod(string(s.Period)); err != nil {
		return Credit{}, err //nolint:wrapcheck // the parse names it.
	}
	if err := s.Source.check(); err != nil {
		return Credit{}, err
	}
	if s.Used == s.UsedAt.IsZero() {
		return Credit{}, fmt.Errorf("%w: %s used %t at %s", ErrInvalidKept, s.ID, s.Used, s.UsedAt)
	}
	return Credit{
		id: s.ID, account: s.Account, period: s.Period, source: s.Source, grantedAt: s.GrantedAt, used: s.Used,
		usedAt: s.UsedAt,
	}, nil
}

func SpentCredit(grant grants.GrantID) (CreditID, bool) {
	id, ok := strings.CutPrefix(grant.String(), "credit:")
	return CreditID(id), ok
}

func (id CreditID) Replacement() CreditID {
	return CreditID(fmt.Sprintf("returned:%x", sha256.Sum256([]byte(id))))
}
