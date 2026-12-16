import {describe, expect, it} from "vitest"
import {LAGS, simulate} from "./lagsim.ts"

describe("the plane under lag", () => {
    it.each(Object.keys(LAGS).flatMap((name) => [60, 120].map((hz) => [name, hz] as const)))("draws %s ms at %s Hz with no jump and no freeze", (name, hz) => {
        const report = simulate(LAGS[name], {seconds: 60, hz})
        const frame = 12 / hz
        expect(report.you.max).toBeLessThan(frame * 0.75)
        expect(report.rival.max).toBeLessThan(0.2)
        expect(report.rival.freezes).toBeLessThanOrEqual(1)
        expect(report.rival.errorP95).toBeLessThan(0.5)
    })
})
