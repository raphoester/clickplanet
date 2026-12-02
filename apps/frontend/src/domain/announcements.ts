import {Appearance} from "../backends/clips.ts"
import {FlagMission} from "../backends/missions.ts"
import {PlayerLevel, PlayerTitle} from "../backends/progression.ts"
import {TeaserCard} from "../backends/promo.ts"
import {BattleToCome} from "../backends/turn.ts"
import {Battle, battleKeyOf} from "./battle.ts"
import {teaserKeyOf} from "./battleTeaser.ts"
import {Ask, saleKeyOf} from "./nudges.ts"
import {Reveal, revealKeyOf} from "./roundReveal.ts"
import {Sale} from "./shop.ts"
import {StreakMoment, streakMomentKeyOf} from "./streakMoment.ts"
import {VideoStory} from "./video/story.ts"
import {WorldGrew} from "./worldGrew.ts"

export type Announcement =
    | {kind: "title", title: PlayerTitle}
    // From the level shown before it: a jump unlocks every kind it passed. None for the account's first level.
    | {kind: "level", level: PlayerLevel, from?: number}
    // The streak went up since the page last showed it.
    | {kind: "streak", moment: StreakMoment}
    | {kind: "battle", battle: Battle}
    // A battle's teaser, due by its time rules, or asked for by the player (`asked`): then it plays no entrance.
    | {kind: "teaser", battle: BattleToCome, cards: readonly TeaserCard[], asked?: boolean}
    | {kind: "clip", appearance: Appearance}
    | {kind: "flagMission", mission: FlagMission, country: string}
    // The flag is losing a country: the video that calls for help is offered.
    | {kind: "video", story: VideoStory}
    | {kind: "ask", ask: Ask}
    // The shop's sale, while it runs.
    | {kind: "sale", sale: Sale}
    // The world's switch of board, once per browser.
    | {kind: "worldGrew", grew: WorldGrew}
    | Reveal

export function announcementKeyOf(announcement: Announcement): string {
    switch (announcement.kind) {
        case "title":
            return `title:${announcement.title.id}`
        case "level":
            return `level:${announcement.level.level}`
        case "streak":
            return `streak:${streakMomentKeyOf(announcement.moment)}`
        case "battle":
            return `battle:${battleKeyOf(announcement.battle)}`
        case "teaser":
            return `teaser:${teaserKeyOf(announcement.battle)}`
        case "clip":
            return `clip:${announcement.appearance.postId}`
        case "flagMission":
            return `flagMission:${announcement.mission.id}`
        case "video":
            return `video:${announcement.story.flag}:${announcement.story.country}`
        case "ask":
            return `ask:${announcement.ask}`
        case "sale":
            return `sale:${saleKeyOf(announcement.sale)}`
        case "worldGrew":
            return `worldGrew:${announcement.grew.board}`
        case "round":
        case "over":
        case "points":
        case "players":
        case "results":
            return `${announcement.kind}:${revealKeyOf(announcement)}`
    }
}

export function announced(queue: readonly Announcement[], next: Announcement): readonly Announcement[] {
    const key = announcementKeyOf(next)
    if (queue.some((announcement) => announcementKeyOf(announcement) === key)) return queue
    return [...queue, next]
}

export function closesInEveryTab(announcement: Announcement): boolean {
    return announcement.kind === "title" || announcement.kind === "level" || announcement.kind === "streak"
        || announcement.kind === "flagMission"
}

export function withdrawn(queue: readonly Announcement[], key: string): readonly Announcement[] {
    if (!queue.some((announcement) => announcementKeyOf(announcement) === key)) return queue
    return queue.filter((announcement) => announcementKeyOf(announcement) !== key)
}
