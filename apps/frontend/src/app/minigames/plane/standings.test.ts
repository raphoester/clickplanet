import {describe, expect, it} from "vitest"
import {shareDigits, tieBreakOf, wholePercents} from "./standings.ts"

describe("wholePercents", () => {
    it("adds up to the whole when every share rounds down", () => {
        expect(wholePercents([3205, 3843, 3843], 10891)).toEqual([30, 35, 35])
        expect(wholePercents([3630, 3631, 3630], 10891)).toEqual([33, 34, 33])
    })

    it("keeps the land's order", () => {
        const shown = wholePercents([339, 340, 321], 1000)
        expect(shown).toEqual([34, 34, 32])
        expect(wholePercents([5001, 4999], 10000)).toEqual([50, 50])
    })

    it("never reads equal land apart", () => {
        expect(wholePercents([1, 1, 1], 3)).toEqual([33, 33, 33])
        expect(wholePercents([3335, 3335, 3330], 10000)).toEqual([33, 33, 33])
    })

    it("leaves out the land nobody holds", () => {
        expect(wholePercents([25, 25], 100)).toEqual([25, 25])
    })
})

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

    it("keeps whole percents for an exact tie", () => {
        expect(shareDigits([300, 300], 1000)).toBe(0)
    })
})
