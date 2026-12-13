package lobby

type Phase string

const (
	PhaseOpen       Phase = "open"
	PhaseLocking    Phase = "locking"
	PhaseReopening  Phase = "reopening"
	PhaseLocked     Phase = "locked"
	PhasePlaying    Phase = "playing"
	PhaseSettling   Phase = "settling"
	PhaseFinished   Phase = "finished"
	PhaseCancelling Phase = "cancelling"
	PhaseCancelled  Phase = "cancelled"
)

// Over: the lobby holds nobody any more, and nothing moves in it.
func (p Phase) Over() bool { return p == PhaseFinished || p == PhaseCancelled }

// Driven: the reconciler moves the lobby on, step by step, until it answers.
func (p Phase) Driven() bool {
	switch p {
	case PhaseLocking, PhaseReopening, PhaseLocked, PhasePlaying, PhaseSettling, PhaseCancelling:
		return true
	case PhaseOpen, PhaseFinished, PhaseCancelled:
		return false
	}
	return false
}

type CancelReason string

const (
	NotCancelled   CancelReason = ""
	OrganiserLeft  CancelReason = "organiser_left"
	MatchLost      CancelReason = "match_lost"
	PlanetRefused  CancelReason = "planet_refused"
	OperatorCalled CancelReason = "operator"
	SwitchedOff    CancelReason = "switched_off"
)
