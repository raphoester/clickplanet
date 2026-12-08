// Package scenariomessage writes a scenario as promo.v1.Scenario and reads one back: the wire's form, and the
// document the store keeps as protojson.
package scenariomessage

import (
	"google.golang.org/protobuf/types/known/durationpb"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
)

func Encode(s scenarios.Snapshot) *promov1.Scenario {
	message := &promov1.Scenario{
		Name: string(s.Name), Audience: string(s.Audience), On: s.On, ReenterAfter: durationpb.New(s.ReenterAfter),
	}
	for _, step := range s.Steps {
		written := &promov1.ScenarioStep{
			Wait: durationpb.New(step.Wait), LastCall: step.LastCall, Words: map[string]*promov1.MailWords{},
		}
		for tag, words := range step.Words {
			written.Words[string(tag)] = &promov1.MailWords{
				One: version(words.One), Several: version(words.Several),
				SaleOne: version(words.SaleOne), SaleSeveral: version(words.SaleSeveral),
			}
		}
		message.Steps = append(message.Steps, written)
	}
	return message
}

func Decode(m *promov1.Scenario) scenarios.Snapshot {
	snapshot := scenarios.Snapshot{
		Name: scenarios.Name(m.GetName()), Audience: audiences.Name(m.GetAudience()), On: m.GetOn(),
		ReenterAfter: m.GetReenterAfter().AsDuration(),
	}
	for _, step := range m.GetSteps() {
		kept := scenarios.StepSnapshot{
			Wait: step.GetWait().AsDuration(), LastCall: step.GetLastCall(), Words: map[scenarios.Tag]scenarios.WordsSnapshot{},
		}
		for tag, words := range step.GetWords() {
			kept.Words[scenarios.Tag(tag)] = scenarios.WordsSnapshot{
				One: read(words.GetOne()), Several: read(words.GetSeveral()),
				SaleOne: read(words.GetSaleOne()), SaleSeveral: read(words.GetSaleSeveral()),
			}
		}
		snapshot.Steps = append(snapshot.Steps, kept)
	}
	return snapshot
}

func version(v scenarios.VersionSnapshot) *promov1.MailVersion {
	return &promov1.MailVersion{
		Subject: v.Subject, Headline: v.Headline, Line: v.Line, Button: v.Button, Fine: v.Fine, More: v.More,
	}
}

func read(v *promov1.MailVersion) scenarios.VersionSnapshot {
	return scenarios.VersionSnapshot{
		Subject: v.GetSubject(), Headline: v.GetHeadline(), Line: v.GetLine(), Button: v.GetButton(), Fine: v.GetFine(),
		More: v.GetMore(),
	}
}

var kinds = map[promov1.MailVersionKind]scenarios.Kind{
	promov1.MailVersionKind_MAIL_VERSION_KIND_ONE:          scenarios.One,
	promov1.MailVersionKind_MAIL_VERSION_KIND_SEVERAL:      scenarios.Several,
	promov1.MailVersionKind_MAIL_VERSION_KIND_SALE_ONE:     scenarios.SaleOne,
	promov1.MailVersionKind_MAIL_VERSION_KIND_SALE_SEVERAL: scenarios.SaleSeveral,
}

// KindOf is the version the wire names, false for none.
func KindOf(kind promov1.MailVersionKind) (scenarios.Kind, bool) {
	read, ok := kinds[kind]
	return read, ok
}
