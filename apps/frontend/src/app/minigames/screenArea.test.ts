import {describe, expect, it} from "vitest"
import {acrossShortSide, acrossWidth, AREA_CAP, pixelsPerUnit, TUNED_SCREEN} from "./screenArea.ts"

const PHONE_ZOOM = TUNED_SCREEN.width / 18
const PHONE_AREA = 18 * TUNED_SCREEN.height / PHONE_ZOOM

function areaOf(width: number, height: number): number {
    const zoom = pixelsPerUnit(18, width, height)
    return width * height / (zoom * zoom)
}

describe("acrossWidth", () => {
    it("keeps the tuned phone exactly", () => {
        expect(acrossWidth(18, 390, 844)).toBe(18)
    })

    it("never shows a narrower phone fewer than 18 units", () => {
        expect(acrossWidth(18, 360, 780)).toBe(18)
    })

    it("shows a wider phone a little more at the same zoom", () => {
        expect(acrossWidth(18, 430, 932)).toBeCloseTo(19.85, 1)
        expect(pixelsPerUnit(18, 430, 932)).toBeCloseTo(PHONE_ZOOM, 6)
    })

    it.each([[1440, 900, 27.2], [1920, 1080, 34.4], [3440, 1440, 53.3]])("caps the ground a %ix%i screen sees", (width, height, zoom) => {
        expect(Math.abs(areaOf(width, height) / (AREA_CAP * PHONE_AREA) - 1)).toBeLessThan(0.01)
        expect(pixelsPerUnit(18, width, height)).toBeGreaterThanOrEqual(PHONE_ZOOM)
        expect(pixelsPerUnit(18, width, height)).toBeCloseTo(zoom, 0)
    })

    it("keeps a sideways phone at the phone's zoom", () => {
        expect(pixelsPerUnit(18, 844, 390)).toBeCloseTo(PHONE_ZOOM, 6)
    })
})

describe("acrossShortSide", () => {
    it("keeps the tuned phone exactly", () => {
        expect(acrossShortSide(18, 390, 844)).toBe(18)
        expect(acrossShortSide(21, 390, 844)).toBe(21)
    })

    it("scales with the tuned value", () => {
        expect(acrossShortSide(21, 1440, 900)).toBeCloseTo(acrossShortSide(1, 1440, 900) * 21, 6)
    })
})
