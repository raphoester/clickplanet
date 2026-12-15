import {Race, Round, Score} from "../backends/standings.ts"
import {Country} from "./countries.ts"
import {LeaderboardEntry} from "./leaderboard.ts"

export type CountryOrder = "points" | "tiles" | "gain" | "taken" | "today"

export type CountryLine = {
    country: Country
    tiles: number
    points: number
    today: number
    // The tiles gained since today's round opened, excluding transfers. Only shown during a day.
    gain: number | undefined
    // The tiles its players took since the running battle began; none while no battle runs.
    taken: number | undefined
    // Its place in the round that scores now at the round's last read; none for a country the round did not place.
    place: number | undefined
    // Its ranks on the two figures that round adds; none while no round runs, or for a country it does not rank.
    ranks: Ranks | undefined
}

// A day ranks the countries that hold ground on their tiles and their gain; a battle ranks the countries whose players
// took tiles in it on their tiles and those takes.
export type Ranks = {tiles: number, gain: number} | {tiles: number, taken: number}

export function shownOrder(race: Race | undefined, picked: CountryOrder = "points"): CountryOrder {
    if (!race) return "tiles"
    if ((picked === "gain" || picked === "taken" || picked === "today") && !scoringNow(race)) return "points"
    // The round's own column: a day's Gained, a battle's Taken.
    if (picked === "gain" && race.battle) return "taken"
    if (picked === "taken" && !race.battle) return "gain"
    return picked
}

export function countryLines(
    leaderboard: readonly LeaderboardEntry[],
    race: Race | undefined,
    order: CountryOrder,
): CountryLine[] {
    const now = scoringNow(race)
    const battle = race?.battle
    const today = new Map(now?.standings.map((standing) => [standing.countryCode, standing]))
    const start = new Map(now?.start.map((held) => [held.countryCode, held.tiles]))
    const takes = new Map(battle?.takes.map((took) => [took.countryCode, took.tiles]))
    const points = new Map(race?.scores.map((score) => [score.countryCode, score.points]))
    const gainOf = ({country: {code}, tiles}: LeaderboardEntry) =>
        tiles - (start.get(code) ?? 0) - (now?.netTransfers?.get(code) ?? 0)
    const ranksOf = battle ? fightersRanks(leaderboard, takes) : holdersRanks(leaderboard, gainOf)
    const line = (entry: LeaderboardEntry): CountryLine => {
        const unranked = {
            ...entry,
            points: points.get(entry.country.code) ?? 0,
            today: today.get(entry.country.code)?.points ?? 0,
            gain: now && !battle ? gainOf(entry) : undefined,
            taken: battle ? takes.get(entry.country.code) ?? 0 : undefined,
            place: today.get(entry.country.code)?.rank,
        }
        return {...unranked, ranks: ranksOf(unranked)}
    }

    const lines = leaderboard.map(line)
    if (order === "tiles") return lines

    const held = new Set(leaderboard.map((entry) => entry.country.code))
    for (const code of new Set([...points.keys(), ...today.keys()])) {
        if (!held.has(code)) lines.push(line({country: {code}, tiles: 0}))
    }
    return lines
        .filter((l) => l.tiles > 0 || l.points + l.today > 0)
        .sort((a, b) => ahead(a, b, order) || b.tiles - a.tiles || a.country.code.localeCompare(b.country.code))
}

function ahead(a: CountryLine, b: CountryLine, order: "points" | "gain" | "taken" | "today"): number {
    switch (order) {
        case "points":
            return b.points - a.points
        case "gain":
            return (b.gain ?? 0) - (a.gain ?? 0)
        case "taken":
            return (b.taken ?? 0) - (a.taken ?? 0)
        case "today":
            return (a.place ?? UNPLACED) - (b.place ?? UNPLACED)
    }
}

const UNPLACED = Number.MAX_SAFE_INTEGER

type Unranked = Omit<CountryLine, "ranks">

// As scoring ranks a day: among the countries that hold ground, the most first, a tie sharing its rank (1, 1, 3).
function holdersRanks(
    leaderboard: readonly LeaderboardEntry[],
    gainOf: (entry: LeaderboardEntry) => number,
): (line: Unranked) => Ranks | undefined {
    const holding = leaderboard.filter((entry) => entry.tiles > 0)
    const tilesRank = rankAmong(holding.map((entry) => entry.tiles))
    const gainRank = rankAmong(holding.map(gainOf))
    return (line) => line.tiles > 0 && line.gain !== undefined
        ? {tiles: tilesRank(line.tiles), gain: gainRank(line.gain)}
        : undefined
}

// As scoring ranks a battle: among the countries whose players took tiles in it, one knocked out with no tile left
// too, on the tiles each holds and on the tiles it took.
function fightersRanks(
    leaderboard: readonly LeaderboardEntry[],
    takes: ReadonlyMap<string, number>,
): (line: Unranked) => Ranks | undefined {
    const held = new Map(leaderboard.map((entry) => [entry.country.code, entry.tiles]))
    const fighters = [...takes].filter(([, taken]) => taken > 0)
    const tilesRank = rankAmong(fighters.map(([code]) => held.get(code) ?? 0))
    const takenRank = rankAmong(fighters.map(([, taken]) => taken))
    return (line) => line.taken !== undefined && line.taken > 0
        ? {tiles: tilesRank(line.tiles), taken: takenRank(line.taken)}
        : undefined
}

function rankAmong(values: number[]): (value: number) => number {
    const sorted = [...values].sort((a, b) => b - a)
    return (value) => sorted.indexOf(value) + 1
}

// What the board's column scores now: the running battle's round, else today's.
export function scoringNow(race: Race | undefined): Round | undefined {
    return race?.battle ?? race?.today
}

// The rounds still open among those asked for; none until the book's scores arrived.
export function raceOf(
    scores: Score[] | undefined,
    rounds: ReadonlyMap<string, Round>,
    todayRoundId: string | undefined,
    battleRoundId: string | undefined,
): Race | undefined {
    if (!scores) return undefined
    const open = (roundId: string | undefined) => {
        const round = roundId ? rounds.get(roundId) : undefined
        return round && round.endedAt === 0 ? round : undefined
    }
    return {today: open(todayRoundId), battle: open(battleRoundId), scores}
}
