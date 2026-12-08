import {describe, expect, it} from "vitest"
import {MOST_WIDTH, WIDTH, widthOf} from "./borderLines.ts"

describe("the border lines' width", () => {
    it("is ClickPlanet's line from afar, wider as a tile grows, and never past its most", () => {
        expect(widthOf(5)).toBe(WIDTH)
        expect(widthOf(25)).toBeCloseTo(2.5)
        expect(widthOf(200)).toBe(MOST_WIDTH)
    })
})
