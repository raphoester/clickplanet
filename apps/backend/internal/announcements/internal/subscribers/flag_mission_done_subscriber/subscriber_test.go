package flag_mission_done_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers/flag_mission_done_subscriber"
)

var at = time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)

func subscriber(poster *lines.RecordedPoster) flag_mission_done_subscriber.Subscriber {
	return flag_mission_done_subscriber.New(poster)
}

func done(kind any) *flagmissionsv1.FlagMissionDone {
	mission := &flagmissionsv1.FlagMission{Id: "f1", Points: 6, Done: true}
	switch kind := kind.(type) {
	case *flagmissionsv1.TakeIn:
		mission.Kind = &flagmissionsv1.FlagMission_TakeIn{TakeIn: kind}
	case *flagmissionsv1.BreakShields:
		mission.Kind = &flagmissionsv1.FlagMission_BreakShields{BreakShields: kind}
	}
	return &flagmissionsv1.FlagMissionDone{Flag: "fr", Mission: mission, DoneAt: timestamppb.New(at)}
}

func TestAFlagMissionDoneIsAnnouncedInItsFlagsRoomAndTheWorld(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster).Handle(t.Context(), done(&flagmissionsv1.TakeIn{CountryId: "br", Goal: 3_000, Taken: 3_000})))

	kept := poster.Posted()
	require.Len(t, kept, 1)
	assert.Equal(t, lines.KindFlagMission, kept[0].Kind())
	assert.Equal(t, at, kept[0].At())
	assert.Equal(t, "fr", kept[0].FlagRoom())
	assert.JSONEq(t, `{"country":"fr","points":6,"mission":"take_in","ground":"br","goal":3000}`, string(kept[0].Payload()))
}

func TestAShieldMissionNamesTheRival(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster).Handle(t.Context(), done(&flagmissionsv1.BreakShields{CountryId: "de", Goal: 300, Broken: 300})))

	require.Len(t, poster.Posted(), 1)
	assert.JSONEq(t, `{"country":"fr","points":6,"mission":"break_shields","rival":"de","goal":300}`,
		string(poster.Posted()[0].Payload()))
}

func TestAKindTheChatDoesNotKnowIsStillToldAsAMissionDone(t *testing.T) {
	poster := &lines.RecordedPoster{}

	require.NoError(t, subscriber(poster).Handle(t.Context(), done(nil)))

	require.Len(t, poster.Posted(), 1)
	assert.JSONEq(t, `{"country":"fr","points":6}`, string(poster.Posted()[0].Payload()))
}

func TestAMissionToldTwiceIsAnnouncedOnce(t *testing.T) {
	poster := &lines.RecordedPoster{}
	told := done(&flagmissionsv1.TakeIn{CountryId: "br", Goal: 3_000, Taken: 3_000})

	require.NoError(t, subscriber(poster).Handle(t.Context(), told))
	require.NoError(t, subscriber(poster).Handle(t.Context(), told))

	assert.Len(t, poster.Shown(), 1)
}

func TestAMissionWithNoFlagNoIDOrNoTimeIsRefused(t *testing.T) {
	for name, broken := range map[string]func(*flagmissionsv1.FlagMissionDone){
		"no flag": func(event *flagmissionsv1.FlagMissionDone) { event.Flag = "" },
		"no id":   func(event *flagmissionsv1.FlagMissionDone) { event.Mission.Id = "" },
		"no time": func(event *flagmissionsv1.FlagMissionDone) { event.DoneAt = nil },
	} {
		poster := &lines.RecordedPoster{}
		event := done(nil)
		broken(event)

		require.Error(t, subscriber(poster).Handle(t.Context(), event), name)
		assert.Empty(t, poster.Posted(), name)
	}
}
