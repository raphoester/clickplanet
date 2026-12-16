import {describe, expect, it} from "vitest"
import {PeakHold, settle, settleAngle, softAhead} from "./smooth.ts"

describe("settle", () => {
    it("takes a small error away within 0.5 s, never faster than its speed", () => {
        let err = {x: 0.4, y: 0}
        for (let k = 0; k < 30; k++) {
            const next = settle(err, 1 / 60, 0.15, 4.8)
            expect(err.x - next.x).toBeLessThanOrEqual(4.8 / 60 + 1e-9)
            expect(next.x).toBeLessThan(err.x)
            err = next
        }
        expect(err.x).toBeLessThan(0.02)
    })

    it("moves a large error at the capped speed plus its growth", () => {
        const next = settle({x: 0, y: 4}, 1 / 60, 0.15, 4.8, 1.5)
        expect(4 - next.y).toBeCloseTo((4.8 + 4 * 1.5) / 60, 9)
        expect(next.x).toBe(0)
    })

    it("keeps the error's direction", () => {
        const next = settle({x: 3, y: -4}, 1 / 60, 0.15, 4.8)
        expect(next.x / next.y).toBeCloseTo(-0.75, 9)
    })

    it("drops a tiny error", () => {
        expect(settle({x: 1e-8, y: 0}, 1 / 60, 0.15, 4.8)).toEqual({x: 0, y: 0})
    })
})

describe("settleAngle", () => {
    it("turns the error away at the capped rate", () => {
        expect(settleAngle(-2, 1 / 60, 0.15, 3)).toBeCloseTo(-2 + 3 / 60, 9)
        expect(settleAngle(0.01, 1 / 60, 0.15, 3)).toBeCloseTo(0.01 * Math.exp(-1 / 9), 9)
    })
})

describe("softAhead", () => {
    it("is plain time up to the free part, then bends under the cap", () => {
        expect(softAhead(0.05, 0.1, 0.25)).toBe(0.05)
        expect(softAhead(0.1, 0.1, 0.25)).toBeCloseTo(0.1, 9)
        let last = 0
        for (let t = 0; t < 3; t += 0.01) {
            const ahead = softAhead(t, 0.1, 0.25)
            expect(ahead).toBeGreaterThanOrEqual(last)
            expect(ahead).toBeLessThan(0.25)
            last = ahead
        }
        expect(softAhead(0.1 + 1e-4, 0.1, 0.25) - 0.1).toBeCloseTo(1e-4, 6)
    })

    it("never goes back in time", () => {
        expect(softAhead(-0.2, 0.1, 0.25)).toBe(0)
    })
})

describe("PeakHold", () => {
    it("holds the highest value for its window, then lets it fall", () => {
        const peak = new PeakHold(5)
        expect(peak.push(0, 0.1)).toBe(0.1)
        expect(peak.push(1, 0.3)).toBe(0.3)
        expect(peak.push(2, 0.1)).toBe(0.3)
        expect(peak.push(5.9, 0.12)).toBe(0.3)
        expect(peak.push(6.1, 0.08)).toBe(0.12)
        expect(peak.push(11, 0.05)).toBe(0.08)
    })
})
