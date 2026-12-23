import {describe, expect, it} from "vitest"

import {EARTH_1_SPACING} from "@clickplanet/globe/domain/boardScale.ts"
import {SNAP_KM, bridgesOf, piecesApart, snapKmOf} from "./bridges.mjs"
import {positionOf} from "./seats.mjs"

// Tiles first, followed by water vertices. Each shore lists the land neighbours of one water vertex.
const mapOf = (points, {land = [], coast = points.map((_, t) => t), shores = [coast], water = []} = {}) => {
    const sea = points.length
    const around = Array.from({length: sea + shores.length}, () => [])
    const beaches = shores.flatMap((tiles, i) => tiles.map((t) => [t, sea + i]))
    for (const [a, b] of [...land, ...beaches, ...water.map(([i, j]) => [sea + i, sea + j])]) {
        around[a].push(b)
        around[b].push(a)
    }
    const at = new Uint32Array(around.length + 1)
    around.forEach((next, v) => { at[v + 1] = at[v] + next.length })
    return {
        positions: Float64Array.from(points.flatMap((point) => positionOf(Array.isArray(point) ? point : [point, 0]))),
        at,
        to: Uint32Array.from(around.flat()),
        tileOf: Int32Array.from([...points.map((_, t) => t), ...shores.map(() => -1)]),
    }
}

describe("bridgesOf", () => {
    it("joins two pieces when no third is nearer to both", () => {
        const {bridges, pieces, stones} = bridgesOf({...mapOf([0, 10, 20]), capitals: {}}, {})
        expect(pieces).toBe(3)
        expect(stones).toBe(2)
        expect(bridges).toContainEqual([1, 2])
        expect(bridges).toContainEqual([2, 3])
    })

    it("gives a second way to land that one bridge alone holds", () => {
        const {bridges, seconds} = bridgesOf({...mapOf([0, 10, 20]), capitals: {}}, {})
        expect(seconds).toBe(1)
        expect(bridges).toEqual([[1, 2], [1, 3], [2, 3]])
    })

    it("lands a second bridge between the same two pieces on another beach", () => {
        // A coast from 0° to 4° and an island off its west end: the second bridge leaves 250 km from the first.
        const coast = [0, 1, 2, 3, 4].map((lon) => [lon, 0])
        const map = mapOf([...coast, [0, 1]], {land: [[0, 1], [1, 2], [2, 3], [3, 4]]})
        const {bridges} = bridgesOf({...map, capitals: {}}, {})
        expect(bridges).toEqual([[1, 6], [4, 6]])
    })

    it("lands on a capital only when its piece has no other coast", () => {
        const map = mapOf([5, 0, 10], {land: [[0, 1]]})
        const {bridges} = bridgesOf({...map, capitals: {aa: 1, bb: 3}}, {})
        expect(bridges).toContainEqual([2, 3])
        expect(bridges).not.toContainEqual([1, 3])
    })

    it("keeps a two-tile island's second beach on its lake, even if the only distant beach is on another", () => {
        const lakes = mapOf([0, 0.3, 3, 0.1, 0.2], {
            land: [[0, 1], [1, 2], [3, 4]],
            shores: [[0, 3], [1, 4], [2]], water: [[0, 1]],
        })
        const {bridges, seconds} = bridgesOf({...lakes, capitals: {}}, {})
        expect(bridges).toEqual([[1, 4], [2, 5]])
        expect(seconds).toBe(1)
        expect(piecesApart(lakes, 5, bridges)).toBe(0)
    })

    it("allows a one-tile island two local crossings, including a coast facing two lakes", () => {
        const lakes = mapOf([0, 0.4, 3, 0.1], {land: [[0, 1], [1, 2]], shores: [[1, 2], [0, 1, 3]]})
        const {bridges} = bridgesOf({...lakes, capitals: {}}, {})
        expect(bridges).toEqual([[1, 4], [2, 4]])
        expect(() => bridgesOf({...lakes, capitals: {}}, {jump: [[3, 0], [0.1, 0]]})).toThrow(/share any water/)
    })

    it("adds each sea lane, snapped to the nearest coast that is no capital", () => {
        const map = mapOf([0, 1, 10, 20], {land: [[0, 1]]})
        const lanes = {"a lane": [[0.4, 0.5], [19.5, -0.5]]}
        expect(bridgesOf({...map, capitals: {aa: 1}}, lanes).bridges).toContainEqual([2, 4])
    })

    it("lands a lane on a capital whose land has no other coast, as a stone does", () => {
        const map = mapOf([0, 1, 10, 20])
        const lanes = {"a lane": [[0.4, 0.5], [19.5, -0.5]]}
        expect(bridgesOf({...map, capitals: {aa: 1}}, lanes).bridges).toContainEqual([1, 4])
    })

    it("lets a lane's point lie as many of a coarser board's spacings from its coast", () => {
        expect(snapKmOf(EARTH_1_SPACING)).toBe(SNAP_KM)
        expect(snapKmOf(EARTH_1_SPACING / 2)).toBe(SNAP_KM)
        expect(snapKmOf(EARTH_1_SPACING * 3)).toBeCloseTo(SNAP_KM * 3, 9)
    })

    it("refuses a lane whose point is far from every coast", () => {
        const lanes = {"lost at sea": [[0, 0], [60, 0]]}
        expect(() => bridgesOf({...mapOf([0, 10]), capitals: {}}, lanes)).toThrow(/lost at sea: \[60,0] is \d+ km/)
    })
})

describe("piecesApart", () => {
    it("counts the pieces no bridge reaches", () => {
        const {at, to, tileOf} = mapOf([0, 10, 20], {land: [[0, 1]]})
        expect(piecesApart({at, to, tileOf}, 3, [])).toBe(1)
        expect(piecesApart({at, to, tileOf}, 3, [[2, 3]])).toBe(0)
    })
})
