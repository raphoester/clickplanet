import {describe, expect, it} from "vitest"
import * as THREE from "three"
import {BOX_PALETTE, boxTiles, burstAt, FACE_COLOURS, FACE_TONES, haloColourAt, isBehindGlobe} from "./tileBoxes.ts"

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

describe("isBehindGlobe", () => {
    const toCamera = new THREE.Vector3(0, 0, 1)

    it("sees a box on the near side", () => {
        expect(isBehindGlobe(new THREE.Vector3(0, 0, 1), toCamera)).toBe(false)
    })

    it("hides one directly behind the planet", () => {
        expect(isBehindGlobe(new THREE.Vector3(0, 0, -1), toCamera)).toBe(true)
    })

    it("hides one just past the limb", () => {
        expect(isBehindGlobe(new THREE.Vector3(0.995, 0, -0.0999), toCamera)).toBe(true)
    })

    it("follows the camera round rather than assuming one direction", () => {
        const fromTheSide = new THREE.Vector3(1, 0, 0)
        const position = new THREE.Vector3(-1, 0, 0)

        expect(isBehindGlobe(position, fromTheSide)).toBe(true)
        expect(isBehindGlobe(position, fromTheSide.clone().negate())).toBe(false)
    })
})

describe("FACE_TONES", () => {
    it("paints one key light: a bright top, mid sides and a dark underside", () => {
        const [plusX, minusX, plusY, minusY, plusZ, minusZ] = FACE_TONES

        expect(plusY).toBeGreaterThan(plusX)
        expect(minusY).toBeLessThan(plusX)
        expect([minusX, plusZ, minusZ]).toEqual([plusX, plusX, plusX])
    })

    it("covers all six faces of the box, in BoxGeometry's material order", () => {
        expect(FACE_TONES).toHaveLength(6)
        expect(new THREE.BoxGeometry(1, 1, 1).groups).toHaveLength(FACE_TONES.length)
    })
})

describe("burstAt", () => {
    it("starts where the box already was, so the pop does not jump", () => {
        expect(burstAt(0, 0.45)).toEqual({scale: 1, opacity: 1})
    })

    it("swells and fades out together", () => {
        const half = burstAt(0.225, 0.45)

        expect(half.scale).toBeGreaterThan(1)
        expect(half.opacity).toBeCloseTo(0.5, 2)
    })

    it("ends invisible, and clamps past the end rather than inverting", () => {
        expect(burstAt(0.45, 0.45).opacity).toBe(0)
        expect(burstAt(10, 0.45).opacity).toBe(0)
        expect(burstAt(10, 0.45).scale).toEqual(burstAt(0.45, 0.45).scale)
    })
})

describe("the box's colours", () => {
    const OPPOSITE = [1, 0, 3, 2, 5, 4]

    it("colours all six faces, and wears every colour in the palette", () => {
        expect(FACE_COLOURS).toHaveLength(6)
        expect(new Set(FACE_COLOURS)).toEqual(new Set(Object.keys(BOX_PALETTE)))
    })

    it("never shows one colour on two faces at once", () => {
        for (let face = 0; face < 6; face++) {
            for (let other = 0; other < 6; other++) {
                if (other === face || other === OPPOSITE[face]) continue
                expect(FACE_COLOURS[face]).not.toBe(FACE_COLOURS[other])
            }
        }
    })
})

describe("haloColourAt", () => {
    const glowOf = (colour: keyof typeof BOX_PALETTE) => new THREE.Color(...BOX_PALETTE[colour].glow)

    it("starts on the classic gold", () => {
        expect(haloColourAt(0).equals(glowOf("gold"))).toBe(true)
    })

    it("comes back round to where it started", () => {
        expect(haloColourAt(4 * 0.7).getHex()).toBe(haloColourAt(0).getHex())
    })

    it("writes into the colour it is given, so a frame allocates nothing", () => {
        const into = new THREE.Color()

        expect(haloColourAt(1, into)).toBe(into)
    })
})
