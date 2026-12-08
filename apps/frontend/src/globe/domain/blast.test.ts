import {describe, expect, it} from "vitest"
import {aimedAtSea, BLAST_TIMELINE, blastOf, blastOver, groundsHit, landingsOf, mineBlastRadius, nearestTile, tilesWithin} from "@clickplanet/globe/domain/blast.ts"
import {EARTH_1_SCALE, scaleOf} from "@clickplanet/globe/domain/boardScale.ts"
import {FIXTURE_1} from "../../testdata/boards.ts"

const POSITIONS = new Float32Array([
    1, 0, 0,
    0, 1, 0,
    -1, 0, 0,
    0, -1, 0,
    Math.cos(0.05), Math.sin(0.05), 0,
])

describe("tilesWithin", () => {
    it("takes the centre and whatever is inside the radius", () => {
        expect(tilesWithin(POSITIONS, 1, 0.1)).toEqual([1, 5])
    })

    it("measures along the surface, not across the chord", () => {
        expect(tilesWithin(POSITIONS, 1, Math.PI / 2 - 0.01)).toEqual([1, 5])
        expect(tilesWithin(POSITIONS, 1, Math.PI / 2 + 0.01)).toEqual([1, 2, 4, 5])
    })

    it("does not depend on how far a position is from the origin", () => {
        const scaled = POSITIONS.map((v) => v * 3)
        expect(tilesWithin(scaled, 1, 0.1)).toEqual([1, 5])
    })

    it("clears nothing for a tile that is not on the map", () => {
        expect(tilesWithin(POSITIONS, 0, 1)).toEqual([])
        expect(tilesWithin(POSITIONS, 6, 1)).toEqual([])
    })
})

describe("nearestTile", () => {
    it("finds the closest tile and how far the aim is from it", () => {
        const {tile, arc, point} = nearestTile(POSITIONS, {x: 3 * Math.cos(0.03), y: 3 * Math.sin(0.03), z: 0})

        expect(tile).toBe(5)
        expect(arc).toBeCloseTo(0.02, 5)
        expect(Math.hypot(point.x, point.y, point.z)).toBeCloseTo(1, 9)
    })

    it("finds nothing for an aim with no direction", () => {
        expect(nearestTile(POSITIONS, {x: 0, y: 0, z: 0}).tile).toBeUndefined()
    })
})

describe("blastOf", () => {
    it("says how much a bomb took, and owns up to a miss", () => {
        expect(blastOf({tile: 7, cleared: 3})).toEqual({kind: "tiles", count: 3})
        expect(blastOf({tile: 7, cleared: 1})).toEqual({kind: "tiles", count: 1})
        expect(blastOf({tile: 7, cleared: 0})).toEqual({kind: "empty"})
        expect(blastOf({tile: undefined, cleared: 0})).toEqual({kind: "ocean"})
    })

    it("names the grounds a wave reached before anything else", () => {
        expect(blastOf({tile: undefined, cleared: 12, grounds: ["es", "ma"]})).toEqual({kind: "wave", grounds: ["es", "ma"]})
        expect(blastOf({tile: undefined, cleared: 0, grounds: []})).toEqual({kind: "ocean"})
    })

    it("names the country whose ground was hit", () => {
        expect(blastOf({tile: 7, cleared: 3}, "Germany")).toEqual({kind: "land", land: "Germany"})
        expect(blastOf({tile: 7, cleared: 0}, "Germany")).toEqual({kind: "land", land: "Germany"})
        expect(blastOf({tile: undefined, cleared: 0}, "Germany")).toEqual({kind: "ocean"})
    })
})

describe("blastOver", () => {
    it("lasts through the fall and the scorch", () => {
        expect(blastOver(BLAST_TIMELINE.fall)).toBe(false)
        expect(blastOver(BLAST_TIMELINE.fall + BLAST_TIMELINE.scorch)).toBe(true)
    })
})

describe("mineBlastRadius", () => {
    it("reaches its rings and a half tile past the last, on earth-1", () => {
        expect(mineBlastRadius(2, EARTH_1_SCALE)).toBe(2.5 * 0.004)
    })

    it("reaches as many rings of a coarser board's own tiles", () => {
        expect(mineBlastRadius(2, scaleOf(FIXTURE_1))).toBeCloseTo(0.0970, 4)
    })
})

describe("landingsOf", () => {
    it("clears a bomb's tiles at its impact, all at once", () => {
        expect(landingsOf({cleared: [3, 4], struck: [{tile: 5, shields: 1}]}))
            .toEqual([{afterMs: 0, cleared: [3, 4], struck: [{tile: 5, shields: 1}]}])
    })

    it("clears a wave's tiles when its water reaches each, first reached first", () => {
        const wave = {reach: 0.06, depth: 4, tiles: [
            {tile: 5, afterMs: 90}, {tile: 3, afterMs: 90}, {tile: 9, afterMs: 200}, {tile: 4, afterMs: 310},
        ]}

        expect(landingsOf({cleared: [3, 4, 9], struck: [{tile: 5, shields: 0}], wave})).toEqual([
            {afterMs: 90, cleared: [3], struck: [{tile: 5, shields: 0}]},
            {afterMs: 200, cleared: [9], struck: []},
            {afterMs: 310, cleared: [4], struck: []},
        ])
    })
})

describe("aimedAtSea", () => {
    const spacing = 0.01
    const positions = new Float32Array([1, 0, 0, Math.cos(spacing), Math.sin(spacing), 0])
    const cellOf = (x: number, y: number, z: number) => {
        let best: number | undefined, bestArc = 0.6 * spacing
        for (let tile = 1; tile <= 2; tile++) {
            const o = (tile - 1) * 3
            const arc = Math.acos(Math.min((x * positions[o] + y * positions[o + 1] + z * positions[o + 2]) / Math.hypot(x, y, z), 1))
            if (arc < bestArc) [best, bestArc] = [tile, arc]
        }
        return best
    }
    const at = (arc: number) => ({x: Math.cos(arc), y: -Math.sin(arc), z: 0})

    it("calls an aim at sea past one spacing from every tile, as the server does", () => {
        expect(aimedAtSea(at(2.5 * spacing), spacing, cellOf, positions)).toBe(true)
        expect(aimedAtSea(at(1.2 * spacing), spacing, cellOf, positions)).toBe(true)
    })

    it("calls an aim on land within one spacing of a tile, its cell's or a neighbour's", () => {
        expect(aimedAtSea(at(0), spacing, cellOf, positions)).toBe(false)
        expect(aimedAtSea(at(0.8 * spacing), spacing, cellOf, positions)).toBe(false)
    })
})

describe("groundsHit", () => {
    it("names each ground the water reached, most tiles first", () => {
        const grounds: Record<number, string> = {1: "ma", 2: "es", 3: "es", 4: "pt", 5: "ma", 6: "es"}
        const wave = {reach: 0.06, depth: 4, tiles: [1, 2, 3, 4, 5, 6, 7].map((tile) => ({tile, afterMs: 0}))}

        expect(groundsHit(wave, (tile) => grounds[tile])).toEqual(["es", "ma", "pt"])
    })
})
