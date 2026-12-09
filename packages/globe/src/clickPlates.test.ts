import {describe, expect, it} from "vitest"
import {type PlateBox, plateOpacity, shownPlates} from "./clickPlates.ts"

const box = (left: number, top: number, width = 60, height = 20): PlateBox => ({left, top, right: left + width, bottom: top + height})

describe("shownPlates", () => {
    it("shows plates that keep apart", () => {
        expect(shownPlates([box(0, 0), box(100, 0), box(0, 40)])).toEqual([true, true, true])
    })

    it("hides a plate that would cover one shown before it", () => {
        expect(shownPlates([box(0, 0), box(30, 10)])).toEqual([true, false])
    })

    it("hides a plate that would touch one shown before it", () => {
        expect(shownPlates([box(0, 0), box(61, 0)])).toEqual([true, false])
        expect(shownPlates([box(0, 0), box(63, 0)])).toEqual([true, true])
    })

    it("measures a plate against the shown ones only, so a hidden plate hides nothing", () => {
        expect(shownPlates([box(0, 0), box(50, 0), box(100, 0)])).toEqual([true, false, true])
    })

    it("shows the first of a pile and hides the rest", () => {
        expect(shownPlates([box(10, 10), box(12, 11), box(9, 14), box(15, 8)])).toEqual([true, false, false, false])
    })
})

describe("plateOpacity", () => {
    const times = {shownSeconds: 8, fadeSeconds: 2}

    it("is whole while shown, then fades to nothing", () => {
        expect(plateOpacity(0, times)).toBe(1)
        expect(plateOpacity(7.9, times)).toBe(1)
        expect(plateOpacity(9, times)).toBeCloseTo(0.5)
        expect(plateOpacity(10, times)).toBeLessThanOrEqual(0)
    })
})
