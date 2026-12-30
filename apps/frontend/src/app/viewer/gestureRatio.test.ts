import {describe, expect, it} from "vitest"
import {GestureRatio} from "./gestureRatio.ts"

describe("GestureRatio", () => {
    it("leaves spin, taps and fingers that did not turn the camera at rest", () => {
        const ratio = new GestureRatio(2, "", false)
        expect(ratio.forFrame(0, true, false)).toBe(2)
        ratio.drag(20)
        expect(ratio.forFrame(30, false, false)).toBe(2)
        expect(ratio.forFrame(300, true, false)).toBe(2)
    })

    it("stays low between touch events and restores a still frame after the last drag", () => {
        const ratio = new GestureRatio(2, "?guide", false)
        ratio.drag(10)
        expect(ratio.forFrame(16, true, false)).toBe(1.5)
        expect(ratio.forFrame(120, false, false)).toBe(1.5)
        ratio.drag(160)
        expect(ratio.forFrame(320, false, false)).toBe(1.5)
        expect(ratio.forFrame(360, false, false)).toBe(2)
        expect(ratio.reduced).toBe(false)
    })

    it("respects the current screen or adaptive cap and never increases the drawing size", () => {
        const ratio = new GestureRatio(1, "", false)
        ratio.drag(0)
        expect(ratio.forFrame(0, true, false)).toBe(1)
        ratio.resting = 1.75
        expect(ratio.forFrame(10, true, false)).toBe(1.5)
        ratio.resting = 1.25
        expect(ratio.forFrame(20, true, false)).toBe(1.25)
        expect(ratio.forFrame(300, false, false)).toBe(1.25)
    })

    it("reserves full sharpness for captures, directors and explicit graphics settings", () => {
        for (const ratio of [new GestureRatio(2, "?gfx=all", false), new GestureRatio(2, "", true)]) {
            ratio.drag(0)
            expect(ratio.forFrame(0, true, false)).toBe(2)
        }
        const ratio = new GestureRatio(2, "", false)
        ratio.drag(0)
        expect(ratio.forFrame(0, true, false)).toBe(1.5)
        expect(ratio.forFrame(16, true, true)).toBe(2)
        expect(ratio.forFrame(32, true, false)).toBe(2)
    })
})
