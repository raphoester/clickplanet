package flag_mission_done_subscriber_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/subscribers/flag_mission_done_subscriber"
)

type scoring struct {
	asked []flagmissions.Grant
	err   error
}

func (s *scoring) Grant(_ context.Context, grant flagmissions.Grant) error {
	s.asked = append(s.asked, grant)
	return s.err
}

var (
	at      = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	france  = flagmissions.MissionID{15: 1}
	germany = flagmissions.MissionID{15: 2}
)

func done(mission flagmissions.MissionID, flag string) *flagmissionsv1.FlagMissionDone {
	return &flagmissionsv1.FlagMissionDone{
		Flag: flag, Mission: &flagmissionsv1.FlagMission{Id: mission.String(), Points: 6, Done: true}, DoneAt: timestamppb.New(at),
	}
}

func TestAMissionToldTwiceAsksForItsFlagsPointsTwiceUnderItsID(t *testing.T) {
	asked := &scoring{}
	subscriber := flag_mission_done_subscriber.New(asked)

	require.NoError(t, subscriber.Handle(t.Context(), done(france, "fr")))
	require.NoError(t, subscriber.Handle(t.Context(), done(france, "fr")))

	grant := flagmissions.Grant{Mission: france, Flag: "fr", Points: 6, At: at}
	assert.Equal(t, []flagmissions.Grant{grant, grant}, asked.asked, "scoring keeps one grant per id")
}

func TestMissionsToldInTheOtherOrderAskForTheSameGrants(t *testing.T) {
	inOrder, reversed := &scoring{}, &scoring{}

	require.NoError(t, flag_mission_done_subscriber.New(inOrder).Handle(t.Context(), done(france, "fr")))
	require.NoError(t, flag_mission_done_subscriber.New(inOrder).Handle(t.Context(), done(germany, "de")))
	require.NoError(t, flag_mission_done_subscriber.New(reversed).Handle(t.Context(), done(germany, "de")))
	require.NoError(t, flag_mission_done_subscriber.New(reversed).Handle(t.Context(), done(france, "fr")))

	assert.ElementsMatch(t, inOrder.asked, reversed.asked)
}

func TestARefusalForGoodIsAcked(t *testing.T) {
	refused := &scoring{err: fmt.Errorf("%w: no country", flagmissions.ErrRefused)}

	require.NoError(t, flag_mission_done_subscriber.New(refused).Handle(t.Context(), done(france, "")))
}

func TestNoAnswerIsTriedAgain(t *testing.T) {
	down := errors.New("scoring is down")

	require.ErrorIs(t, flag_mission_done_subscriber.New(&scoring{err: down}).Handle(t.Context(), done(france, "fr")), down)
}

func TestAMissionDoneWithNoIDOrNoTimeAsksForNothing(t *testing.T) {
	noID, noTime := done(france, "fr"), done(france, "fr")
	noID.Mission.Id = ""
	noTime.DoneAt = nil
	asked := &scoring{}

	require.ErrorIs(t, flag_mission_done_subscriber.New(asked).Handle(t.Context(), noID), flag_mission_done_subscriber.ErrInvalidMission)
	require.ErrorIs(t, flag_mission_done_subscriber.New(asked).Handle(t.Context(), noTime), flag_mission_done_subscriber.ErrNoTime)
	assert.Empty(t, asked.asked)
}
