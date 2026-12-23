import {expect, it, vi} from "vitest"
import {heartAtlas} from "./voidAnatomy.ts"

it("bakes five increasingly broad silhouettes with clear margins in one strip", () => {
    // Capture the painter's real pixels without a DOM or a WebGL context.
    const frames: {x: number, pixels: Uint8ClampedArray}[] = []
    let rgba: Uint8ClampedArray
    const context = {
        createImageData: (w: number, h: number) => ({data: new Uint8ClampedArray(4 * w * h)}),
        putImageData: (image: ImageData) => { rgba = image.data },
        drawImage: (_: unknown, x: number) => frames.push({x, pixels: rgba.slice()}),
    }
    vi.stubGlobal("document", {createElement: () => ({getContext: () => context})})
    try {
        const atlas = heartAtlas()
        const side = atlas.height
        expect(atlas.width).toBe(5 * side)
        expect(frames.map(f => f.x)).toEqual([0, side, 2 * side, 3 * side, 4 * side])
        let previous = 0
        for (const {pixels} of frames) {
            let area = 0, border = 0
            for (let y = 0; y < side; y++) for (let x = 0; x < side; x++) {
                const alpha = pixels[4 * (y * side + x) + 3]
                if (x < 4 || y < 4 || x >= side - 4 || y >= side - 4) border += alpha
                area += alpha
            }
            expect(border).toBe(0)
            expect(area).toBeGreaterThan(previous * 1.1)
            previous = area
        }
    } finally {
        vi.unstubAllGlobals()
    }
})
