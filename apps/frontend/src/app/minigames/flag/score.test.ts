import {describe, expect, it} from "vitest"
import {ribbonKm} from "./score.ts"

describe("ribbon length on the globe", () => {
    it("measures angular distance on the province tangent plane including turns", () => {
        const origin = {x: 0, y: 0}
        const east = {x: 1, y: 0}
        expect(ribbonKm([origin], 1)).toBe(0)
        expect(ribbonKm([origin, east, origin], 1)).toBeCloseTo(Math.PI * 6371 / 2)
        expect(ribbonKm([origin, east], 0.001)).toBeCloseTo(6.371)
        expect(ribbonKm([origin, east], 0.002)).toBeCloseTo(12.742)
        expect(ribbonKm([east, {x: 1, y: 1}], 1)).toBeCloseTo(Math.acos(2 / Math.sqrt(6)) * 6371)
    })
})
