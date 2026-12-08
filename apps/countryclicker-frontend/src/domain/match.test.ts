import {describe, expect, it} from "vitest"
import {type Match, ranking, withResult, withTake, yourNation} from "./match.ts"

function match(): Match {
    return {
        id: "m",
        board: "small",
        phase: "playing",
        nations: [{index: 0, flag: "fr", capital: 1, tiles: 1}, {index: 1, flag: "jp", capital: 4, tiles: 1}],
        seats: [{index: 0, name: "Guest 4821", nation: 0, bot: false}, {index: 1, name: "Bot", nation: 1, bot: true}],
        seatCount: 2,
        seatsPerNation: 1,
        you: 0,
        owners: Uint8Array.from([1, 0, 0, 2]),
        version: 2,
    }
}

describe("withTake", () => {
    it("paints a neutral tile and counts it", () => {
        const after = withTake(match(), {tile: 2, owner: 1, version: 3})
        expect([...after.owners]).toEqual([1, 1, 0, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 1])
        expect(after.version).toBe(3)
    })

    it("moves an enemy's tile from its count to the taker's", () => {
        const after = withTake(match(), {tile: 4, owner: 1, version: 3})
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 0])
    })

    it("skips a take it already counts", () => {
        const before = match()
        expect(withTake(before, {tile: 2, owner: 1, version: 2})).toBe(before)
    })
})

describe("ranking", () => {
    it("puts the most tiles first, and the first seated among equals", () => {
        const nations = [{index: 0, flag: "fr", capital: 1, tiles: 3}, {index: 1, flag: "jp", capital: 2, tiles: 5}, {index: 2, flag: "br", capital: 3, tiles: 3}]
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

describe("withResult", () => {
    it("ends the match", () => {
        const ended = withResult(match(), {winner: 1, ranking: [], yourTiles: 1})
        expect(ended.phase).toBe("ended")
        expect(ended.result?.winner).toBe(1)
    })
})
