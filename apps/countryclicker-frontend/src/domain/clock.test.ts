import {describe, expect, it} from "vitest"
import {clockOf, secondsLeft, withTimeLeft} from "./clock.ts"

describe("secondsLeft", () => {
    it("counts whole seconds up to the end, rounded down", () => {
        expect(secondsLeft(new Date(60_000), 0)).toBe(60)
        expect(secondsLeft(new Date(45_400), 0)).toBe(45)
        expect(secondsLeft(new Date(60_000), 59_100)).toBe(0)
    })

    it("stops at 0", () => {
        expect(secondsLeft(new Date(1_000), 5_000)).toBe(0)
        expect(secondsLeft(undefined, 0)).toBe(0)
    })
})

describe("clockOf", () => {
    it("writes minutes and two-digit seconds", () => {
        expect(clockOf(600)).toBe("10:00")
        expect(clockOf(65)).toBe("1:05")
        expect(clockOf(9)).toBe("0:09")
    })
})

describe("withTimeLeft", () => {
    it("sets the end of the phase that runs, on this device's clock", () => {
        expect(withTimeLeft({phase: "playing", endsAt: new Date(0)}, 30_000, 1_000).endsAt).toEqual(new Date(31_000))
        expect(withTimeLeft({phase: "countdown"}, 5_000, 1_000)).toEqual({phase: "countdown", countdownEndsAt: new Date(6_000)})
    })

    it("leaves an ended match", () => {
        const ended = {phase: "ended", endsAt: new Date(9)}
        expect(withTimeLeft(ended, 5_000, 1_000)).toBe(ended)
    })
})
