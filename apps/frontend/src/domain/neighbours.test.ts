import {readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"
import {describe, expect, it} from "vitest"
import {EARTH_1, FIXTURE_1, tilesOfBoard} from "../testdata/boards.ts"
import {EARTH_1_SCALE, scaleOf} from "@clickplanet/globe/domain/boardScale.ts"
import {rebuildTiles} from "@clickplanet/globe/domain/board.ts"
import {indexNeighbours, Neighbours} from "./neighbours.ts"

const STATIC = fileURLToPath(new URL("../../static/", import.meta.url))

function shippedPositions(): Float32Array {
    const bytes = readFileSync(`${STATIC}boards/${EARTH_1.name}/${EARTH_1.files.runs}`)
    const runs = bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength)
    return rebuildTiles(EARTH_1.lattice, EARTH_1.tiles, runs, EARTH_1.positionsHash).positions
}

describe("Neighbours", () => {
    it("keeps every neighbour once and in the original cell order, even when distant cells share buckets", () => {
        const {positions} = tilesOfBoard(FIXTURE_1)
        const scale = scaleOf(FIXTURE_1)
        const reach = 0.0046 * scale.length
        const index = indexNeighbours(positions, scale)
        const neighbours = new Neighbours(positions, scale, index)
        const cell = (at: number) => Math.floor((positions[at] + 1) / (2 * reach))
        // Check against a direct scan, with cells visited x, then y, then z and tiles by id.
        for (let tile = 1; tile * 3 <= positions.length; tile += 11) {
            const at = (tile - 1) * 3
            const near: number[] = []
            for (let other = 1; other * 3 <= positions.length; other++) {
                if (other === tile) continue
                const o = (other - 1) * 3
                const x = positions[o] - positions[at], y = positions[o + 1] - positions[at + 1], z = positions[o + 2] - positions[at + 2]
                if (x * x + y * y + z * z <= reach * reach) near.push(other)
            }
            near.sort((a, b) => cell(3 * a - 3) - cell(3 * b - 3) || cell(3 * a - 2) - cell(3 * b - 2)
                || cell(3 * a - 1) - cell(3 * b - 1) || a - b)
            expect(neighbours.of(tile)).toEqual(near)
        }
    })

    it("finds the tiles within reach and not the tile itself", () => {
        const positions = new Float32Array([
            1, 0, 0,
            Math.cos(0.004), Math.sin(0.004), 0,
            Math.cos(0.008), Math.sin(0.008), 0,
            0, 1, 0,
        ])
        const neighbours = new Neighbours(positions, EARTH_1_SCALE)

        expect(neighbours.of(1)).toEqual([2])
        expect(neighbours.of(2).sort()).toEqual([1, 3])
        expect(neighbours.of(4)).toEqual([])
    })

    it("gives an inland tile of the shipped map its six around, and no tile more", () => {
        const positions = shippedPositions()
        const neighbours = new Neighbours(positions, EARTH_1_SCALE)
        const counts: number[] = []
        for (let tile = 1; tile * 3 <= positions.length; tile += 7) counts.push(neighbours.of(tile).length)

        expect(Math.max(...counts)).toBe(6)
        expect(counts.filter((count) => count === 6).length / counts.length).toBeGreaterThan(0.9)
    })

    it("gives an inland tile of a coarser board its own six around, at its own spacing", () => {
        const {positions} = tilesOfBoard(FIXTURE_1)
        const neighbours = new Neighbours(positions, scaleOf(FIXTURE_1))
        const counts: number[] = []
        for (let tile = 1; tile * 3 <= positions.length; tile++) counts.push(neighbours.of(tile).length)

        expect(Math.max(...counts)).toBe(6)
        expect(counts.filter((count) => count === 6).length / counts.length).toBeGreaterThan(0.5)
        expect(new Neighbours(positions, EARTH_1_SCALE).of(1)).toEqual([])
    })
})
