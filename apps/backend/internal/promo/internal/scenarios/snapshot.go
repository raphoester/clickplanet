package scenarios

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
)

// Snapshot is a scenario as the operator writes it and the store keeps it.
type Snapshot struct {
	Name         Name
	Audience     audiences.Name
	On           bool
	ReenterAfter time.Duration
	Steps        []StepSnapshot
}

type StepSnapshot struct {
	Wait     time.Duration
	LastCall bool
	Words    map[Tag]WordsSnapshot
}

type WordsSnapshot struct {
	One, Several, SaleOne, SaleSeveral VersionSnapshot
}

type VersionSnapshot struct {
	Subject, Headline, Line, Button, Fine, More string
}

func (w WordsSnapshot) of(kind Kind) VersionSnapshot {
	switch kind {
	case Several:
		return w.Several
	case SaleOne:
		return w.SaleOne
	case SaleSeveral:
		return w.SaleSeveral
	case One:
	}
	return w.One
}

// Restore checks the whole scenario and answers every refusal at once.
func (s Snapshot) Restore() (Scenario, error) {
	if reasons := s.Refusals(); len(reasons) > 0 {
		return Scenario{}, fmt.Errorf("%w: %s", ErrInvalidScenario, strings.Join(reasons, "; "))
	}
	scenario := Scenario{name: s.Name, audience: s.Audience, on: s.On, reenterAfter: s.ReenterAfter}
	for _, kept := range s.Steps {
		restored := step{wait: kept.Wait, lastCall: kept.LastCall, words: map[Tag]words{}}
		for tag, written := range kept.Words {
			versions := map[Kind]Version{}
			for _, kind := range Kinds() {
				v := written.of(kind)
				versions[kind] = Version{
					subject: v.Subject, headline: v.Headline, line: v.Line, button: v.Button, fine: v.Fine, more: v.More,
				}
			}
			restored.words[tag] = words{versions: versions}
		}
		scenario.steps = append(scenario.steps, restored)
	}
	return scenario, nil
}

// Refusals is every reason the rules refuse the scenario, none for one they take.
func (s Snapshot) Refusals() []string {
	var reasons []string
	if _, err := NameOf(string(s.Name)); err != nil {
		reasons = append(reasons, strings.TrimPrefix(err.Error(), ErrInvalidScenario.Error()+": "))
	}
	if _, err := audiences.NameOf(string(s.Audience)); err != nil {
		reasons = append(reasons, err.Error())
	}
	if s.ReenterAfter < 0 || s.ReenterAfter > maxReenterAfter {
		reasons = append(reasons, fmt.Sprintf("reenterAfter %s is not between 0 and %s", s.ReenterAfter, maxReenterAfter))
	}
	if len(s.Steps) == 0 || len(s.Steps) > maxSteps {
		reasons = append(reasons, fmt.Sprintf("%d steps, and 1 to %d are taken", len(s.Steps), maxSteps))
	}
	for i, kept := range s.Steps {
		where := fmt.Sprintf("step %d", i+1)
		if kept.Wait < 0 || kept.Wait > maxWait {
			reasons = append(reasons, fmt.Sprintf("%s: a wait of %s is not between 0 and %s", where, kept.Wait, maxWait))
		}
		if _, ok := kept.Words[English]; !ok {
			reasons = append(reasons, where+": no words in English, which a player reads when its language has none")
		}
		for _, tag := range slices.Sorted(maps.Keys(kept.Words)) {
			if !tagShape.MatchString(string(tag)) {
				reasons = append(reasons, fmt.Sprintf("%s: %q is not a language tag such as en, fr or pt-BR", where, tag))
			}
			for _, kind := range Kinds() {
				reasons = append(reasons, kept.Words[tag].of(kind).refusals(fmt.Sprintf("%s %s %s", where, tag, kind), kind)...)
			}
		}
	}
	return reasons
}

func (s Scenario) TakeSnapshot() Snapshot {
	snapshot := Snapshot{Name: s.name, Audience: s.audience, On: s.on, ReenterAfter: s.reenterAfter}
	for _, kept := range s.steps {
		written := StepSnapshot{Wait: kept.wait, LastCall: kept.lastCall, Words: map[Tag]WordsSnapshot{}}
		for tag, words := range kept.words {
			written.Words[tag] = WordsSnapshot{
				One: words.of(One).TakeSnapshot(), Several: words.of(Several).TakeSnapshot(),
				SaleOne: words.of(SaleOne).TakeSnapshot(), SaleSeveral: words.of(SaleSeveral).TakeSnapshot(),
			}
		}
		snapshot.Steps = append(snapshot.Steps, written)
	}
	return snapshot
}

// Changes is what saving after over before changes, one line each: none for the same scenario. A zero before is a new
// scenario.
func Changes(before, after Snapshot) []string {
	if before.Name == "" {
		return []string{fmt.Sprintf("a new scenario, %s, over %s, %s, with %d steps", after.Name, after.Audience,
			onWord(after.On), len(after.Steps))}
	}
	var lines []string
	differ := func(what string, was, is any) {
		if fmt.Sprint(was) != fmt.Sprint(is) {
			lines = append(lines, fmt.Sprintf("%s: %v → %v", what, was, is))
		}
	}
	differ("audience", before.Audience, after.Audience)
	differ("on", onWord(before.On), onWord(after.On))
	differ("reenterAfter", before.ReenterAfter, after.ReenterAfter)
	for i := range max(len(before.Steps), len(after.Steps)) {
		where := fmt.Sprintf("step %d", i+1)
		switch {
		case i >= len(before.Steps):
			lines = append(lines, where+" added")
			continue
		case i >= len(after.Steps):
			lines = append(lines, where+" removed")
			continue
		}
		was, is := before.Steps[i], after.Steps[i]
		differ(where+" wait", was.Wait, is.Wait)
		differ(where+" lastCall", was.LastCall, is.LastCall)
		tags := slices.Sorted(maps.Keys(maps.Collect(func(yield func(Tag, bool) bool) {
			for tag := range was.Words {
				yield(tag, true)
			}
			for tag := range is.Words {
				yield(tag, true)
			}
		})))
		for _, tag := range tags {
			old, had := was.Words[tag]
			now, has := is.Words[tag]
			switch {
			case !had:
				lines = append(lines, fmt.Sprintf("%s words in %s added", where, tag))
			case !has:
				lines = append(lines, fmt.Sprintf("%s words in %s removed", where, tag))
			default:
				for _, kind := range Kinds() {
					a, b := old.of(kind), now.of(kind)
					at := fmt.Sprintf("%s %s %s", where, tag, kind)
					differ(at+" subject", quoted(a.Subject), quoted(b.Subject))
					differ(at+" headline", quoted(a.Headline), quoted(b.Headline))
					differ(at+" line", quoted(a.Line), quoted(b.Line))
					differ(at+" button", quoted(a.Button), quoted(b.Button))
					differ(at+" fine", quoted(a.Fine), quoted(b.Fine))
					differ(at+" more", quoted(a.More), quoted(b.More))
				}
			}
		}
	}
	return lines
}

func onWord(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func quoted(words string) string { return fmt.Sprintf("%q", words) }
