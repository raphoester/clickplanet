import {describe, expect, it} from "vitest"
import {daysSince} from "./lastActive.ts"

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
