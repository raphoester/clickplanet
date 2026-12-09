import {describe, expect, it} from "vitest"
import {ClickStreak, shownStreak, STREAK_BREAK_MS, streakGrowth, streakPitch} from "./clickStreak.ts"

function streakAt(clock: {ms: number}) {
    return new ClickStreak(() => clock.ms)
}

describe("ClickStreak", () => {
    it("counts takes that come faster than the break", () => {
        const clock = {ms: 0}
        const streak = streakAt(clock)

        expect(streak.take()).toBe(1)
        clock.ms += 400
        expect(streak.take()).toBe(2)
        clock.ms += STREAK_BREAK_MS - 1
        expect(streak.take()).toBe(3)
        expect(streak.current()).toBe(3)
    })

    it("breaks after a pause and starts again from 1", () => {
        const clock = {ms: 0}
        const streak = streakAt(clock)
        streak.take()
        streak.take()

        clock.ms += STREAK_BREAK_MS
        expect(streak.current()).toBe(0)
        expect(streak.take()).toBe(1)
    })

    it("breaks on a refused click", () => {
        const clock = {ms: 0}
        const streak = streakAt(clock)
        streak.take()
        streak.take()

        streak.break()

        expect(streak.current()).toBe(0)
        expect(streak.take()).toBe(1)
    })

    it("is nothing before the first take", () => {
        expect(streakAt({ms: 0}).current()).toBe(0)
    })
})

describe("the streak's look and sound", () => {
    it("shows from the second take", () => {
        expect([0, 1, 2, 12].map(shownStreak)).toEqual([false, false, true, true])
    })

    it("raises the click a semitone a take, up to the peak", () => {
        expect(streakPitch(1)).toBe(1)
        expect(streakPitch(2)).toBeCloseTo(2 ** (1 / 12))
        expect(streakPitch(12)).toBeCloseTo(2 ** (11 / 12))
        expect(streakPitch(40)).toBe(streakPitch(12))
    })

    it("grows the count a little each take, up to the peak", () => {
        expect(streakGrowth(2)).toBe(1)
        expect(streakGrowth(3)).toBeGreaterThan(1)
        expect(streakGrowth(40)).toBe(streakGrowth(12))
    })
})
