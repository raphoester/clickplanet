package clash

import "time"

type Fact interface{ Stamp() Stamp }

type Stamp struct {
	Clash   ID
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

type Opened struct{ Clash Snapshot }

type Joined struct {
	Clash   ID
	Version uint64
	Account AccountID
	Country Country
	Level   uint32
}

type Left struct {
	Clash   ID
	Version uint64
	Account AccountID
	Reason  LeaveReason
}

type Kicked struct {
	Clash   ID
	Version uint64
	Account AccountID
}

type BetChanged struct {
	Clash    ID
	Version  uint64
	Account  AccountID
	Bet      Bet
	Previous uint32
	Stake    []TileID
	Short    bool
}

type Changed struct {
	Clash       ID
	Version     uint64
	Game        Game
	TeamSize    uint32
	WasGame     Game
	WasTeamSize uint32
}

type ReadyMarked struct {
	Clash   ID
	Version uint64
	Account AccountID
}

type ReadyCleared struct {
	Clash   ID
	Version uint64
}

type LockingStarted struct {
	Clash   ID
	Version uint64
}

type LockingDone struct {
	Clash    ID
	Version  uint64
	StartsAt time.Time
	Stakes   []Stake
}

type Stake struct {
	Account AccountID
	Tiles   []TileID
}

type BetShort struct {
	Clash   ID
	Version uint64
	Account AccountID
	Count   uint32
	Held    uint32
	Stake   []TileID
}

type LockingStopped struct {
	Clash   ID
	Version uint64
	Reason  StopReason
}

type Reopened struct {
	Clash   ID
	Version uint64
}

type MatchStarted struct {
	Clash   ID
	Version uint64
}

type Settling struct {
	Clash   ID
	Version uint64
	Ranking []Country
}

type Finished struct {
	Clash    ID
	Version  uint64
	Ranking  []Country
	Outcomes []Outcome
	Gifts    []Gift
}

type Cancelling struct {
	Clash   ID
	Version uint64
	Reason  CancelReason
}

type Cancelled struct {
	Clash   ID
	Version uint64
	Reason  CancelReason
}

func (f Opened) Stamp() Stamp         { return Stamp{Clash: f.Clash.ID, Version: f.Clash.Version} }
func (f Joined) Stamp() Stamp         { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f Left) Stamp() Stamp           { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f Kicked) Stamp() Stamp         { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f BetChanged) Stamp() Stamp     { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f Changed) Stamp() Stamp        { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f ReadyMarked) Stamp() Stamp    { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f ReadyCleared) Stamp() Stamp   { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f LockingStarted) Stamp() Stamp { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f LockingDone) Stamp() Stamp    { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f BetShort) Stamp() Stamp       { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f LockingStopped) Stamp() Stamp { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f Reopened) Stamp() Stamp       { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f MatchStarted) Stamp() Stamp   { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f Settling) Stamp() Stamp       { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f Finished) Stamp() Stamp       { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f Cancelling) Stamp() Stamp     { return Stamp{Clash: f.Clash, Version: f.Version} }
func (f Cancelled) Stamp() Stamp      { return Stamp{Clash: f.Clash, Version: f.Version} }

func Ends(f Fact) bool {
	switch f.(type) {
	case Finished, Cancelled:
		return true
	}
	return false
}
