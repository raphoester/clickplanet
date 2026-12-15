import {PlayerTitle, TitleTrack} from "../../backends/progression.ts"
import {Key} from "../../i18n/translator.ts"
import {Values} from "../../i18n/translator.ts"
import {t, translator} from "../../i18n/page.ts"

export type Metal = "bronze" | "silver" | "gold" | "platinum" | "max" | "holo" | "pumpkin"

// Each season's ten titles, whatever its number: season_<n>_<kind>, as the server names them.
const SEASON_KINDS = [
    "gold", "silver", "bronze", "top_1", "top_2", "top_3", "battle_top_1", "battle_top_2", "battle_top_3", "veteran",
] as const

export type SeasonKind = typeof SEASON_KINDS[number]

const SEASON_TITLE = new RegExp(`^season_(0|[1-9][0-9]*)_(${SEASON_KINDS.join("|")})$`)

const SEASON_METALS: Record<SeasonKind, Metal> = {
    gold: "gold",
    silver: "silver",
    bronze: "bronze",
    top_1: "gold",
    top_2: "silver",
    top_3: "bronze",
    battle_top_1: "gold",
    battle_top_2: "silver",
    battle_top_3: "bronze",
    veteran: "platinum",
}

export const METALS: Record<Metal, string> = {
    bronze: "var(--bronze)",
    silver: "var(--silver)",
    gold: "var(--title-gold)",
    platinum: "var(--platinum)",
    max: "var(--title-max)",
    holo: "color-mix(in srgb, var(--holo-1) 50%, var(--holo-2))",
    pumpkin: "var(--pumpkin)",
}

const TITLE_METALS: Partial<Record<string, Metal>> = {
    og: "holo",
    halloween_2026: "pumpkin",
    settler: "bronze",
    raider: "silver",
    warlord: "gold",
    conqueror: "platinum",
    warmaster: "max",
    loyal: "bronze",
    devoted: "gold",
    unbroken: "max",
    talker: "bronze",
    chatterbox: "silver",
    socialite: "gold",
    icon: "max",
    guard: "bronze",
    defender: "silver",
    protector: "gold",
    warden: "max",
    bomber: "bronze",
    blaster: "silver",
    wrecker: "gold",
    destroyer: "max",
    looter: "bronze",
    hunter: "silver",
    pirate: "gold",
    captain: "max",
    student: "bronze",
    expert: "silver",
    professor: "gold",
    genius: "max",
    rookie: "bronze",
    agent: "silver",
    operative: "gold",
    spymaster: "max",
    fisherman: "bronze",
    fish_killer: "silver",
    fish_terminator: "gold",
    sushi_boss: "max",
}

const PICTURES = import.meta.glob<string>("./art/*.svg", {eager: true, query: "?url", import: "default"})

const PINS = import.meta.glob<string>("./art/small/*.svg", {eager: true, query: "?url", import: "default"})
const UNKNOWN = "unknown"

// Chat and the roster use small plates. The three-step Devotion track reaches gold at rank two.
function pinOf(title: PlayerTitle): string | undefined {
    const metal = TITLE_METALS[title.id]
    if (!metal) return undefined
    const key = metal === "max" ? title.id : `${metal}-${title.rank?.number}`
    return PINS[`./art/small/${key}.svg`]
}

export function pictureOf(title: PlayerTitle, size?: number): {url: string, known: boolean} {
    const kind = seasonKindOf(title)
    const pin = size !== undefined && size <= 24 ? pinOf(title) : undefined
    const url = pin ?? PICTURES[`./art/${kind ? `season_${kind}` : title.id}.svg`]
    return title.id !== UNKNOWN && url ? {url, known: true} : {url: PICTURES[`./art/${UNKNOWN}.svg`], known: false}
}

export function metalOf(title: PlayerTitle): Metal {
    const kind = seasonKindOf(title)
    return kind ? SEASON_METALS[kind] : TITLE_METALS[title.id] ?? "silver"
}

export function seasonOf(title: PlayerTitle): string | undefined {
    return SEASON_TITLE.exec(title.id)?.[1]
}

export function seasonKindOf(title: PlayerTitle): SeasonKind | undefined {
    return SEASON_TITLE.exec(title.id)?.[2] as SeasonKind | undefined
}

export function colorOf(title: PlayerTitle): string {
    return METALS[metalOf(title)]
}

export const OG = "og"

export function rankLine(title: PlayerTitle): string | undefined {
    return title.rank && t("title.rank", {rank: title.rank.number, count: title.rank.count, track: title.rank.trackName})
}

export function filledOf(track: TitleTrack): number {
    const steps = track.steps
    if (steps.length < 2) return steps.length === 1 && steps[0].earned ? 1 : 0

    const next = steps.findIndex((step) => !step.earned)
    const reached = (next === -1 ? steps.length : next) - 1
    if (reached < 0) return 0
    if (reached >= steps.length - 1) return 1

    const from = steps[reached].threshold
    const to = steps[reached + 1].threshold
    const within = Math.min(1, Math.max(0, (track.progress - from) / (to - from)))
    return (reached + within) / (steps.length - 1)
}

type TrackLines = {step: Key, left: Key, inWords?: true}

const TRACK_LINES: Partial<Record<string, TrackLines>> = {
    conquest: {step: "title.tiles", left: "title.tilesTo"},
    devotion: {step: "title.daysInARow", left: "title.dayMoreTo"},
    chatter: {step: "title.messages", left: "title.messagesTo"},
    defense: {step: "title.fortifiedTiles", left: "title.fortifiedTilesTo"},
    bombs: {step: "title.bombs", left: "title.bombsTo"},
    loot: {step: "title.boxes", left: "title.boxesTo"},
    quiz: {step: "title.rightAnswers", left: "title.rightAnswersTo"},
    missions: {step: "title.missions", left: "title.missionsTo"},
    fish: {step: "title.fish", left: "title.fishTo", inWords: true},
}

const IN_WORDS: Intl.NumberFormatOptions = {notation: "compact", compactDisplay: "long"}

function amountOf(lines: TrackLines | undefined, n: number): Values {
    return lines?.inWords ? {amount: translator().number(n, IN_WORDS)} : {count: n}
}

export function stepLabel(trackId: string, threshold: number): string {
    const lines = TRACK_LINES[trackId]
    return lines ? t(lines.step, amountOf(lines, threshold)) : translator().number(threshold)
}

export function leftLabel(trackId: string, remaining: number, next: string, progress: number): string {
    const lines = TRACK_LINES[trackId]
    return t(lines?.left ?? "title.countTo", {...amountOf(lines, remaining), next, day: progress})
}
