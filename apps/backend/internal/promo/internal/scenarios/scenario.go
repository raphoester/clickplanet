// Package scenarios is the marketing mails' rules as data: a scenario is one audience and an ordered list of steps,
// each a wait and then a mail, with no branches, kept whole and checked whole at each save. Who may enter is the
// audience's code; what no scenario changes (the opt-out, a bounce, an account leaving, one mail a day) is the round's.
package scenarios

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
)

var (
	ErrInvalidScenario = errors.New("the scenario is refused")
	ErrUnknownScenario = errors.New("no scenario of that name")
	ErrUnknownStep     = errors.New("the scenario has no such step")
)

// Name is a scenario's, as its sequences and mails name it.
type Name string

var nameShape = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

func NameOf(name string) (Name, error) {
	if !nameShape.MatchString(name) {
		return "", fmt.Errorf("%w: the name %q is not 1 to 40 lowercase letters, digits and dashes", ErrInvalidScenario, name)
	}
	return Name(name), nil
}

const (
	maxSteps        = 10
	maxWait         = 90 * 24 * time.Hour
	maxReenterAfter = 365 * 24 * time.Hour
	// A running sale's last day: when a lastCall step goes.
	lastDay = 24 * time.Hour
)

type Scenario struct {
	name         Name
	audience     audiences.Name
	on           bool
	reenterAfter time.Duration
	steps        []step
}

type step struct {
	wait     time.Duration
	lastCall bool
	words    map[Tag]words
}

func (s Scenario) Name() Name                  { return s.name }
func (s Scenario) Audience() audiences.Name    { return s.audience }
func (s Scenario) On() bool                    { return s.on }
func (s Scenario) ReenterAfter() time.Duration { return s.reenterAfter }

// Steps is how many it has.
func (s Scenario) Steps() int { return len(s.steps) }

// Due is when a step goes, by its wait from waitsFrom, and whether a running sale's last day moved it there: a
// lastCall step goes in the sale's last 24 hours whatever its wait, earlier when it would fall after the sale, later
// when it would fall before its last day. saleEnds is the running sale's end, nil for none.
func (s Scenario) Due(index int, waitsFrom time.Time, saleEnds *time.Time) (time.Time, bool, error) {
	if index < 0 || index >= len(s.steps) {
		return time.Time{}, false, fmt.Errorf("%w: step %d of %d", ErrUnknownStep, index+1, len(s.steps))
	}
	at := waitsFrom.Add(s.steps[index].wait)
	if !s.steps[index].lastCall || saleEnds == nil {
		return at, false, nil
	}
	last := saleEnds.Add(-lastDay)
	if at.Before(last) || !at.Before(*saleEnds) {
		return last, true, nil
	}
	return at, false, nil
}

// Words is a step's version in a language: the account's when the step has words in it, else English, and the tag
// read.
func (s Scenario) Words(index int, kind Kind, tag Tag) (Version, Tag, error) {
	if index < 0 || index >= len(s.steps) {
		return Version{}, "", fmt.Errorf("%w: step %d of %d", ErrUnknownStep, index+1, len(s.steps))
	}
	words, ok := s.steps[index].words[tag]
	if !ok {
		tag = English
		words = s.steps[index].words[English]
	}
	return words.of(kind), tag, nil
}
