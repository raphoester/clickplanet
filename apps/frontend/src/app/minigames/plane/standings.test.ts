import {describe, expect, it} from "vitest"
import {shareDigits, tieBreakOf} from "./standings.ts"

describe("tieBreakOf", () => {
    it("says nothing when the land differs", () => {
        expect(tieBreakOf({country: "br", tiles: 31, kills: 0, deaths: 3}, {country: "fr", tiles: 30, kills: 5, deaths: 0})).toBeUndefined()
    })

    it("names kills, then fewer planes lost, then the lot", () => {
        expect(tieBreakOf({country: "br", tiles: 30, kills: 2, deaths: 3}, {country: "fr", tiles: 30, kills: 1, deaths: 0})).toBe("kills")
        expect(tieBreakOf({country: "br", tiles: 30, kills: 1, deaths: 0}, {country: "fr", tiles: 30, kills: 1, deaths: 2})).toBe("deaths")
        expect(tieBreakOf({country: "br", tiles: 30, kills: 1, deaths: 1}, {country: "fr", tiles: 30, kills: 1, deaths: 1})).toBe("lot")
    })
})

describe("shareDigits", () => {
    it("shows whole percents when they keep the countries apart", () => {
        expect(shareDigits([60, 30, 10], 100)).toBe(0)
    })

    it("adds decimals when two different shares round the same", () => {
        expect(shareDigits([301, 300], 1000)).toBe(1)
        expect(shareDigits([3001, 3000], 10000)).toBe(2)
    })

    it("keeps one tile apart in a region of more than 10,000 tiles", () => {
        expect(shareDigits([3586, 3586, 3585, 3585], 14342)).toBe(3)
    })

    it("keeps whole percents for an exact tie", () => {
        expect(shareDigits([300, 300], 1000)).toBe(0)
    })
})
