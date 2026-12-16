package guidemessage

import (
	guidesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
)

var guides = map[guidesv1.Guide]marks.Guide{
	guidesv1.Guide_GUIDE_LEADERBOARD:       marks.Leaderboard,
	guidesv1.Guide_GUIDE_FORTIFY:           marks.Fortify,
	guidesv1.Guide_GUIDE_BONUS_WON:         marks.BonusWon,
	guidesv1.Guide_GUIDE_BONUS_USED:        marks.BonusUsed,
	guidesv1.Guide_GUIDE_RECRUITER_WELCOME: marks.RecruiterWelcome,
	guidesv1.Guide_GUIDE_MISSION:           marks.Mission,
	guidesv1.Guide_GUIDE_BATTLE:            marks.Battle,
	guidesv1.Guide_GUIDE_BATTLE_TEASER:     marks.BattleTeaser,
	guidesv1.Guide_GUIDE_ROUND:             marks.Round,
	guidesv1.Guide_GUIDE_STREAK:            marks.Streak,
	guidesv1.Guide_GUIDE_STREAK_FREEZE:     marks.StreakFreeze,
	guidesv1.Guide_GUIDE_WORLD_GREW:        marks.WorldGrew,
	guidesv1.Guide_GUIDE_CLIP:              marks.Clip,
	guidesv1.Guide_GUIDE_FLAG_PLAYED:       marks.FlagPlayed,
	guidesv1.Guide_GUIDE_VIDEO_LOSS:        marks.VideoLoss,
	guidesv1.Guide_GUIDE_FLAG_SUBMISSION:   marks.FlagSubmission,
	guidesv1.Guide_GUIDE_FLAG_ROW:          marks.FlagRow,
	guidesv1.Guide_GUIDE_CLASH:             marks.Clash,
	guidesv1.Guide_GUIDE_LOOP_CLASH:        marks.LoopClash,
	guidesv1.Guide_GUIDE_FLAG_CLASH:        marks.FlagClash,
}

var messages = func() map[marks.Guide]guidesv1.Guide {
	byGuide := make(map[marks.Guide]guidesv1.Guide, len(guides))
	for message, guide := range guides {
		byGuide[guide] = message
	}
	return byGuide
}()

func GuideOf(message guidesv1.Guide) (marks.Guide, bool) {
	guide, ok := guides[message]
	return guide, ok
}

func MessageOf(guide marks.Guide) (guidesv1.Guide, bool) {
	message, ok := messages[guide]
	return message, ok
}
