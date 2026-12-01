import {describe, expect, it} from "vitest"
import {streakKept, streakMomentKeyOf, streakMomentOf, streakShownOf} from "./streakMoment.ts"

const ana = "0d6a2f4e-1111-4c3b-9a55-6b0f1c2d3e4f"
const bo = "7e1c9b2a-2222-4d8e-8f10-1a2b3c4d5e6f"

describe("streakMomentOf", () => {
    it("plays the streak going up since the page showed it", () => {
        expect(streakMomentOf({accountId: ana, streak: 4}, ana, 5)).toEqual({kind: "extended", accountId: ana, from: 4, to: 5})
    })

    it("counts from the streak shown when the account played days elsewhere", () => {
        expect(streakMomentOf({accountId: ana, streak: 3}, ana, 7)).toEqual({kind: "extended", accountId: ana, from: 3, to: 7})
        expect(streakMomentOf({accountId: ana, streak: 0}, ana, 2)).toEqual({kind: "extended", accountId: ana, from: 0, to: 2})
    })

    it("plays nothing on a first visit, nor for an account the page never showed", () => {
        expect(streakMomentOf(undefined, ana, 5)).toBeUndefined()
        expect(streakMomentOf({accountId: bo, streak: 4}, ana, 5)).toBeUndefined()
    })

    it("plays nothing for the same streak, a broken one or one started again", () => {
        expect(streakMomentOf({accountId: ana, streak: 5}, ana, 5)).toBeUndefined()
        expect(streakMomentOf({accountId: ana, streak: 5}, ana, 0)).toBeUndefined()
        expect(streakMomentOf({accountId: ana, streak: 5}, ana, 1)).toBeUndefined()
        expect(streakMomentOf({accountId: ana, streak: 0}, ana, 1)).toBeUndefined()
        expect(streakMomentOf({accountId: ana, streak: 9}, ana, 2)).toBeUndefined()
    })
})

describe("streakKept", () => {
    it("keeps the streak read on a first visit, for another account, and when it went down", () => {
        expect(streakKept(undefined, ana, 5)).toEqual({accountId: ana, streak: 5})
        expect(streakKept({accountId: bo, streak: 9}, ana, 5)).toEqual({accountId: ana, streak: 5})
        expect(streakKept({accountId: ana, streak: 9}, ana, 0)).toEqual({accountId: ana, streak: 0})
        expect(streakKept({accountId: ana, streak: 0}, ana, 1)).toEqual({accountId: ana, streak: 1})
    })

    it("keeps nothing while a moment waits to be closed, nor when nothing changed", () => {
        expect(streakKept({accountId: ana, streak: 4}, ana, 5)).toBeUndefined()
        expect(streakKept({accountId: ana, streak: 5}, ana, 5)).toBeUndefined()
    })
})

describe("streakShownOf", () => {
    it("reads what the browser kept", () => {
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: 4}))).toEqual({accountId: ana, streak: 4})
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: 0}))).toEqual({accountId: ana, streak: 0})
    })

    it("reads nothing kept, or anything else, as a first visit", () => {
        expect(streakShownOf(null)).toBeUndefined()
        expect(streakShownOf("")).toBeUndefined()
        expect(streakShownOf("{")).toBeUndefined()
        expect(streakShownOf("4")).toBeUndefined()
        expect(streakShownOf("null")).toBeUndefined()
        expect(streakShownOf(JSON.stringify({accountId: "", streak: 4}))).toBeUndefined()
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: "4"}))).toBeUndefined()
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: -1}))).toBeUndefined()
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: 2.5}))).toBeUndefined()
        expect(streakShownOf(JSON.stringify({streak: 4}))).toBeUndefined()
    })
})

describe("streakMomentKeyOf", () => {
    it("is one key per account and streak, whichever streak it counts from", () => {
        expect(streakMomentKeyOf({kind: "extended", accountId: ana, from: 4, to: 5}))
            .toBe(streakMomentKeyOf({kind: "extended", accountId: ana, from: 2, to: 5}))
        expect(streakMomentKeyOf({kind: "extended", accountId: ana, from: 4, to: 5}))
            .not.toBe(streakMomentKeyOf({kind: "extended", accountId: ana, from: 5, to: 6}))
    })
})
