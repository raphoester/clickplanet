import {Mark} from "../../backends/guides.ts"
import {lastSeenOf} from "../../domain/away.ts"
import {parseBonusGuide} from "../../domain/bonusGuide.ts"
import {teasedOf} from "../../domain/battleTeaser.ts"
import {parseShownClips} from "../../domain/clipAppearances.ts"
import {parseSeenMissions} from "../../domain/missions.ts"
import {validKey} from "../../domain/guides.ts"
import {toldMarkOf} from "../../domain/flagSubmissions.ts"

// What a browser kept before the marks were the account's. Each browser hands it to the account once. The streak shown
// is not: it named an account the page may no longer hold, and a moment missed once costs little.
const LEGACY = {
    boardGuide: "clickplanet-board-guide",
    fortify: "clickplanet-fortify-guide",
    bonus: "clickplanet-bonus-guide",
    welcomed: "clickplanet-recruit-welcomed",
    missions: "clickplanet-missions-seen",
    battle: "clickplanet-battle-seen",
    teased: "clickplanet-battle-teased",
    round: "clickplanet-round-seen",
    streak: "clickplanet-streak-shown",
    worldGrew: "clickplanet-world-grew",
    clips: "clickplanet-clips-shown",
    lastSeen: "clickplanet-last-seen",
    videoLoss: "clickplanet-video-loss",
    told: "clickplanet-flag-submissions-told",
    dismissed: "clickplanet-flag-rows-dismissed",
} as const

export const LEGACY_KEYS: readonly string[] = Object.values(LEGACY)

function jsonOf(raw: string | null): unknown {
    if (raw === null) return undefined
    try {
        return JSON.parse(raw)
    } catch {
        return undefined
    }
}

export function legacyMarks(read: (key: string) => string | null, now: number): Mark[] {
    const marks: Mark[] = []
    const add = (guide: Mark["guide"], key: string, at = now) => {
        if (validKey(key)) marks.push({guide, key, at})
    }

    if (read(LEGACY.boardGuide) !== null) add("leaderboard", "points")
    if (read(LEGACY.fortify) === "seen") add("fortify", "seen")
    const bonus = parseBonusGuide(read(LEGACY.bonus))
    for (const kind of bonus.won) add("bonusWon", kind)
    for (const [kind, uses] of Object.entries(bonus.uses)) {
        for (let use = 1; use <= (uses ?? 0); use++) add("bonusUsed", `${kind}:${use}`)
    }
    if (read(LEGACY.welcomed) !== null) add("recruiterWelcome", "welcomed")
    for (const [id, stage] of Object.entries(parseSeenMissions(read(LEGACY.missions)))) add("mission", `${id}:${stage}`)
    const battle = read(LEGACY.battle)
    if (battle !== null) add("battle", battle)
    const teased = teasedOf(read(LEGACY.teased))
    if (teased) add("battleTeaser", teased.key, teased.at)
    const round = read(LEGACY.round)
    if (round !== null) add("round", round)
    const board = read(LEGACY.worldGrew)
    if (board !== null) add("worldGrew", board)
    for (const id of parseShownClips(read(LEGACY.clips))) add("clip", id)
    const seen = lastSeenOf(read(LEGACY.lastSeen))
    if (seen) add("flagPlayed", seen.flag, seen.at)
    const day = read(LEGACY.videoLoss)
    if (day !== null) add("videoLoss", day)
    const told = jsonOf(read(LEGACY.told))
    if (typeof told === "object" && told !== null) {
        for (const [key, state] of Object.entries(told)) {
            if (typeof state === "string") add("flagSubmission", toldMarkOf(key, state))
        }
    }
    const dismissed = jsonOf(read(LEGACY.dismissed))
    if (Array.isArray(dismissed)) {
        for (const key of dismissed) {
            if (typeof key === "string") add("flagRow", key)
        }
    }
    return marks
}
