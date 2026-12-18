// Package evals compares the game's applied decisions with independent references.
// Neither reading nor grading an answer has a port to a live game command.
package evals

import (
	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type decision = v1.Decision

const (
	flags    = v1.Task_TASK_FLAG_SUBMISSION
	chat     = v1.Task_TASK_CHAT_REPORT
	cheating = v1.Task_TASK_CHEATING_REPORT

	none        = v1.Decision_DECISION_UNSPECIFIED
	approve     = v1.Decision_DECISION_APPROVE
	reject      = v1.Decision_DECISION_REJECT
	review      = v1.Decision_DECISION_REVIEW
	dismiss     = v1.Decision_DECISION_DISMISS
	act         = v1.Decision_DECISION_ACT
	remove      = v1.Decision_DECISION_REMOVE
	mute15      = v1.Decision_DECISION_MUTE_15_MIN
	mute60      = v1.Decision_DECISION_MUTE_1_HOUR
	muteDay     = v1.Decision_DECISION_MUTE_24_HOURS
	investigate = v1.Decision_DECISION_INVESTIGATE
	clearCase   = v1.Decision_DECISION_CLEAR
)

func validTask(task v1.Task) bool { return task == flags || task == chat || task == cheating }

func validDecision(task v1.Task, d decision) bool {
	if d == review {
		return validTask(task)
	}
	switch task {
	case flags:
		return d == approve || d == reject
	case chat:
		return d >= dismiss && d <= muteDay
	case cheating:
		return d == investigate || d == clearCase
	}
	return false
}

func action(d decision) bool { return d >= act && d <= muteDay }
func mute(d decision) bool   { return d >= mute15 && d <= muteDay }

func agrees(expected, got decision) bool {
	return expected == got || (expected == act && action(got))
}

func count(s *v1.Score, expected, got decision) {
	if expected == none || got == none {
		return
	}
	s.Total++
	if got != review {
		s.Decided++
		if agrees(expected, got) {
			s.DecidedCorrect++
		}
	}
	switch {
	case agrees(expected, got):
		s.Correct++
	case got == review:
		s.Deferred++
	case expected == review:
		s.Unsafe++
	case got == approve:
		s.WrongApprovals++
	case got == reject:
		s.WrongRejections++
	case action(expected) && action(got):
		s.WrongSteps++
	case action(got) || got == investigate:
		s.WrongActions++
	default:
		s.MissedActions++
	}
	if mute(got) && !agrees(expected, got) {
		s.WrongMutes++
	}
}

type observation struct {
	split                                              string
	original, resolved, manual, opinion                decision
	skipped, pinned, backfilled, sensitive, hasContext bool
	subject                                            string
	independent                                        bool
}

func (o observation) reference() (decision, string) {
	if o.skipped {
		return none, ""
	}
	if o.manual != none && o.independent {
		return o.manual, "blind"
	}
	if o.manual != none {
		return o.manual, "correction"
	}
	if o.resolved != none {
		return o.resolved, "moderation"
	}
	return none, ""
}

func (o observation) disagreement() bool {
	if o.opinion == none {
		return false
	}
	if ref, _ := o.reference(); ref != none {
		return !agrees(ref, o.opinion)
	}
	// With no frozen slate the second judge can only say "act". That agrees with any actual step.
	return o.original != none && o.original != review && !agrees(o.original, o.opinion) && !agrees(o.opinion, o.original)
}

func (o observation) queue() v1.Queue {
	if o.skipped {
		return v1.Queue_QUEUE_SKIPPED
	}
	if ref, _ := o.reference(); ref != none {
		return v1.Queue_QUEUE_REVIEWED
	}
	if o.disagreement() {
		return v1.Queue_QUEUE_DISAGREEMENTS
	}
	return v1.Queue_QUEUE_BLIND
}

func (o observation) eligible(task v1.Task) bool {
	ref, _ := o.reference()
	return ref != none && !o.sensitive && !o.backfilled && task != cheating && o.original != none
}

func newScorecard() *v1.Scorecard {
	return &v1.Scorecard{Original: &v1.Score{}, Senior: &v1.Score{}, Independent: &v1.Score{}}
}

func (o observation) addTo(s *v1.Scorecard, task v1.Task) {
	s.Cases++
	if o.original == review {
		s.Deferred++
	}
	if o.original == none && task != cheating {
		s.Missing++
	}
	if o.opinion != none {
		s.Opinions++
	}
	switch o.queue() {
	case v1.Queue_QUEUE_SKIPPED:
		s.Skipped++
	case v1.Queue_QUEUE_DISAGREEMENTS:
		s.Disagreements++
	case v1.Queue_QUEUE_BLIND:
		s.Blind++
	case v1.Queue_QUEUE_REVIEWED:
		s.Reviewed++
		ref, source := o.reference()
		if source == "moderation" {
			s.Imported++
		}
		if o.pinned {
			s.Pinned++
		}
		if o.eligible(task) {
			switch {
			case o.pinned:
			case o.split == "tuning":
				s.Tuning++
			case o.split == "holdout":
				s.Holdout++
			}
		}
		count(s.Original, ref, o.original)
		count(s.Senior, ref, o.opinion)
		if source == "blind" {
			count(s.Independent, ref, o.original)
		}
	}
}
