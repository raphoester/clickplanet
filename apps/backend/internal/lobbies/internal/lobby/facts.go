package lobby

import "time"

// Fact is one change of a lobby, told to every listener once the change is kept.
type Fact interface{ fact() }

type Opened struct{ Lobby Snapshot }

type Joined struct {
	Lobby   ID
	Version uint64
	Account AccountID
	Country Country
}

type Left struct {
	Lobby   ID
	Version uint64
	Account AccountID
}

type Kicked struct {
	Lobby   ID
	Version uint64
	Account AccountID
}

type BetChanged struct {
	Lobby   ID
	Version uint64
	Account AccountID
	Bet     Bet
}

type ReadyMarked struct {
	Lobby   ID
	Version uint64
	Account AccountID
}

type ReadyCleared struct {
	Lobby   ID
	Version uint64
}

type LockingStarted struct {
	Lobby   ID
	Version uint64
}

type LockingDone struct {
	Lobby    ID
	Version  uint64
	StartsAt time.Time
}

type BetShort struct {
	Lobby   ID
	Version uint64
	Account AccountID
	Count   uint32
	Held    uint32
}

type MatchStarted struct {
	Lobby   ID
	Version uint64
}

type BattleFinished struct {
	Lobby    ID
	Version  uint64
	Ranking  []Country
	Outcomes []Outcome
	Gifts    []Gift
}

type BattleCancelled struct {
	Lobby   ID
	Version uint64
	Reason  CancelReason
}

func (Opened) fact()          {}
func (Joined) fact()          {}
func (Left) fact()            {}
func (Kicked) fact()          {}
func (BetChanged) fact()      {}
func (ReadyMarked) fact()     {}
func (ReadyCleared) fact()    {}
func (LockingStarted) fact()  {}
func (LockingDone) fact()     {}
func (BetShort) fact()        {}
func (MatchStarted) fact()    {}
func (BattleFinished) fact()  {}
func (BattleCancelled) fact() {}
