package clash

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

// Over: the clash holds nobody any more, and nothing moves in it.
func (p Phase) Over() bool { return p == PhaseFinished || p == PhaseCancelled }

// Driven: the reconciler moves the clash on, step by step, until it answers.
func (p Phase) Driven() bool {
	switch p {
	case PhaseLocking, PhaseReopening, PhaseLocked, PhasePlaying, PhaseSettling, PhaseCancelling:
		return true
	case PhaseOpen, PhaseFinished, PhaseCancelled:
		return false
	}
	return false
}

// Moving is a clash the reconciler drives, in the phase it is in.
type Moving struct {
	Clash ID
	Phase Phase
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
