import {readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"
import {describe, expect, it} from "vitest"
import {BOARDS} from "../../app/viewer/boardsAsset.ts"
import {decodeRuns, tilesOf} from "@clickplanet/globe/domain/board.ts"
import {
    canonicalId,
    faceIds,
    gridDirection,
    type Lattice,
    latticeIds,
    latticePositions,
    latticeSize,
    latticeTriangles,
    threeLattice,
    triangleOnGrid,
} from "@clickplanet/globe/domain/lattice.ts"
import {cellOf, cellsOf, checkCells, IDS_PER_WORD, latticeFaces, nearestOnGrid, tileAt} from "@clickplanet/globe/domain/latticeCells.ts"

const STATIC = fileURLToPath(new URL("../../../static/", import.meta.url))

const COLS = 13

// A warped and rotated lattice as earth-2's and siege-1's, at a few cols: the cells the shader finds must be its own.
const NEW = BOARDS["earth-2"].lattice
const warpedAt = (cols: number): Lattice => ({...NEW, cols})

function pointOf(positions: Float32Array, point: number): [number, number, number] {
    return [positions[point * 3], positions[point * 3 + 1], positions[point * 3 + 2]]
}

describe("nearestOnGrid", () => {
    it("rounds to the corner with the largest weight", () => {
        expect(nearestOnGrid(0.2, 0.1)).toEqual([0, 0])
        expect(nearestOnGrid(0.7, 0.1)).toEqual([1, 0])
        expect(nearestOnGrid(0.1, 0.7)).toEqual([0, 1])
        expect(nearestOnGrid(0.9, 0.8)).toEqual([1, 1])
        expect(nearestOnGrid(3.8, 2.7)).toEqual([4, 3])
        expect(nearestOnGrid(-0.4, 0.1)).toEqual([0, 0])
        expect(nearestOnGrid(-0.7, 0.1)).toEqual([-1, 0])
    })
})

describe("cellOf", () => {
    for (const lattice of [threeLattice(COLS), warpedAt(COLS), warpedAt(40)]) {
        const name = lattice.warp === null ? `three's lattice at ${lattice.cols}` : `a warped, rotated lattice at ${lattice.cols}`
        const faces = latticeFaces(lattice)
        const positions = latticePositions(lattice)
        const ids = latticeIds(lattice)
        const spacing = 1.1 / lattice.cols

        it(`finds every lattice point in its own cell, on ${name}`, () => {
            for (let point = 0; point < latticeSize(lattice.cols); point++) {
                const found = cellOf(faces, lattice, ...pointOf(positions, point))
                if (found !== ids[point]) expect(found, `point ${point}`).toBe(ids[point])
            }
        })

        it(`keeps a point moved a third of the way to a neighbour in its cell, on ${name}`, () => {
            for (let point = 0; point < latticeSize(lattice.cols); point += 7) {
                const [x, y, z] = pointOf(positions, point)
                const side = Math.abs(x) < 0.9 ? [1, 0, 0] : [0, 1, 0]
                const across = [y * side[2] - z * side[1], z * side[0] - x * side[2], x * side[1] - y * side[0]]
                const step = spacing / 3 / Math.hypot(...across)
                const moved = [x + across[0] * step, y + across[1] * step, z + across[2] * step] as const
                expect(cellOf(faces, lattice, ...moved), `point ${point}`).toBe(ids[point])
            }
        })
    }
})

// Where the outline's corners are traced (scripts/generateBorderLines.mjs): the cells must meet there.
describe("where the ground's cells meet", () => {
    for (const lattice of [threeLattice(COLS), warpedAt(COLS), warpedAt(40)]) {
        const name = lattice.warp === null ? `three's lattice at ${lattice.cols}` : `a warped, rotated lattice at ${lattice.cols}`
        const {cols} = lattice
        const faces = latticeFaces(lattice)
        const positions = latticePositions(lattice)
        const ids = latticeIds(lattice)
        const triangles = latticeTriangles(lattice)
        const ofFace = faceIds(cols)
        const grid = new Int32Array(7)
        const at = new Float64Array(3)
        // A twentieth of the way from `from` to the lattice point `point`.
        const toward = (from: Float64Array, point: number) => {
            const [x, y, z] = pointOf(positions, point)
            return [0, 1, 2].map((k) => from[k] + (([x, y, z][k] - from[k]) / 20)) as [number, number, number]
        }

        it(`puts each triangle of latticeTriangles at its corners' (face, i, j), on ${name}`, () => {
            for (let t = 0; t < triangles.length / 3; t++) {
                triangleOnGrid(cols, t, grid)
                for (let k = 0; k < 3; k++) {
                    const id = canonicalId(cols, ofFace[grid[0]], grid[1 + 2 * k], grid[2 + 2 * k])
                    if (id !== ids[triangles[t * 3 + k]]) expect(id, `triangle ${t}, corner ${k}`).toBe(ids[triangles[t * 3 + k]])
                }
            }
        })

        it(`gives each lattice point its own position, on ${name}`, () => {
            for (let t = 0; t < triangles.length / 3; t += 5) {
                triangleOnGrid(cols, t, grid)
                gridDirection(lattice, grid[0], grid[1], grid[2], at)
                const [x, y, z] = pointOf(positions, triangles[t * 3])
                expect(Math.hypot(at[0] - x, at[1] - y, at[2] - z)).toBeLessThan(1e-7)
            }
        })

        it(`meets a triangle's three cells at its centroid on the face's grid, on ${name}`, () => {
            for (let t = 0; t < triangles.length / 3; t++) {
                triangleOnGrid(cols, t, grid)
                gridDirection(lattice, grid[0], (grid[1] + grid[3] + grid[5]) / 3, (grid[2] + grid[4] + grid[6]) / 3, at)
                for (let k = 0; k < 3; k++) {
                    const point = triangles[t * 3 + k]
                    const found = cellOf(faces, lattice, ...toward(at, point))
                    if (found !== ids[point]) expect(found, `triangle ${t}, corner ${k}`).toBe(ids[point])
                }
            }
        })

        it(`splits a lattice edge between its two cells at its middle on the face's grid, on ${name}`, () => {
            for (let t = 0; t < triangles.length / 3; t++) {
                triangleOnGrid(cols, t, grid)
                for (let k = 0; k < 3; k++) {
                    const l = (k + 1) % 3
                    gridDirection(lattice, grid[0], (grid[1 + 2 * k] + grid[1 + 2 * l]) / 2, (grid[2 + 2 * k] + grid[2 + 2 * l]) / 2, at)
                    for (const point of [triangles[t * 3 + k], triangles[t * 3 + l]]) {
                        const found = cellOf(faces, lattice, ...toward(at, point))
                        if (found !== ids[point]) expect(found, `triangle ${t}, edge ${k}`).toBe(ids[point])
                    }
                }
            }
        })
    }
})

describe("cellsOf", () => {
    const ids = latticeIds(COLS)
    const positions = latticePositions(COLS)
    const kept = Array.from({length: latticeSize(COLS)}, (_, point) => point).filter((point) => point % 3 !== 1)
    const tileIds = Uint32Array.from(kept, (point) => ids[point])

    it("shares the identity lookup when ids arrive in order, including across word boundaries", () => {
        const {texels, tiles} = cellsOf(Uint32Array.of(0, 3, 31, 32, 63, 90), warpedAt(COLS))
        expect(tiles).toBe(texels)
        expect([...tiles]).toEqual([0, 1, 2, 3, 4, 5])
    })

    it("keeps the inverse for an unordered subset, even on a canonical lattice", () => {
        const {texels, tiles} = cellsOf(Uint32Array.of(31, 63, 0, 90, 32), warpedAt(COLS))
        expect([...texels]).toEqual([1, 3, 0, 4, 2])
        expect([...tiles]).toEqual([2, 0, 4, 1, 3])
    })

    it("gives every tile its own texel, in canonical order", () => {
        const {texels} = cellsOf(tileIds, COLS)
        const byId = kept.map((point, tile) => ({id: ids[point], tile})).sort((a, b) => a.id - b.id)
        byId.forEach(({tile}, rank) => expect(texels[tile]).toBe(rank))
    })

    it("marks the tiles' ids and counts the tiles before each word", () => {
        const {words, texels, lattice} = cellsOf(tileIds, COLS)
        expect(lattice).toEqual(threeLattice(COLS))
        kept.forEach((point, tile) => {
            const id = ids[point]
            const word = Math.floor(id / IDS_PER_WORD)
            const bit = id % IDS_PER_WORD
            const bits = words[word * 2]
            expect((bits >>> bit) & 1).toBe(1)
            const below = bits & ((1 << bit) - 1)
            expect(words[word * 2 + 1] + popcount(below)).toBe(texels[tile])
        })
    })

    it("names the tile at each texel", () => {
        const {texels, tiles} = cellsOf(tileIds, COLS)
        texels.forEach((texel, tile) => expect(tiles[texel]).toBe(tile))
    })

    it("finds each tile at its own position, and nothing in a cell that is not a tile", () => {
        const cells = cellsOf(tileIds, COLS)
        const faces = latticeFaces(COLS)
        kept.forEach((point, tile) => expect(tileAt(cells, faces, ...pointOf(positions, point))).toBe(tile + 1))
        const sea = Array.from({length: latticeSize(COLS)}, (_, point) => point).filter((point) => point % 3 === 1)
        for (const point of sea) expect(tileAt(cells, faces, ...pointOf(positions, point)), `point ${point}`).toBeUndefined()
    })

    it("refuses two tiles in one cell", () => {
        expect(() => cellsOf(Uint32Array.from([4, 4]), COLS)).toThrow(/another tile/)
    })
})

describe("checkCells", () => {
    const ids = latticeIds(COLS)
    const positions = latticePositions(COLS)
    const kept = Array.from({length: latticeSize(COLS)}, (_, point) => point).filter((point) => point % 3 !== 1)
    const tileIds = Uint32Array.from(kept, (point) => ids[point])
    const tilePositions = Float32Array.from(kept.flatMap((point) => pointOf(positions, point)))

    it("passes tiles that each find their own cell", () => {
        expect(() => checkCells(tileIds, COLS, tilePositions)).not.toThrow()
    })

    it("refuses a tile whose position the inverse finds in another cell: the globe does not load", () => {
        const astray = Float32Array.from(tilePositions)
        astray.set(pointOf(positions, kept[1]), 0)
        expect(() => checkCells(tileIds, COLS, astray)).toThrow(/tile 1, point \d+, is found in the cell of point \d+/)
    })

    it("refuses a warped board read without its inverse: the warp moves a point by more than half a cell at 100", () => {
        const lattice = warpedAt(100)
        const every = Uint32Array.from({length: latticeSize(100)}, (_, id) => id)
        const warped = latticePositions(lattice)
        expect(() => checkCells(every, {...lattice, warp: null}, warped)).toThrow(/is found in the cell of/)
        expect(() => checkCells(every, lattice, warped)).not.toThrow()
    })
})

describe("the shipped boards", () => {
    for (const board of Object.values(BOARDS)) {
        it(`put each tile of ${board.name} in its own cell as the territory layer finds it`, () => {
            const bytes = readFileSync(`${STATIC}boards/${board.name}/${board.files.runs}`)
            const runs = decodeRuns(bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength))
            const {positions, ids} = tilesOf(board.lattice, runs, board.tiles)
            const faces = latticeFaces(board.lattice)

            let astray = 0
            for (let tile = 0; tile < board.tiles; tile++) {
                if (cellOf(faces, board.lattice, ...pointOf(positions, tile)) !== ids[tile]) astray++
            }
            expect(astray).toBe(0)
            const cells = cellsOf(ids, board.lattice)
            for (let tile = 0; tile < board.tiles; tile += 97) {
                expect(tileAt(cells, faces, ...pointOf(positions, tile)), `tile ${tile + 1}`).toBe(tile + 1)
            }
        }, 60_000)
    }
})

function popcount(bits: number): number {
    let count = 0
    for (let rest = bits >>> 0; rest; rest >>>= 1) count += rest & 1
    return count
}
