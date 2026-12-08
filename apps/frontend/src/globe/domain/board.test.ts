import {readdirSync, readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"
import {describe, expect, it, vi} from "vitest"
import {BOARDS} from "../../app/viewer/boardsAsset.ts"
import {decodeRuns, encodeRuns, type Lattice, rebuildTiles, runsOf, tilesOf} from "@clickplanet/globe/domain/board.ts"
import {latticeIds, latticePositions, latticeSize, positionsHash} from "@clickplanet/globe/domain/lattice.ts"
import {checkCells} from "@clickplanet/globe/domain/latticeCells.ts"

vi.mock("@clickplanet/globe/domain/latticeCells.ts", async (original) => {
    const cells = await original<typeof import("@clickplanet/globe/domain/latticeCells.ts")>()
    return {...cells, checkCells: vi.fn(cells.checkCells)}
})

const STATIC = fileURLToPath(new URL("../../../static/", import.meta.url))
const MAP = fileURLToPath(new URL("../../../../../map/", import.meta.url))

const lattice = (cols: number): Lattice => ({cols, warp: null, corners: null, order: "three"})

function bytesOf(path: string): ArrayBuffer {
    const bytes = readFileSync(path)
    return bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength)
}

describe("the shipped boards", () => {
    it("are every board in /map", () => {
        expect(Object.keys(BOARDS).sort()).toEqual(readdirSync(`${MAP}boards`).sort())
    })

    for (const board of Object.values(BOARDS)) {
        const directory = `${STATIC}boards/${board.name}/`

        it(`rebuild the positions ${board.name}'s manifest hashes`, () => {
            const {positions, hash} = rebuildTiles(board.lattice, board.tiles, bytesOf(directory + board.files.runs), board.positionsHash)
            expect(positions.length).toBe(board.tiles * 3)
            expect(hash).toBe(board.positionsHash)
            expect(positionsHash(positions)).toBe(board.positionsHash)
        })

        it(`are the page's copy of /map's ${board.name}, served where the page fetches it`, () => {
            const manifest = readdirSync(directory).filter((name) => /^board-[0-9a-f]{8}\.json$/.test(name))
            expect(manifest).toHaveLength(1)
            const {name, files} = JSON.parse(readFileSync(directory + manifest[0], "utf8"))
            expect(name).toBe(board.name)
            expect(files).toEqual(board.files)
            for (const [kind, file] of Object.entries(board.files)) {
                expect(board.urls[kind as keyof typeof board.urls]).toBe(`/static/boards/${board.name}/${file}`)
                expect(readFileSync(directory + file).equals(readFileSync(`${MAP}boards/${board.name}/${file}`)), file).toBe(true)
            }
        })
    }
})

describe("tilesOf", () => {
    const cols = 5
    const ids = latticeIds(cols)
    const all = latticePositions(cols)
    const kept = [3, 4, 5, 17, 40, 41]
    const runs = runsOf(kept.map((point) => ids[point]))

    it("keeps the points the runs hold, in three's order, with their canonical ids", () => {
        const tiles = tilesOf(lattice(cols), runs, kept.length)

        expect(Array.from(tiles.points)).toEqual(kept)
        expect(Array.from(tiles.ids)).toEqual(kept.map((point) => ids[point]))
        kept.forEach((point, tile) => {
            expect(Array.from(tiles.positions.subarray(tile * 3, tile * 3 + 3))).toEqual(Array.from(all.subarray(point * 3, point * 3 + 3)))
        })
    })

    it("refuses runs that hold another number of tiles than the board says", () => {
        expect(() => tilesOf(lattice(cols), runs, kept.length - 1)).toThrow(/more than/)
        expect(() => tilesOf(lattice(cols), runs, kept.length + 1)).toThrow(/the board says/)
    })

    it("refuses a run past the lattice", () => {
        expect(() => tilesOf(lattice(cols), [[0, latticeSize(cols)]], 1)).toThrow(/past the lattice/)
    })

    it("refuses an order no lattice has", () => {
        expect(() => tilesOf({...lattice(cols), order: "spiral"} as unknown as Lattice, runs, kept.length)).toThrow(/order spiral/)
    })

    it("numbers a canonical board's tiles in canonical order, each at its warped and rotated position", () => {
        const shape: Lattice = {...BOARDS["earth-2"].lattice, cols}
        const tiles = tilesOf(shape, runs, kept.length)
        const all = latticePositions(shape)
        const sorted = kept.map((point) => ids[point]).sort((a, b) => a - b)

        expect(Array.from(tiles.ids)).toEqual(sorted)
        expect(Array.from(tiles.points)).toEqual(sorted)
        sorted.forEach((id, tile) => {
            expect(Array.from(tiles.positions.subarray(tile * 3, tile * 3 + 3))).toEqual(Array.from(all.subarray(id * 3, id * 3 + 3)))
        })
    })
})

describe("rebuildTiles", () => {
    it("hands back the cells of the tiles it rebuilt, and their hash", () => {
        const cols = 5
        const ids = latticeIds(cols)
        const kept = [0, 2, 9, 60]
        const runs = encodeRuns(runsOf(kept.map((point) => ids[point])))

        const {positions, cells, hash} = rebuildTiles(lattice(cols), kept.length, runs, 0)

        expect(hash).toBe(positionsHash(positions))
        expect(cells.lattice).toEqual(lattice(cols))
        expect(cells.texels.length).toBe(kept.length)
    })

    it("checks every tile's cell only when the positions hash to another than the manifest's", () => {
        const cols = 5
        const ids = latticeIds(cols)
        const runs = encodeRuns(runsOf(ids))
        vi.mocked(checkCells).mockClear()

        const {hash} = rebuildTiles(lattice(cols), ids.length, runs, 0)
        expect(checkCells).toHaveBeenCalledTimes(1)

        vi.mocked(checkCells).mockClear()
        rebuildTiles(lattice(cols), ids.length, runs, hash)
        expect(checkCells).not.toHaveBeenCalled()
    })
})

describe("runsOf", () => {
    it("joins ids side by side, in any order given", () => {
        expect(runsOf([7, 3, 4, 5, 9, 10])).toEqual([[3, 5], [7, 7], [9, 10]])
    })

    it("refuses an id twice", () => {
        expect(() => runsOf([1, 2, 2])).toThrow(/twice/)
    })
})

describe("encodeRuns and decodeRuns", () => {
    const runs = [[0, 0], [2, 9], [2 ** 32 + 5, 2 ** 33]] as const

    it("round-trip, ids past 32 bits included", () => {
        expect(decodeRuns(encodeRuns(runs))).toEqual(runs)
    })

    it("write the header and 16 bytes a run", () => {
        const buffer = encodeRuns(runs)
        const view = new DataView(buffer)
        expect(buffer.byteLength).toBe(12 + 16 * runs.length)
        expect(String.fromCharCode(...new Uint8Array(buffer, 0, 4))).toBe("CPRN")
        expect([view.getUint32(4, true), view.getUint32(8, true)]).toEqual([1, runs.length])
    })

    it("refuse a file that is not runs", () => {
        const buffer = encodeRuns(runs)
        new DataView(buffer).setUint8(0, 0)
        expect(() => decodeRuns(buffer)).toThrow(/not a runs file/)
    })

    it("refuse another format version", () => {
        const buffer = encodeRuns(runs)
        new DataView(buffer).setUint32(4, 2, true)
        expect(() => decodeRuns(buffer)).toThrow(/version 2/)
    })

    it("refuse a truncated file", () => {
        const buffer = encodeRuns(runs)
        expect(() => decodeRuns(buffer.slice(0, buffer.byteLength - 1))).toThrow(/size mismatch/)
        expect(() => decodeRuns(buffer.slice(0, 11))).toThrow(/truncated/)
    })

    it("refuse runs out of order or overlapping", () => {
        expect(() => encodeRuns([[5, 6], [1, 2]])).toThrow(/not after/)
        expect(() => encodeRuns([[1, 4], [4, 6]])).toThrow(/not after/)
        expect(() => encodeRuns([[3, 2]])).toThrow(/not a range/)
    })
})
