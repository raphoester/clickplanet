import {describe, expect, it} from 'vitest'
import {canClick, ClickBudget, nextClickProgress, refilling, secondsToOneMore, tokensAt, withInFlight} from './clickBudget.ts'

function reading(overrides: Partial<ClickBudget> = {}): ClickBudget {
    return {tokens: 4, capacity: 10, perSecond: 1, readAt: 1_000, ...overrides}
}

describe("tokensAt", () => {
    it("reports the server's own reading at the moment it was taken", () => {
        expect(tokensAt(reading(), 1_000)).toBe(4)
    })

    it("replays the refill between two readings", () => {
        expect(tokensAt(reading(), 3_500)).toBe(6.5)
    })

    it("follows the server's rate rather than a rate of its own", () => {
        expect(tokensAt(reading({perSecond: 4}), 2_000)).toBe(8)
    })

    it("stops banking at the burst, as the server does", () => {
        expect(tokensAt(reading(), 1_000_000)).toBe(10)
    })

    it("reads a trap's debt below zero, down to minus one bank, and refills from it", () => {
        expect(tokensAt(reading({tokens: -3}), 1_000)).toBe(-3)
        expect(tokensAt(reading({tokens: -3}), 2_500)).toBe(-1.5)
        expect(tokensAt(reading({tokens: -30}), 1_000)).toBe(-10)
    })

    it("does not run backwards if the reading is somehow ahead of the clock", () => {
        expect(tokensAt(reading(), 0)).toBe(4)
    })
})

describe("canClick", () => {
    it("lets a click go while one is in hand", () => {
        expect(canClick(reading({tokens: 1}), 1_000)).toBe(true)
    })

    it("holds a click when the bank is spent, clicks in flight included", () => {
        expect(canClick(reading({tokens: 0.6}), 1_000)).toBe(false)
        expect(canClick(reading({tokens: -2}), 1_000)).toBe(false)
    })

    it("lets it go again once the refill has brought one back", () => {
        expect(canClick(reading({tokens: 0.6}), 1_400)).toBe(true)
    })

    it("lets every click go when the server reports no budget", () => {
        expect(canClick(undefined, 1_000)).toBe(true)
    })
})

describe("nextClickProgress", () => {
    it("is how much of the next click has arrived", () => {
        expect(nextClickProgress(reading({tokens: 0}), 1_400)).toBeCloseTo(0.4)
    })

    it("is nothing in debt: no click arrives until the debt is paid", () => {
        expect(nextClickProgress(reading({tokens: -2.5}), 1_000)).toBe(0)
    })

    it("ignores the clicks already in hand", () => {
        expect(nextClickProgress(reading({tokens: 6.25}), 1_000)).toBeCloseTo(0.25)
    })

    it("is whole at a full bucket, which is granting nothing back", () => {
        expect(nextClickProgress(reading({tokens: 10}), 1_000)).toBe(1)
    })
})

describe("refilling", () => {
    it("holds while the bank is short of full and fills", () => {
        expect(refilling(reading(), 1_000)).toBe(true)
        expect(refilling(reading(), 6_999)).toBe(true)
    })

    it("ends once the bank is full", () => {
        expect(refilling(reading(), 7_000)).toBe(false)
        expect(refilling(reading({tokens: 10}), 1_000)).toBe(false)
    })

    it("never starts when nothing is granted back", () => {
        expect(refilling(reading({tokens: 0, perSecond: 0}), 1_000)).toBe(false)
    })
})

describe("secondsToOneMore", () => {
    it("is what is left of the click being granted back, with clicks in hand too", () => {
        expect(secondsToOneMore(reading({tokens: 6.25, perSecond: 0.2}), 1_000)).toBeCloseTo(3.75)
    })

    it("is a whole refill right after a click", () => {
        expect(secondsToOneMore(reading({tokens: 0, perSecond: 0.2}), 1_000)).toBeCloseTo(5)
    })

    it("waits in debt for the first click the bank allows again", () => {
        expect(secondsToOneMore(reading({tokens: -7.5, perSecond: 0.5}), 1_000)).toBeCloseTo(17)
    })

    it("is nothing at a full bucket, which is granting nothing back", () => {
        expect(secondsToOneMore(reading({tokens: 10}), 1_000)).toBeUndefined()
    })

    it("is nothing when nothing is granted back", () => {
        expect(secondsToOneMore(reading({tokens: 0, perSecond: 0}), 1_000)).toBeUndefined()
    })
})

describe("withInFlight", () => {
    const budget: ClickBudget = {tokens: 3, capacity: 10, perSecond: 1, readAt: 0, frozen: true}

    it("takes the clicks in flight off the bank and keeps the rest of it", () => {
        expect(withInFlight(budget, 2.5)).toEqual({...budget, tokens: 0.5})
    })

    it("refuses the click the bank cannot pay once the ones in flight are counted", () => {
        expect(canClick(withInFlight(budget, 2), 0, 1)).toBe(true)
        expect(canClick(withInFlight(budget, 3), 0, 1)).toBe(false)
    })

    it("is the bank itself with no click in flight", () => {
        expect(withInFlight(budget, 0)).toBe(budget)
    })
})
