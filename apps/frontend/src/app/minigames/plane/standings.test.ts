import {describe, expect, it} from "vitest"
import {leaderOf, shareDigits, shownShares, tieBreakOf, wholePercents} from "./standings.ts"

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

    it("keeps one tile apart in a region of more than 10,000 tiles", () => {
        expect(shareDigits([3586, 3586, 3585, 3585], 14342)).toBe(3)
    })

    it("keeps whole percents for an exact tie", () => {
        expect(shareDigits([300, 300], 1000)).toBe(0)
    })
})

describe("shownShares", () => {
    it("shows whole percents that add up when they keep different lands apart", () => {
        expect(shownShares([3205, 3843, 3843], 10891)).toEqual({percents: [30, 35, 35], digits: 0})
    })

    it("gives the bar the end card's decimals when whole percents would tie two different lands", () => {
        const {percents, digits} = shownShares([4999, 5001], 10000)
        expect(digits).toBe(2)
        expect(percents).toEqual([49.99, 50.01])
    })

    it("never shows two different lands alike, whatever their order", () => {
        const held = [3310, 3349, 3341]
        const {percents} = shownShares(held, 10000)
        expect(new Set(percents).size).toBe(3)
        expect(percents[1]).toBeGreaterThan(percents[2])
        expect(percents.reduce((sum, share) => sum + share, 0)).toBeCloseTo(100)
    })
})

describe("leaderOf", () => {
    const pilots = [{accountId: "a", team: 0}, {accountId: "b", team: 0}, {accountId: "c", team: 1}, {accountId: "d", team: 2}]

    it("follows a pilot of the country holding the most land", () => {
        expect(leaderOf({teams: ["fr", "de", "it"], owners: [0, 2, 2, 1, 3, 2], pilots})).toBe(2)
        expect(leaderOf({teams: ["fr", "de", "it"], owners: [3, 3, 1], pilots})).toBe(3)
    })

    it("follows the first country in the server's order when the land is even", () => {
        expect(leaderOf({teams: ["fr", "de", "it"], owners: [2, 1, 0], pilots})).toBe(0)
        expect(leaderOf({teams: ["fr", "de", "it"], owners: [], pilots})).toBe(0)
    })
})
