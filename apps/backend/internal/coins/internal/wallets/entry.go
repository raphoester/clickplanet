package wallets

import (
	"encoding/binary"
	"time"

	"github.com/google/uuid"
)

type EntryID uuid.UUID

func (id EntryID) String() string { return uuid.UUID(id).String() }

var missionsEntries = uuid.MustParse("6b1f3c2e-8a54-4d0e-9f27-3c1d5e7a9b40")

func MissionsEntryOf(account AccountID, doneInAll uint64) EntryID {
	name := make([]byte, 0, len(account)+8)
	name = append(name, account[:]...)
	name = binary.BigEndian.AppendUint64(name, doneInAll)
	return EntryID(uuid.NewSHA1(missionsEntries, name))
}

type Source string

const (
	FromMissions Source = "missions"
	FromOperator Source = "operator"
	ForPurchase  Source = "purchase"
	FromRefund   Source = "refund"
)

type Operator struct {
	Account AccountID
	Client  string
}

type Entry struct {
	ID       EntryID
	Account  AccountID
	Coins    int64
	Source   Source
	At       time.Time
	Operator Operator
	Reason   string
}
