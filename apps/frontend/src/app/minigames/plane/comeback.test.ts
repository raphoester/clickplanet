import {describe, expect, it} from "vitest"
import {ringOnScreen, type Projected} from "./comeback.ts"

const camera = (behindBelow: number) => (x: number, y: number): Projected => {
    const depth = y - behindBelow
    return {x: x / depth * 100, y: 100 / depth, front: depth > 0}
}

describe("ringOnScreen", () => {
    it("gives every point of a ring in front of the camera", () => {
        const points = ringOnScreen(camera(-10), 0, 0, 2, 0, 1, 48)

        expect(points).toHaveLength(49)
    })

    it("gives nothing when part of the ring is behind the camera, so no flipped stroke crosses the screen", () => {
        const points = ringOnScreen(camera(1), 0, 0, 2, 0, 1, 48)

        expect(points).toBeUndefined()
    })

    it("draws a partial arc from its start", () => {
        const points = ringOnScreen(camera(-10), 0, 0, 2, 0, 0.25, 4)

        expect(points?.[0].x).toBeCloseTo(0)
        expect(points?.[0].y).toBeCloseTo(100 / 12)
    })
})
