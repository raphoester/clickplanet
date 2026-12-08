import {describe, expect, it} from "vitest"
import {StreakRead, streakClosed, streakKept, streakMomentKeyOf, streakMomentOf, streakShownOf} from "./streakMoment.ts"

const ana = "0d6a2f4e-1111-4c3b-9a55-6b0f1c2d3e4f"
const bo = "7e1c9b2a-2222-4d8e-8f10-1a2b3c4d5e6f"

function read(streak: number, more: Partial<StreakRead> = {}): StreakRead {
    return {streak, best: 30, freezesHeld: 0, frozenDays: [], ...more}
}

describe("streakMomentOf", () => {
    it("plays the streak going up since the page showed it", () => {
        expect(streakMomentOf({accountId: ana, streak: 4}, ana, read(5))).toEqual({kind: "extended", accountId: ana, from: 4, to: 5})
    })

    it("counts from the streak shown when the account played days elsewhere", () => {
        expect(streakMomentOf({accountId: ana, streak: 3}, ana, read(7))).toEqual({kind: "extended", accountId: ana, from: 3, to: 7})
        expect(streakMomentOf({accountId: ana, streak: 0}, ana, read(2))).toEqual({kind: "extended", accountId: ana, from: 0, to: 2})
    })

    it("plays nothing on a first visit, nor for an account the page never showed", () => {
        expect(streakMomentOf(undefined, ana, read(5, {frozenDays: ["2026-12-01"]}))).toBeUndefined()
        expect(streakMomentOf({accountId: bo, streak: 4}, ana, read(5))).toBeUndefined()
        expect(streakMomentOf({accountId: bo, streak: 9}, ana, read(0))).toBeUndefined()
    })

    it("plays nothing for the same streak, nor for a streak under 2 started again", () => {
        expect(streakMomentOf({accountId: ana, streak: 5}, ana, read(5))).toBeUndefined()
        expect(streakMomentOf({accountId: ana, streak: 0}, ana, read(1))).toBeUndefined()
        expect(streakMomentOf({accountId: ana, streak: 1}, ana, read(0))).toBeUndefined()
    })

    it("plays a missed day a freeze kept, with the freezes left", () => {
        const shown = {accountId: ana, streak: 9, frozen: "2026-11-20"}
        expect(streakMomentOf(shown, ana, read(10, {freezesHeld: 1, frozenDays: ["2026-11-20", "2026-12-01"]}))).toEqual({
            kind: "frozen", accountId: ana, from: 9, to: 10, freezesUsed: 1, lastFrozen: "2026-12-01", freezesHeld: 1,
        })
    })

    it("counts each day frozen since the page showed the streak", () => {
        expect(streakMomentOf({accountId: ana, streak: 9}, ana, read(11, {frozenDays: ["2026-11-30", "2026-12-01"]}))).toEqual({
            kind: "frozen", accountId: ana, from: 9, to: 11, freezesUsed: 2, lastFrozen: "2026-12-01", freezesHeld: 0,
        })
    })

    it("plays a freeze never shown even when the streak did not rise since", () => {
        expect(streakMomentOf({accountId: ana, streak: 12}, ana, read(11, {frozenDays: ["2026-11-28"]}))).toMatchObject({
            kind: "frozen", from: 11, to: 11, freezesUsed: 1,
        })
    })

    it("plays a freeze once: the days frozen it showed play nothing again", () => {
        expect(streakMomentOf({accountId: ana, streak: 10, frozen: "2026-12-01"}, ana, read(10, {frozenDays: ["2026-12-01"]})))
            .toBeUndefined()
        expect(streakMomentOf({accountId: ana, streak: 10, frozen: "2026-12-01"}, ana, read(11, {frozenDays: ["2026-12-01"]})))
            .toEqual({kind: "extended", accountId: ana, from: 10, to: 11})
    })

    it("plays a broken streak with the best one and the freezes it kept", () => {
        expect(streakMomentOf({accountId: ana, streak: 9, frozen: "2026-11-20"}, ana, read(0, {best: 23, freezesHeld: 1}))).toEqual({
            kind: "broken", accountId: ana, from: 9, to: 0, best: 23, freezesHeld: 1,
        })
        expect(streakMomentOf({accountId: ana, streak: 9}, ana, read(1))).toMatchObject({kind: "broken", from: 9, to: 1})
        expect(streakMomentOf({accountId: ana, streak: 2}, ana, read(0))).toMatchObject({kind: "broken", from: 2, to: 0})
    })
})

describe("streakKept", () => {
    it("keeps the streak read on a first visit, for another account, and when it started again under 2", () => {
        expect(streakKept(undefined, ana, read(5))).toEqual({accountId: ana, streak: 5})
        expect(streakKept({accountId: bo, streak: 9, frozen: "2026-11-30"}, ana, read(5))).toEqual({accountId: ana, streak: 5})
        expect(streakKept({accountId: ana, streak: 1}, ana, read(0))).toEqual({accountId: ana, streak: 0})
        expect(streakKept({accountId: ana, streak: 0}, ana, read(1))).toEqual({accountId: ana, streak: 1})
    })

    it("keeps the last day frozen of a first visit, so it never plays", () => {
        expect(streakKept(undefined, ana, read(5, {frozenDays: ["2026-11-30", "2026-12-01"]})))
            .toEqual({accountId: ana, streak: 5, frozen: "2026-12-01"})
    })

    it("keeps the last day frozen shown once the streak forgets it", () => {
        expect(streakKept({accountId: ana, streak: 1, frozen: "2026-12-01"}, ana, read(0)))
            .toEqual({accountId: ana, streak: 0, frozen: "2026-12-01"})
    })

    it("keeps nothing while a moment waits to be closed, nor when nothing changed", () => {
        expect(streakKept({accountId: ana, streak: 4}, ana, read(5))).toBeUndefined()
        expect(streakKept({accountId: ana, streak: 9}, ana, read(10, {frozenDays: ["2026-12-01"]}))).toBeUndefined()
        expect(streakKept({accountId: ana, streak: 9}, ana, read(0))).toBeUndefined()
        expect(streakKept({accountId: ana, streak: 5}, ana, read(5))).toBeUndefined()
        expect(streakKept({accountId: ana, streak: 5, frozen: "2026-12-01"}, ana, read(5, {frozenDays: ["2026-12-01"]}))).toBeUndefined()
    })
})

describe("streakClosed", () => {
    it("keeps the moment's streak and the last day frozen it showed", () => {
        expect(streakClosed({accountId: ana, streak: 9, frozen: "2026-11-20"},
            {kind: "frozen", accountId: ana, from: 9, to: 10, freezesUsed: 1, lastFrozen: "2026-12-01", freezesHeld: 1}))
            .toEqual({accountId: ana, streak: 10, frozen: "2026-12-01"})
    })

    it("keeps the days frozen shown before through another kind", () => {
        expect(streakClosed({accountId: ana, streak: 9, frozen: "2026-11-20"}, {kind: "extended", accountId: ana, from: 9, to: 10}))
            .toEqual({accountId: ana, streak: 10, frozen: "2026-11-20"})
        expect(streakClosed({accountId: bo, streak: 9, frozen: "2026-11-20"},
            {kind: "broken", accountId: ana, from: 9, to: 0, best: 9, freezesHeld: 0}))
            .toEqual({accountId: ana, streak: 0})
    })
})

describe("streakShownOf", () => {
    it("reads what the browser kept", () => {
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: 4}))).toEqual({accountId: ana, streak: 4})
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: 0}))).toEqual({accountId: ana, streak: 0})
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: 4, frozen: "2026-12-01"})))
            .toEqual({accountId: ana, streak: 4, frozen: "2026-12-01"})
    })

    it("reads a last day frozen that is not a day as none", () => {
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: 4, frozen: 3}))).toEqual({accountId: ana, streak: 4})
        expect(streakShownOf(JSON.stringify({accountId: ana, streak: 4, frozen: ""}))).toEqual({accountId: ana, streak: 4})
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

    it("is one key per freeze used, by its last day frozen", () => {
        const frozen = {kind: "frozen" as const, accountId: ana, from: 9, to: 10, freezesUsed: 1, lastFrozen: "2026-12-01", freezesHeld: 1}
        expect(streakMomentKeyOf(frozen)).toBe(streakMomentKeyOf({...frozen, from: 8}))
        expect(streakMomentKeyOf(frozen)).not.toBe(streakMomentKeyOf({...frozen, lastFrozen: "2026-12-02"}))
        expect(streakMomentKeyOf(frozen)).not.toBe(streakMomentKeyOf({kind: "extended", accountId: ana, from: 9, to: 10}))
    })
})
