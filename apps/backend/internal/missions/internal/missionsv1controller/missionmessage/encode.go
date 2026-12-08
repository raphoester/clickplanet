package missionmessage

import (
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/get_missions_usecase"
)

var ErrUnknownKind = errors.New("no message for this kind of mission")

// Missions is the account's slate as GetMissions answers it: whether the rules in force pause the missions, and when
// the next comes once the account finished its most.
func Missions(read get_missions_usecase.Out) (*missionsv1.GetMissionsResponse, error) {
	encoded := &missionsv1.GetMissionsResponse{Paused: read.Rules.Off}
	if next, capped := read.Slate.NextAt(read.At, read.Rules); capped {
		encoded.NextAtUnixMs = proto.Int64(next.UnixMilli())
	}
	for _, status := range read.Slate.Statuses(read.At) {
		mission, err := Mission(status)
		if err != nil {
			return nil, err
		}
		encoded.Missions = append(encoded.Missions, mission)
	}
	return encoded, nil
}

func Mission(status missions.MissionStatus) (*missionsv1.Mission, error) {
	encoded := &missionsv1.Mission{
		Id:     status.Mission.ID.String(),
		Done:   status.Done,
		Paid:   status.Paid,
		Reward: &missionsv1.MissionReward{Kind: &missionsv1.MissionReward_Xp{Xp: &missionsv1.Xp{}}},
	}
	if !status.LapsesAt.IsZero() {
		encoded.LapsesAtUnixMs = proto.Int64(status.LapsesAt.UnixMilli())
	}

	switch order := status.Mission.Order.(type) {
	case missions.TakeFor:
		encoded.Kind = &missionsv1.Mission_TakeFor{TakeFor: &missionsv1.TakeFor{
			CountryId: order.Flag, Goal: order.Goal, Taken: status.Progress,
		}}
	case missions.TakeFrom:
		encoded.Kind = &missionsv1.Mission_TakeFrom{TakeFrom: &missionsv1.TakeFrom{
			CountryId: order.Flag, Goal: order.Goal, Taken: status.Progress,
		}}
	case missions.TakeIn:
		encoded.Kind = &missionsv1.Mission_TakeIn{TakeIn: &missionsv1.TakeIn{
			CountryId: order.Ground, Goal: order.Goal, Taken: status.Progress,
		}}
	case missions.TakeFromIn:
		encoded.Kind = &missionsv1.Mission_TakeFromIn{TakeFromIn: &missionsv1.TakeFromIn{
			CountryId: order.Flag, GroundId: order.Ground, Goal: order.Goal, Taken: status.Progress,
		}}
	case missions.CatchBoxes:
		encoded.Kind = &missionsv1.Mission_CatchBoxes{CatchBoxes: &missionsv1.CatchBoxes{
			Goal: order.Goal, Caught: status.Progress,
		}}
	case missions.AnswerQuizzes:
		encoded.Kind = &missionsv1.Mission_AnswerQuizzes{AnswerQuizzes: &missionsv1.AnswerQuizzes{
			Goal: order.Goal, Answered: status.Progress,
		}}
	case missions.BombIn:
		encoded.Kind = &missionsv1.Mission_BombIn{BombIn: &missionsv1.BombIn{
			CountryId: order.Ground, Goal: order.Goal, Dropped: status.Progress,
		}}
	case missions.ShieldTiles:
		encoded.Kind = &missionsv1.Mission_ShieldTiles{ShieldTiles: &missionsv1.ShieldTiles{
			Shields: order.Shields, Goal: order.Goal, Shielded: status.Progress,
		}}
	case missions.FortifyTiles:
		encoded.Kind = &missionsv1.Mission_FortifyTiles{FortifyTiles: &missionsv1.FortifyTiles{
			Goal: order.Goal, Fortified: status.Progress,
		}}
	default:
		return nil, fmt.Errorf("%w: %T", ErrUnknownKind, order)
	}
	return encoded, nil
}
