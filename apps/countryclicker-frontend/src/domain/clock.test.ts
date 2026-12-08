import {describe, expect, it} from "vitest"
import {clockOf, secondsLeft} from "./clock.ts"

describe("secondsLeft", () => {
    it("counts whole seconds up to the end", () => {
        expect(secondsLeft(new Date(60_000), 0)).toBe(60)
        expect(secondsLeft(new Date(60_000), 59_100)).toBe(1)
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
