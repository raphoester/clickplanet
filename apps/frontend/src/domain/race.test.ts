import {describe, expect, it} from "vitest"
import {Race, Round, RoundStanding, Score} from "../backends/standings.ts"
import {Countries} from "./countries.ts"
import {LeaderboardEntry} from "./leaderboard.ts"
import {CountryLine, countryLines, raceOf, scoringNow, shownOrder} from "./race.ts"

const today = (rank: number, countryCode: string, points: number): RoundStanding => ({rank, countryCode, share: 0.1, points})
const score = (rank: number, countryCode: string, points: number, roundsWon = 0): Score => ({rank, countryCode, points, roundsWon})
const open = (roundId: string, standings: RoundStanding[], times = 1): Round =>
    ({roundId, times, startedAt: 0, endedAt: 0, standings, takes: [], players: [], before: [], after: [], start: []})
const race = (number: number, standings: RoundStanding[], scores: Score[]): Race =>
    ({today: open(`season-0/day-${number}`, standings), scores})
const held = (code: string, tiles: number): LeaderboardEntry => ({country: Countries.get(code)!, tiles})
const tiles = (countryCode: string, count: number) => ({countryCode, tiles: count})
// Scoring's keys for a place: the sum of the two ranks, then the rank on the round's own figure.
const keysOf = (line: CountryLine): [number, number] => {
    const ranks = line.ranks!
    const own = "gain" in ranks ? ranks.gain : ranks.taken
    return [ranks.tiles + own, own]
}
const bySum = (lines: CountryLine[]) => [...lines].sort((a, b) => keysOf(a)[0] - keysOf(b)[0] || keysOf(a)[1] - keysOf(b)[1])
const shown = (lines: ReturnType<typeof countryLines>) =>
    lines.map((line) => `${line.country.code} ${line.tiles} ${line.points}+${line.today}`)

const MAP = [held("de", 900), held("fr", 700), held("es", 300), held("bg", 50)]
const RACE = race(5, [today(1, "de", 25), today(2, "fr", 18), today(3, "es", 15)], [score(1, "fr", 43, 1), score(2, "it", 30, 1)])

describe("shownOrder", () => {
    it("is the order picked while a race is on, and the points when none was picked", () => {
        expect(shownOrder(RACE, "tiles")).toBe("tiles")
        expect(shownOrder(RACE, "gain")).toBe("gain")
        expect(shownOrder(RACE, undefined)).toBe("points")
    })

    it("is the tiles with no race, whatever was picked", () => {
        expect(shownOrder(undefined, "points")).toBe("tiles")
        expect(shownOrder(undefined, "gain")).toBe("tiles")
    })

    it("is the points for the gain, the takes and today while no round runs", () => {
        expect(shownOrder({scores: []}, "gain")).toBe("points")
        expect(shownOrder({scores: []}, "taken")).toBe("points")
        expect(shownOrder({scores: []}, "today")).toBe("points")
        expect(shownOrder(RACE, "today")).toBe("today")
    })

    it("is the round's own column: a battle's takes for the gain, a day's gain for the takes", () => {
        const battle: Race = {...RACE, battle: open("entry-1", [], 3)}

        expect(shownOrder(battle, "gain")).toBe("taken")
        expect(shownOrder(battle, "taken")).toBe("taken")
        expect(shownOrder(RACE, "taken")).toBe("gain")
    })
})

describe("countryLines", () => {
    it("keeps the map's order by tiles, with each country's points beside its tiles", () => {
        expect(shown(countryLines(MAP, RACE, "tiles"))).toEqual([
            "de 900 0+25",
            "fr 700 43+18",
            "es 300 0+15",
            "bg 50 0+0",
        ])
    })

    it("orders by the points won on the days that ended", () => {
        expect(shown(countryLines(MAP, RACE, "points"))).toEqual([
            "fr 700 43+18",
            "it 0 30+0",
            "de 900 0+25",
            "es 300 0+15",
            "bg 50 0+0",
        ])
    })

    it("lists a country that holds no ground by points for the points it has", () => {
        expect(shown(countryLines([], race(1, [], [score(1, "it", 30)]), "points"))).toEqual(["it 0 30+0"])
        expect(countryLines([], race(1, [], [score(1, "it", 30)]), "tiles")).toEqual([])
    })

    it("orders the countries level on points by their tiles, not by what they score today", () => {
        const day = race(1, [today(9, "es", 2), today(10, "it", 1)], [])

        expect(shown(countryLines([held("es", 3_817), held("it", 4_867)], day, "points"))).toEqual([
            "it 4867 0+1",
            "es 3817 0+2",
        ])
    })

    it("orders by the tiles gained since the round opened, then by the tiles held", () => {
        const day: Race = {...RACE, today: {...RACE.today!, start: [held("de", 950), held("fr", 600), held("bg", 50)]
            .map((entry) => ({countryCode: entry.country.code, tiles: entry.tiles}))}}

        expect(countryLines(MAP, day, "gain").map((line) => `${line.country.code} ${line.gain}`)).toEqual([
            "es 300",
            "fr 100",
            "bg 0",
            "it 0",
            "de -50",
        ])
    })

    it("keeps transferred tiles on the map and excludes them from both flags' gains and gain ranks", () => {
        const map = [held("se", 49_998), held("pl", 1_100), held("fr", 1_000)]
        const day: Race = {
            scores: [],
            today: {
                ...open("season-0/day-21", [today(1, "pl", 25), today(2, "se", 18), today(3, "fr", 15)]),
                start: [tiles("pl", 51_000), tiles("fr", 997)],
                netTransfers: new Map([["se", 50_000], ["pl", -50_000]]),
            },
        }

        const lines = countryLines(map, day, "gain")
        expect(lines.map(({country, tiles, gain, ranks}) => [country.code, tiles, gain, ranks])).toEqual([
            ["pl", 1_100, 100, {tiles: 2, gain: 1}],
            ["fr", 1_000, 3, {tiles: 3, gain: 2}],
            ["se", 49_998, -2, {tiles: 1, gain: 3}],
        ])
        expect(shown(countryLines(map, day, "today"))).toEqual(["pl 1100 0+25", "se 49998 0+18", "fr 1000 0+15"])
    })

    it("reads no race as no points", () => {
        expect(shown(countryLines(MAP, undefined, "points"))).toEqual(["de 900 0+0", "fr 700 0+0", "es 300 0+0", "bg 50 0+0"])
    })

    // Day 11 of season 1, as the board showed it: Bulgaria 7th on its tiles and 3rd on its gain won the day.
    const DAY_11: [code: string, tiles: number, gain: number][] = [
        ["br", 57_249, 61], ["ie", 53_790, -1_902], ["se", 33_402, -612], ["pw", 27_252, 524], ["fr", 25_327, -1_222],
        ["de", 18_807, -8_075], ["bg", 8_741, 2_593], ["at", 5_950, 769], ["hu", 5_747, 645], ["pl", 5_412, 2_009],
        ["ro", 4_599, 2_809], ["co", 3_049, -434], ["is", 3_010, 3_010], ["id", 2_465, 349], ["va", 2_160, -48],
        ["in", 1_433, 365], ["nl", 1_089, -346], ["ru", 367, 55], ["cy", 278, 38], ["ps", 122, -160], ["bt", 100, 79],
        ["gb", 41, -359], ["us", 31, 31], ["ca", 18, -2], ["pr", 14, 14], ["it", 9, -87], ["tr", 9, -5],
    ]
    const DAY_11_PLACES = ["bg", "pw", "br", "ro", "at", "is", "pl", "hu", "id", "in"]
    const day11: Race = {
        scores: [],
        today: {
            ...open("season-1/day-11", DAY_11_PLACES.map((code, i) => today(i + 1, code, [25, 18, 15, 12, 10, 8, 6, 4, 2, 1][i]))),
            start: DAY_11.map(([countryCode, tiles, gain]) => ({countryCode, tiles: tiles - gain})),
        },
    }
    const day11Map = DAY_11.map(([code, tiles]) => held(code, tiles))

    it("ranks each country on its tiles and on its gain, among the countries that hold ground", () => {
        const ranks = new Map(countryLines(day11Map, day11, "tiles").map((line) => [line.country.code, line.ranks]))

        expect(ranks.get("bg")).toEqual({tiles: 7, gain: 3})
        expect(ranks.get("pw")).toEqual({tiles: 4, gain: 7})
        expect(ranks.get("br")).toEqual({tiles: 1, gain: 11})
        expect(ranks.get("fr")).toEqual({tiles: 5, gain: 25})
        expect(ranks.get("it")).toEqual({tiles: 26, gain: 19})
        expect(ranks.get("tr")).toEqual({tiles: 26, gain: 17})
    })

    it("orders by the day's places, which the sum of the two ranks makes, the gain's rank breaking a tie", () => {
        const lines = countryLines(day11Map, day11, "today")

        expect(lines.slice(0, 10).map((line) => `${line.country.code} +${line.today}`)).toEqual([
            "bg +25", "pw +18", "br +15", "ro +12", "at +10", "is +8", "pl +6", "hu +4", "id +2", "in +1",
        ])
        expect(bySum(lines).slice(0, 10).map((line) => line.country.code)).toEqual(DAY_11_PLACES)
    })

    it("lists the countries the round did not place after the others, by their tiles", () => {
        expect(countryLines(day11Map, day11, "today").slice(10, 13).map((line) => line.country.code)).toEqual(["ie", "se", "fr"])
    })

    it("has no ranks while no round runs", () => {
        expect(countryLines(MAP, {scores: []}, "points").map((line) => line.ranks)).toEqual([undefined, undefined, undefined, undefined])
    })

    // A battle at ×3: Germany lost 3,000 tiles since it began and still comes 2nd, on the most tiles held and the 2nd
    // most taken. Italy was knocked out after it fought; Bulgaria held its ground and never fought.
    const BATTLE_MAP = [held("de", 9_000), held("fr", 7_000), held("es", 3_000), held("bg", 500)]
    const BATTLE_PLACES = ["fr", "de", "es", "it"]
    const battle: Race = {
        scores: [],
        today: open("season-1/day-20", [today(1, "bg", 25)]),
        battle: {
            ...open("entry-7", BATTLE_PLACES.map((code, i) => today(i + 1, code, [75, 54, 45, 36][i])), 3),
            takes: [tiles("fr", 4_000), tiles("de", 3_000), tiles("es", 2_000), tiles("it", 800)],
            start: [tiles("de", 12_000), tiles("fr", 5_000), tiles("es", 1_000), tiles("it", 2_000), tiles("bg", 500)],
        },
    }

    it("shows the tiles each country took in the running battle, and no gain", () => {
        const lines = countryLines(BATTLE_MAP, battle, "taken")

        expect(lines.map((line) => `${line.country.code} ${line.taken}`)).toEqual(["fr 4000", "de 3000", "es 2000", "it 800", "bg 0"])
        expect(lines.map((line) => line.gain)).toEqual([undefined, undefined, undefined, undefined, undefined])
    })

    it("shows no takes while a day runs", () => {
        expect(countryLines(MAP, RACE, "points").map((line) => line.taken)).toEqual([undefined, undefined, undefined, undefined, undefined])
    })

    it("ranks the countries that took tiles in a battle on their tiles and their takes, one knocked out too", () => {
        const ranks = new Map(countryLines(BATTLE_MAP, battle, "today").map((line) => [line.country.code, line.ranks]))

        expect(ranks.get("de")).toEqual({tiles: 1, taken: 2})
        expect(ranks.get("fr")).toEqual({tiles: 2, taken: 1})
        expect(ranks.get("es")).toEqual({tiles: 3, taken: 3})
        expect(ranks.get("it")).toEqual({tiles: 4, taken: 4})
        expect(ranks.get("bg")).toBeUndefined()
    })

    it("orders a battle by its places, which the sum of the two ranks makes, the takes' rank breaking a tie", () => {
        const lines = countryLines(BATTLE_MAP, battle, "today")

        expect(lines.map((line) => `${line.country.code} +${line.today}`)).toEqual(["fr +75", "de +54", "es +45", "it +36", "bg +0"])
        expect(bySum(lines.filter((line) => line.ranks)).map((line) => line.country.code)).toEqual(BATTLE_PLACES)
    })
})

describe("raceOf", () => {
    const day = open("season-0/day-5", [today(1, "de", 25)])
    const battle = open("entry-1", [today(1, "fr", 75)], 3)
    const rounds = new Map([[day.roundId, day], [battle.roundId, battle]])

    it("is today's round and the running battle's, as scoring sends them", () => {
        expect(raceOf([], rounds, "season-0/day-5", "entry-1")).toEqual({today: day, battle, scores: []})
        expect(raceOf([], rounds, "season-0/day-5", undefined)).toEqual({today: day, battle: undefined, scores: []})
    })

    it("drops a round once scored, and is nothing until the book's scores arrived", () => {
        const scored = new Map([[day.roundId, {...day, endedAt: 1}]])
        expect(raceOf([], scored, "season-0/day-5", undefined)?.today).toBeUndefined()
        expect(raceOf(undefined, rounds, "season-0/day-5", "entry-1")).toBeUndefined()
    })
})

describe("scoringNow", () => {
    it("is the running battle's round, else today's", () => {
        const day = open("season-0/day-5", [])
        const battle = open("entry-1", [], 3)
        expect(scoringNow({today: day, battle, scores: []})).toBe(battle)
        expect(scoringNow({today: day, scores: []})).toBe(day)
        expect(scoringNow(undefined)).toBeUndefined()
    })
})
