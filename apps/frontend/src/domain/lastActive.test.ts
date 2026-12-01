import {describe, expect, it} from "vitest"
import {daysSince, sinceSeen} from "./lastActive.ts"

describe("daysSince", () => {
    it("counts UTC days, whatever the hour", () => {
        expect(daysSince("2026-11-30", Date.UTC(2026, 10, 30, 23, 59))).toBe(0)
        expect(daysSince("2026-11-30", Date.UTC(2026, 11, 1, 0, 1))).toBe(1)
        expect(daysSince("2026-11-18", Date.UTC(2026, 11, 1, 9))).toBe(13)
    })

    it("reads a day ahead of the page's clock as today", () => {
        expect(daysSince("2026-12-02", Date.UTC(2026, 11, 1))).toBe(0)
    })
})

describe("sinceSeen", () => {
    const now = Date.UTC(2026, 11, 1, 12)

    it("is now under a minute, and ahead of the page's clock", () => {
        expect(sinceSeen(now - 59_999, now)).toEqual({unit: "now"})
        expect(sinceSeen(now + 5_000, now)).toEqual({unit: "now"})
    })

    it("counts whole minutes under an hour", () => {
        expect(sinceSeen(now - 60_000, now)).toEqual({unit: "minute", count: 1})
        expect(sinceSeen(now - 59 * 60_000 - 59_000, now)).toEqual({unit: "minute", count: 59})
    })

    it("counts whole hours under a day", () => {
        expect(sinceSeen(now - 3_600_000, now)).toEqual({unit: "hour", count: 1})
        expect(sinceSeen(now - 23 * 3_600_000 - 3_599_000, now)).toEqual({unit: "hour", count: 23})
    })

    it("counts whole days from a day", () => {
        expect(sinceSeen(now - 86_400_000, now)).toEqual({unit: "day", count: 1})
        expect(sinceSeen(now - 47 * 3_600_000, now)).toEqual({unit: "day", count: 1})
        expect(sinceSeen(now - 4 * 86_400_000, now)).toEqual({unit: "day", count: 4})
    })
})
