// Package planetwords is what progression says in planet's language: the kinds of charge a level unlocks, as
// planet.v1.BonusKind names them.
package planetwords

import (
	"errors"
	"fmt"
	"strings"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
)

var ErrUnknownKind = errors.New("a kind of charge planet does not name")

func BonusKind(kind levels.Kind) (planetv1.BonusKind, error) {
	theirs, known := planetv1.BonusKind_value["BONUS_KIND_"+strings.ToUpper(string(kind))]
	if !known || theirs == int32(planetv1.BonusKind_BONUS_KIND_UNSPECIFIED) {
		return planetv1.BonusKind_BONUS_KIND_UNSPECIFIED, fmt.Errorf("%w: %q", ErrUnknownKind, kind)
	}
	return planetv1.BonusKind(theirs), nil
}

func BonusKinds(kinds []levels.Kind) ([]planetv1.BonusKind, error) {
	theirs := make([]planetv1.BonusKind, 0, len(kinds))
	for _, kind := range kinds {
		bonusKind, err := BonusKind(kind)
		if err != nil {
			return nil, err
		}
		theirs = append(theirs, bonusKind)
	}
	return theirs, nil
}

func KindsOf(theirs []planetv1.BonusKind) ([]levels.Kind, error) {
	kinds := make([]levels.Kind, 0, len(theirs))
	for _, bonusKind := range theirs {
		name, known := planetv1.BonusKind_name[int32(bonusKind)]
		if !known || bonusKind == planetv1.BonusKind_BONUS_KIND_UNSPECIFIED {
			return nil, fmt.Errorf("%w: %d", ErrUnknownKind, bonusKind)
		}
		kinds = append(kinds, levels.Kind(strings.ToLower(strings.TrimPrefix(name, "BONUS_KIND_"))))
	}
	return kinds, nil
}
