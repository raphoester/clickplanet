package allegiancemessage

import (
	"errors"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/planetmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
)

func Encode(flag string, changeableAt time.Time, locked bool) *planetv1.Allegiance {
	allegiance := &planetv1.Allegiance{CountryId: flag, Locked: locked}
	rules := cpflags.RulesFor(flag)
	if rules != (cpflags.PlayRules{}) {
		allegiance.Policy = &planetv1.FlagPolicy{
			NoBonuses: rules.NoBonuses, NoMissions: rules.NoMissions, NoStakes: rules.NoStakes,
			RefillMultiplier: rules.RefillMultiplier,
		}
	}
	if !changeableAt.IsZero() {
		allegiance.ChangeableAtUnixMs = changeableAt.UnixMilli()
	}

	return allegiance
}

// Active returns the flag the account can actually play for. After leaving
// the occupation, its rejoin deadline is separate from the country's lock.
func Active(country *planetv1.Allegiance, side clicks.Support) *planetv1.Allegiance {
	if side.Supporting {
		country = Encode(side.Flag, side.ChangeableAt, country.GetLocked())
	}
	if country != nil && side.Opening.Epoch != 0 {
		pledge := &planetv1.OccupationPledge{Opening: planetmessage.Version(side.Opening), Supporting: side.Supporting}
		if !side.ChangeableAt.IsZero() {
			pledge.ChangeableAtUnixMs = side.ChangeableAt.UnixMilli()
		}
		country.Occupation = pledge
	}
	return country
}

// Refusal is a write refused for its flag: another flag than the account's.
func Refusal(err error) (*connect.Error, bool) {
	var refusal allegiances.Refusal
	if !errors.As(err, &refusal) {
		return nil, false
	}

	refused := connect.NewError(connect.CodeFailedPrecondition, refusal.Reason)
	if detail, detailErr := connect.NewErrorDetail(Encode(refusal.Flag, refusal.Until, refusal.Locked)); detailErr == nil {
		refused.AddDetail(detail)
	}

	return refused, true
}
