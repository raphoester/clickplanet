import {describe, expect, it} from "vitest"
import {
    leftOut,
    type Match,
    ordinal,
    type Result,
    ranking,
    showsResult,
    withBlast,
    withGrant,
    withTake,
    yourBombs,
    yoursFirst,
    yourNation,
    youAreOut,
    yourResult,
} from "./match.ts"

function match(): Match {
    return {
        id: "m",
        board: "d100",
        phase: "playing",
        nations: [{index: 0, flag: "fr", capital: 1, tiles: 1, out: false}, {index: 1, flag: "jp", capital: 4, tiles: 1, out: false}],
        seats: [{index: 0, name: "Guest 4821", nation: 0, bot: false, bombs: 0, guest: "guest-4821"}, {index: 1, name: "Bot", nation: 1, bot: true, bombs: 0, guest: ""}],
        seatCount: 2,
        seatsPerNation: 1,
        lengthMs: 600_000,
        bots: "normal", size: "medium",
        stopped: false,
        you: 0,
        owners: Uint8Array.from([1, 0, 0, 2]),
        shields: new Map([[1, 10], [4, 2]]),
        bombRadius: 0.1,
        version: 2,
        owner: false,
        kicked: false,
    }
}

describe("withTake", () => {
    it("paints a neutral tile and counts it", () => {
        const after = withTake(match(), {tile: 2, owner: 1, version: 3, shields: 0})
        expect([...after.owners]).toEqual([1, 1, 0, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 1])
        expect(after.version).toBe(3)
    })

    it("moves an enemy's tile from its count to the taker's", () => {
        const after = withTake({...match(), shields: new Map([[1, 10]])}, {tile: 4, owner: 1, version: 3, shields: 0})
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 0])
    })

    it("strikes a shield and keeps the tile's owner when the take is its own owner", () => {
        const after = withTake(match(), {tile: 4, owner: 2, version: 3, shields: 1})
        expect([...after.owners]).toEqual([1, 0, 0, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([1, 1])
        expect(after.shields.get(4)).toBe(1)
    })

    it("puts out a nation its last tile left", () => {
        const after = withTake(match(), {tile: 4, owner: 1, version: 3, shields: 0})
        expect(after.nations[1].out).toBe(true)
        expect(after.shields.has(4)).toBe(false)
        expect(youAreOut({...after, you: 1})).toBe(true)
        expect(youAreOut(after)).toBe(false)
    })

    it("skips a take it already counts", () => {
        const before = match()
        expect(withTake(before, {tile: 2, owner: 1, version: 2, shields: 0})).toBe(before)
    })
})

describe("withBlast", () => {
    it("blanks the tiles it cleared, strikes the shielded ones and spends the seat's bomb", () => {
        const before = {...match(), owners: Uint8Array.from([1, 1, 2, 2]), seats: match().seats.map((seat) => ({...seat, bombs: 1}))}
        before.nations = [{...before.nations[0], tiles: 2}, {...before.nations[1], tiles: 2}]

        const after = withBlast(before, {tile: 3, seat: 0, version: 3, cleared: [2, 3], struck: [{tile: 4, shields: 1}], bombs: 0})

        expect([...after.owners]).toEqual([1, 0, 0, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([1, 1])
        expect(after.shields.get(4)).toBe(1)
        expect(yourBombs(after)).toBe(0)
        expect(after.version).toBe(3)
    })

    it("skips a blast it already counts", () => {
        const before = match()
        expect(withBlast(before, {tile: 1, seat: 0, version: 2, cleared: [1], struck: [], bombs: 0})).toBe(before)
    })
})

describe("withGrant", () => {
    it("gives each seat its bombs and the next grant's time", () => {
        const next = new Date("2026-12-08T12:05:00Z")
        const after = withGrant(match(), {bombs: [1, 1], nextBombAt: next})
        expect(yourBombs(after)).toBe(1)
        expect(after.nextBombAt).toBe(next)
    })
})

describe("ranking", () => {
    it("puts the most tiles first, and the first seated among equals", () => {
        const nations = [
            {index: 0, flag: "fr", capital: 1, tiles: 3, out: false},
            {index: 1, flag: "jp", capital: 2, tiles: 5, out: false},
            {index: 2, flag: "br", capital: 3, tiles: 3, out: false},
        ]
        expect(ranking(nations).map((n) => n.flag)).toEqual(["jp", "fr", "br"])
    })
})

describe("yourNation", () => {
    it("is the nation of the caller's seat", () => {
        expect(yourNation(match())?.flag).toBe("fr")
    })

    it("is none for a caller with no seat", () => {
        expect(yourNation({...match(), you: undefined})).toBeUndefined()
    })
})

function result(you?: number): Result {
    return {
        reason: "time",
        winner: 0,
        ranking: [{nation: 0, tiles: 3, flag: "fr"}, {nation: 1, tiles: 1, flag: "jp"}],
        seats: [
            {seat: 1, name: "Bot 1", nation: 1, bot: true, taken: 5, nationRank: 1, matchRank: 1},
            {seat: 0, name: "Guest 4821", nation: 0, bot: false, taken: 2, nationRank: 1, matchRank: 2},
        ],
        you,
    }
}

describe("yourResult", () => {
    it("is your seat's line", () => {
        expect(yourResult(result(0))?.matchRank).toBe(2)
        expect(yourResult(result())).toBeUndefined()
    })
})

describe("showsResult", () => {
    const lobby = {...match(), phase: "countdown" as const}

    it("shows over the ended match and over a rematch lobby you have not joined", () => {
        expect(showsResult(result(0), {...match(), phase: "ended"})).toBe(true)
        expect(showsResult(result(0), {...lobby, you: undefined})).toBe(true)
    })

    it("gives way once you sit in the room's next match", () => {
        expect(showsResult(result(0), lobby)).toBe(false)
    })

    it("never shows a match you had no seat in", () => {
        expect(showsResult(result(), {...lobby, you: undefined})).toBe(false)
        expect(showsResult(undefined, lobby)).toBe(false)
    })
})

describe("leftOut", () => {
    const unseated = {...match(), you: undefined}

    it("is a guest with no seat once the match plays", () => {
        expect(leftOut(unseated, undefined)).toBe(true)
        expect(leftOut({...unseated, phase: "ended"}, undefined)).toBe(true)
    })

    it("is not a guest still picking a flag, nor a seated one", () => {
        expect(leftOut({...unseated, phase: "countdown"}, undefined)).toBe(false)
        expect(leftOut(match(), undefined)).toBe(false)
    })

    it("is not a guest whose result shows while the rematch plays without it", () => {
        expect(leftOut(unseated, result(0))).toBe(false)
    })
})

describe("yoursFirst", () => {
    it("puts your seat first, then the others by tiles taken", () => {
        expect(yoursFirst(result(0)).map((seat) => seat.seat)).toEqual([0, 1])
        expect(yoursFirst(result()).map((seat) => seat.seat)).toEqual([1, 0])
    })
})

describe("ordinal", () => {
    it("names a rank", () => {
        expect([1, 2, 3, 4, 11, 12, 13, 21, 22].map(ordinal)).toEqual(["1st", "2nd", "3rd", "4th", "11th", "12th", "13th", "21st", "22nd"])
    })
})
