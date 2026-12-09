// @vitest-environment jsdom
import {beforeAll, describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {boxTiles, createTileBoxes} from "./tileBoxes.ts"

describe("createTileBoxes", () => {
    // jsdom has no 2d canvas: the faces are drawn on one that takes every call.
    beforeAll(() => {
        const context = new Proxy({}, {get: () => () => ({addColorStop: () => {}, width: 0}), set: () => true})
        vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(context as never)
        vi.stubGlobal("Path2D", class {})
    })

    const positions = new Float32Array([0, 0, 1, 0.01, 0, 1, 0, 0.01, 1])
    const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
    camera.position.set(0, 0, 5)
    camera.updateMatrixWorld()
    const setup = ({hidden = false} = {}) => {
        const boxes = createTileBoxes(positions, 0.01, () => hidden)
        return {boxes, drawn: () => boxes.object.children.length}
    }

    it("bursts a box that left the map, then takes it off", () => {
        const {boxes, drawn} = setup()
        boxes.show(new Set([1, 2]))
        boxes.update(10, camera, 30)
        boxes.show(new Set([2]))
        boxes.update(10.05, camera, 30)
        expect(drawn()).toBe(2)

        boxes.update(12, camera, 30)
        expect(drawn()).toBe(1)
    })

    it("drops at once every box absent from the first tiles after the stream opened again", () => {
        const {boxes, drawn} = setup()
        boxes.show(new Set([1, 2]))
        boxes.show(new Set([2]))
        boxes.renew()
        expect(drawn()).toBe(1)

        boxes.show(new Set([3]))
        expect(drawn()).toBe(1)
        expect(boxes.tileAt(camera, 0, 0, 100, 100, false)).toBeUndefined()

        boxes.show(new Set())
        expect(drawn()).toBe(1)
    })

    it("drops a box at once in a hidden tab, which draws no frames", () => {
        const {boxes, drawn} = setup({hidden: true})
        boxes.show(new Set([1, 2]))
        boxes.show(new Set())

        expect(drawn()).toBe(0)
    })
})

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
