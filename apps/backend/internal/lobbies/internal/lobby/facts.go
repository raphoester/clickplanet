package lobby

import "time"

// Fact is one change of a lobby; every version tells at least one, so a missing version is a gap.
type Fact interface{ Stamp() Stamp }

type Stamp struct {
	Lobby   ID
	Version uint64
}

type LeaveReason string

const (
	LeftByChoice      LeaveReason = "chose"
	AllegianceChanged LeaveReason = "allegiance_changed"
)

type StopReason string

const (
	StoppedAllegiance StopReason = "allegiance_changed"
	StoppedMapBusy    StopReason = "map_busy"
)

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
	Reason  LeaveReason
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

type LockingStopped struct {
	Lobby   ID
	Version uint64
	Reason  StopReason
}

type Reopened struct {
	Lobby   ID
	Version uint64
}

type MatchStarted struct {
	Lobby   ID
	Version uint64
}

type Settling struct {
	Lobby   ID
	Version uint64
	Ranking []Country
}

type BattleFinished struct {
	Lobby    ID
	Version  uint64
	Ranking  []Country
	Outcomes []Outcome
	Gifts    []Gift
}

type Cancelling struct {
	Lobby   ID
	Version uint64
	Reason  CancelReason
}

type BattleCancelled struct {
	Lobby   ID
	Version uint64
	Reason  CancelReason
}

func (f Opened) Stamp() Stamp          { return Stamp{Lobby: f.Lobby.ID, Version: f.Lobby.Version} }
func (f Joined) Stamp() Stamp          { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f Left) Stamp() Stamp            { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f Kicked) Stamp() Stamp          { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f BetChanged) Stamp() Stamp      { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f ReadyMarked) Stamp() Stamp     { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f ReadyCleared) Stamp() Stamp    { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f LockingStarted) Stamp() Stamp  { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f LockingDone) Stamp() Stamp     { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f BetShort) Stamp() Stamp        { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f LockingStopped) Stamp() Stamp  { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f Reopened) Stamp() Stamp        { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f MatchStarted) Stamp() Stamp    { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f Settling) Stamp() Stamp        { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f BattleFinished) Stamp() Stamp  { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f Cancelling) Stamp() Stamp      { return Stamp{Lobby: f.Lobby, Version: f.Version} }
func (f BattleCancelled) Stamp() Stamp { return Stamp{Lobby: f.Lobby, Version: f.Version} }

func Ends(f Fact) bool {
	switch f.(type) {
	case BattleFinished, BattleCancelled:
		return true
	}
	return false
}
