import {type Lattice, latticeNeighbours, walkLattice} from "@clickplanet/globe/domain/lattice.ts"
import {IDS_PER_WORD, type TileCells} from "@clickplanet/globe/domain/latticeCells.ts"

// Each tile's lattice point, in tile order, as `tilesOf` gives it: read back from the cells the page rebuilt.
export function tilePointsOf(cells: TileCells): Uint32Array {
    const points = new Uint32Array(cells.texels.length)
    walkLattice(cells.lattice, (point, _face, _i, _j, id) => {
        const word = Math.floor(id / IDS_PER_WORD)
        const bits = cells.words[word * 2]
        const bit = id % IDS_PER_WORD
        if (!((bits >>> bit) & 1)) return
        const texel = cells.words[word * 2 + 1] + bitsBelow(bits, bit)
        points[cells.tiles[texel]] = point
    })
    return points
}

function bitsBelow(bits: number, bit: number): number {
    let count = 0
    for (let below = 0; below < bit; below++) count += (bits >>> below) & 1
    return count
}

// The board's tiles as a take walks them: each tile's neighbours on the lattice, and the far end of each bridge it ends.
// The backend's ground.Touching. Tile t's are `to[at[t - 1]]` to `to[at[t]]`, by wire id.
export type TileGraph = {at: Uint32Array, to: Uint32Array}

export type Bridge = readonly [number, number]

// `points` is each tile's lattice point, in tile order.
export function tileGraph(lattice: Lattice, points: Uint32Array, bridges: readonly Bridge[]): TileGraph {
    const around = latticeNeighbours(lattice)
    const tileOf = new Uint32Array(around.at.length - 1)
    points.forEach((point, index) => {
        tileOf[point] = index + 1
    })
    const lists: number[][] = Array.from({length: points.length}, () => [])
    points.forEach((point, index) => {
        for (let k = around.at[point]; k < around.at[point + 1]; k++) {
            const tile = tileOf[around.to[k]]
            if (tile !== 0) lists[index].push(tile)
        }
    })
    for (const [a, b] of bridges) {
        if (a < 1 || b < 1 || a > lists.length || b > lists.length) continue
        lists[a - 1].push(b)
        lists[b - 1].push(a)
    }
    const at = new Uint32Array(lists.length + 1)
    lists.forEach((list, index) => {
        at[index + 1] = at[index] + list.length
    })
    const to = new Uint32Array(at[lists.length])
    lists.forEach((list, index) => to.set(list, at[index]))
    return {at, to}
}

// Whether a tile within steps of from passes the test, from itself 0 steps away: the backend's ground.Near.
export function near(graph: TileGraph, from: number, steps: number, test: (tile: number) => boolean): boolean {
    if (from < 1 || from >= graph.at.length) return false
    if (test(from)) return true
    const seen = new Set([from])
    let ring = [from]
    for (let step = 0; step < steps; step++) {
        const next: number[] = []
        for (const tile of ring) {
            for (let k = graph.at[tile - 1]; k < graph.at[tile]; k++) {
                const other = graph.to[k]
                if (seen.has(other)) continue
                if (test(other)) return true
                seen.add(other)
                next.push(other)
            }
        }
        ring = next
    }
    return false
}
