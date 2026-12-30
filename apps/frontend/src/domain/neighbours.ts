import {BoardScale, scaledLength} from "@clickplanet/globe/domain/boardScale.ts"

// On earth-1 the six around a tile are at most 0.0044 away on the globe of radius 1, the next ring at least 0.0048: as
// many of its own spacings on another board.
const REACH = 0.0046

export type NeighbourIndex = {heads: Uint32Array, next: Uint32Array}

// The grid covers a shell, so most of its volume is empty. Hash the cells into a power of two
// buckets. An even stride twice an odd number keeps the eight cells around a point in distinct
// buckets: the low bit distinguishes x, the next y for a given x, and the next z for a given x,y.
// More distant cells can share a bucket. The distance test below rejects all their points.
const STRIDE = 2 * 251

function bucket(x: number, y: number, z: number, mask: number): number {
    return (x + STRIDE * (y + STRIDE * z)) & mask
}

export function indexNeighbours(positions: ArrayLike<number>, scale: BoardScale): NeighbourIndex {
    const cell = 2 * scaledLength(REACH, scale)
    const count = Math.floor(positions.length / 3)
    const heads = new Uint32Array(2 ** Math.max(3, Math.floor(Math.log2(count))))
    const next = new Uint32Array(count)
    // Prepending in reverse preserves ascending tile order within each cell. Zero ends a list.
    for (let tile = count; tile > 0; tile--) {
        const at = (tile - 1) * 3
        const key = bucket(
            Math.floor((positions[at] + 1) / cell),
            Math.floor((positions[at + 1] + 1) / cell),
            Math.floor((positions[at + 2] + 1) / cell),
            heads.length - 1,
        )
        next[tile - 1] = heads[key]
        heads[key] = tile
    }
    return {heads, next}
}

// The tiles touching each tile, found in a grid of the positions.
export class Neighbours {
    private readonly reachSquared: number
    // Twice the reach: the tiles within reach of a point are in the two cells around it on each axis.
    private readonly cell: number

    // positions holds x, y, z per tile, tile id - 1 first, on the board scale is of.
    constructor(
        private readonly positions: ArrayLike<number>,
        scale: BoardScale,
        private readonly index: NeighbourIndex = indexNeighbours(positions, scale),
    ) {
        const reach = scaledLength(REACH, scale)
        this.reachSquared = reach * reach
        this.cell = 2 * reach
    }

    of(tile: number): number[] {
        const at = (tile - 1) * 3
        const x = this.positions[at], y = this.positions[at + 1], z = this.positions[at + 2]
        const ix = this.lowerCellOf(x), iy = this.lowerCellOf(y), iz = this.lowerCellOf(z)
        const near: number[] = []
        const {heads, next} = this.index
        for (let dx = 0; dx < 2; dx++) for (let dy = 0; dy < 2; dy++) for (let dz = 0; dz < 2; dz++) {
            const key = bucket(ix + dx, iy + dy, iz + dz, heads.length - 1)
            for (let other = heads[key]; other !== 0; other = next[other - 1]) {
                if (other === tile) continue
                const o = (other - 1) * 3
                const ox = this.positions[o] - x, oy = this.positions[o + 1] - y, oz = this.positions[o + 2] - z
                if (ox * ox + oy * oy + oz * oz <= this.reachSquared) near.push(other)
            }
        }
        return near
    }

    private lowerCellOf(coordinate: number): number {
        return Math.floor((coordinate + 1) / this.cell - 0.5)
    }
}
