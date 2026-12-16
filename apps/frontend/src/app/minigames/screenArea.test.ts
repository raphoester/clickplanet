import {describe, expect, it} from "vitest"
import {acrossShortSide, acrossWidth, TUNED_SCREEN} from "./screenArea.ts"

const SCREENS = [[1440, 900], [1280, 720], [844, 390], [820, 1180], [360, 800]]

function areaOfWidth(across: number, width: number, height: number): number {
    return across * across * height / width
}

function areaOfShortSide(across: number, width: number, height: number): number {
    return across * across * Math.max(width, height) / Math.min(width, height)
}

describe("acrossWidth", () => {
    it("keeps the tuned phone exactly", () => {
        expect(acrossWidth(18, TUNED_SCREEN.width, TUNED_SCREEN.height)).toBe(18)
    })

    it.each(SCREENS)("shows the tuned phone's ground area at %ix%i", (width, height) => {
        const tuned = areaOfWidth(18, TUNED_SCREEN.width, TUNED_SCREEN.height)
        const area = areaOfWidth(acrossWidth(18, width, height), width, height)
        expect(Math.abs(area / tuned - 1)).toBeLessThan(0.01)
    })

    it("zooms a laptop out", () => {
        expect(acrossWidth(18, 1440, 900)).toBeCloseTo(33.5, 1)
    })
})

describe("acrossShortSide", () => {
    it("keeps the tuned phone exactly", () => {
        expect(acrossShortSide(18, TUNED_SCREEN.width, TUNED_SCREEN.height)).toBe(18)
    })

    it.each(SCREENS)("shows the tuned phone's ground area at %ix%i", (width, height) => {
        const tuned = areaOfShortSide(18, TUNED_SCREEN.width, TUNED_SCREEN.height)
        const area = areaOfShortSide(acrossShortSide(18, width, height), width, height)
        expect(Math.abs(area / tuned - 1)).toBeLessThan(0.01)
    })
})
