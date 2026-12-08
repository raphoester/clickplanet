import {describe, expect, it} from "vitest"
import {boxTiles} from "./tileBoxes.ts"

describe("boxTiles", () => {
    it("fits a box inside its tile once a tile is big enough to tap", () => {
        expect(boxTiles(30)).toBe(0.7)
        expect(boxTiles(50)).toBe(0.7)
    })

    it("keeps a box big enough to see and tap when the tiles are small", () => {
        for (const tilePx of [4, 8, 12, 19]) {
            expect(boxTiles(tilePx) * tilePx).toBeGreaterThan(13.999)
        }
    })

    it("never grows a box past a fixed size on screen, however far the camera zooms in", () => {
        for (const tilePx of [62, 80, 200]) {
            expect(boxTiles(tilePx) * tilePx).toBeLessThan(44.001)
        }
    })
})
