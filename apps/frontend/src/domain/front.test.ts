import {describe, expect, it} from "vitest"
import {Front, frontRange} from "./front.ts"
import type {Adjacency} from "@clickplanet/globe/domain/bridges.ts"
import {acrossBridges, Bridges} from "@clickplanet/globe/domain/bridges.ts"

// Tiles 1 to 6 in a row along the equator, each touching the one before and the one after.
const ROW = 6

const row: Adjacency = {
    of: (tile) => [tile - 1, tile + 1].filter((next) => next >= 1 && next <= ROW),
}

function positionsOfRow(): Float32Array {
    const positions = new Float32Array(ROW * 3)
    for (let tile = 1; tile <= ROW; tile++) {
        const angle = tile * 0.1
        positions.set([Math.cos(angle), 0, Math.sin(angle)], (tile - 1) * 3)
    }
    return positions
}

function frontOf(owners: Map<number, string>, bridges?: Bridges): Front {
    return new Front(bridges ? acrossBridges(row, bridges) : row, (tile) => owners.get(tile), positionsOfRow())
}

describe("Front", () => {
    it("does not search a second ring for a capture or an enemy change away from the front", () => {
        const owners = new Map<number, string>()
        const visits: number[] = []
        const front = new Front({of: tile => { visits.push(tile); return row.of(tile) }}, tile => owners.get(tile), positionsOfRow())
        front.follow("fr")
        owners.set(2, "fr")
        owners.set(5, "de")
        expect(front.touch([2, 5])).toEqual({on: [1, 3], off: []})
        expect(visits).toEqual([2, 5])
    })

    it("keeps the same ordered changes for all combinations of captures and losses across a bridge", () => {
        const adjacency = acrossBridges(row, new Bridges([[1, 5]]))
        const order = [4, 6, 2, 1, 3, 5]
        for (let before = 0; before < 1 << ROW; before++) {
            for (let after = 0; after < 1 << ROW; after++) {
                let mask = before
                const held = (tile: number) => !!(mask & (1 << (tile - 1)))
                const front = new Front(adjacency, tile => held(tile) ? "fr" : "de", positionsOfRow())
                const was = new Set(front.follow("fr").on)
                const changed = order.filter(tile => !!((before ^ after) & (1 << (tile - 1))))
                mask = after
                const around = new Set(changed.flatMap(tile => [tile, ...adjacency.of(tile)]))
                const expected = {on: [] as number[], off: [] as number[]}
                for (const tile of around) {
                    const lit = !held(tile) && adjacency.of(tile).some(held)
                    if (lit !== was.has(tile)) (lit ? expected.on : expected.off).push(tile)
                }
                expect(front.touch(changed), `${before} to ${after}`).toEqual(expected)
            }
        }
    })

    it("uses the prepared frontier in tile order, checking neighbours across range boundaries", () => {
        const owners = new Map([[2, "fr"], [3, "fr"], [4, "fr"], [5, "fr"]])
        const first = frontRange(row, {start: 1, held: Uint8Array.of(0, 1, 1)})
        const last = frontRange(row, {start: 4, held: Uint8Array.of(1, 1, 0)})
        const prepared = new Map([[4, last], [1, first]])
        expect([...first.adjacent]).toEqual([1, 4])
        const adjacency = {of: () => { throw new Error("already prepared") }}
        const front = new Front(adjacency, tile => owners.get(tile), positionsOfRow())
        expect(front.follow("fr", prepared)).toEqual({on: [1, 6], off: []})
    })

    it("recomputes stale and missing ranges, including after a flag change", () => {
        const owners = new Map([[2, "fr"], [3, "de"], [4, "de"], [5, "fr"]])
        const prepared = new Map([[1, frontRange(row, {start: 1, held: Uint8Array.of(0, 1, 1)})]])
        const front = frontOf(owners), full = frontOf(owners)
        expect(front.follow("fr", prepared)).toEqual(full.follow("fr"))
        expect(front.follow("de", prepared)).toEqual(full.follow("de"))
        owners.set(3, "fr")
        expect(front.touch([3])).toEqual(full.touch([3]))
    })

    it("lights the tiles touching the flag's land that the flag does not hold, enemy or free", () => {
        const owners = new Map([[2, "de"], [3, "fr"], [4, "fr"], [5, "de"]])

        const {on, off} = frontOf(owners).follow("fr")

        expect(on.sort()).toEqual([2, 5])
        expect(off).toEqual([])
    })

    it("lights nothing for a flag that holds no tile", () => {
        expect(frontOf(new Map([[2, "de"]])).follow("fr").on).toEqual([])
    })

    it("moves the front when the flag takes a tile on it", () => {
        const owners = new Map([[3, "fr"]])
        const front = frontOf(owners)
        front.follow("fr")

        owners.set(4, "fr")
        const {on, off} = front.touch([4])

        expect(on).toEqual([5])
        expect(off).toEqual([4])
    })

    it("puts out the front of land the flag lost", () => {
        const owners = new Map([[3, "fr"]])
        const front = frontOf(owners)
        front.follow("fr")

        owners.set(3, "de")
        const {on, off} = front.touch([3])

        expect(on).toEqual([])
        expect(off.sort()).toEqual([2, 4])
    })

    it("hands back what to put out and to light when the player changes flag", () => {
        const owners = new Map([[2, "fr"], [5, "de"]])
        const front = frontOf(owners)
        front.follow("fr")

        const {on, off} = front.follow("de")

        expect(on.sort()).toEqual([4, 6])
        expect(off.sort()).toEqual([1, 3])
    })

    it("follows nothing before a flag is given", () => {
        expect(frontOf(new Map([[3, "fr"]])).touch([3])).toEqual({on: [], off: []})
    })

    it("finds the lit tile nearest a point", () => {
        const owners = new Map([[3, "fr"]])
        const front = frontOf(owners)
        front.follow("fr")

        expect(front.nearestTo({x: Math.cos(0.6), y: 0, z: Math.sin(0.6)})).toBe(4)
        expect(front.nearestTo({x: Math.cos(0.1), y: 0, z: Math.sin(0.1)})).toBe(2)
    })
})

describe("Front across bridges", () => {
    it("lights the far end of a bridge from the flag's land, as well as its land's edge", () => {
        const front = frontOf(new Map([[1, "fr"]]), new Bridges([[1, 6]]))

        expect(front.follow("fr").on.sort()).toEqual([2, 6])
    })

    it("lights a bridge's far end when the flag takes its near end, and puts it out when it loses it", () => {
        const owners = new Map([[2, "fr"]])
        const front = frontOf(owners, new Bridges([[1, 6]]))
        front.follow("fr")

        owners.set(1, "fr")
        expect(front.touch([1])).toEqual({on: [6], off: [1]})

        owners.set(1, "de")
        expect(front.touch([1])).toEqual({on: [1], off: [6]})
    })

    it("crosses a bridge both ways", () => {
        const front = frontOf(new Map([[6, "fr"]]), new Bridges([[1, 6]]))

        expect(front.follow("fr").on.sort()).toEqual([1, 5])
    })

    it("keeps a far end lit while the flag holds another tile that leads to it", () => {
        const owners = new Map([[1, "fr"], [3, "fr"]])
        const front = frontOf(owners, new Bridges([[1, 6], [3, 6]]))
        front.follow("fr")

        owners.set(1, "de")
        front.touch([1])

        expect(front.reaches(6)).toBe(true)
        expect(front.reaches(1)).toBe(false)
    })

    it("reaches the flag's own tiles and the lit ones, and nothing else", () => {
        const front = frontOf(new Map([[1, "fr"]]), new Bridges([[1, 6]]))
        expect(front.reaches(1)).toBe(false)

        front.follow("fr")

        expect([1, 2, 3, 4, 5, 6].filter((tile) => front.reaches(tile))).toEqual([1, 2, 6])
    })

    it("puts out every lit tile when dropped, and reaches nothing after", () => {
        const front = frontOf(new Map([[1, "fr"]]), new Bridges([[1, 6]]))
        front.follow("fr")

        const {on, off} = front.drop()

        expect(on).toEqual([])
        expect(off.sort()).toEqual([2, 6])
        expect(front.reaches(2)).toBe(false)
    })

    it("faces a point when a lit tile is on its side of the globe", () => {
        const front = frontOf(new Map([[3, "fr"]]))
        front.follow("fr")

        expect(front.facing({x: 1, y: 0, z: 0})).toBe(true)
        expect(front.facing({x: -1, y: 0, z: 0})).toBe(false)
    })
})
