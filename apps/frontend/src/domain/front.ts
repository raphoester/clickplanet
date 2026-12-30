import {dot, Point, pointOf} from "./clip/geometry.ts"
import type {Adjacency} from "@clickplanet/globe/domain/bridges.ts"

export type FrontChanges = {on: number[], off: number[]}

const NONE: FrontChanges = {on: [], off: []}

export type HeldRange = {start: number, held: Uint8Array}
export type FrontRange = HeldRange & {adjacent: Uint32Array}

// Keep the candidates in the same order as follow. Outside this batch ownership is still
// unknown, so a candidate across a batch boundary must stay until the final check.
export function frontRange(adjacency: Adjacency, {start, held}: HeldRange): FrontRange {
    const adjacent: number[] = []
    for (let i = 0; i < held.length; i++) {
        if (!held[i]) continue
        for (const next of adjacency.of(start + i)) {
            if (!held[next - start]) adjacent.push(next)
        }
    }
    return {start, held, adjacent: Uint32Array.from(adjacent)}
}

// The tiles a flag can push into: not its own, and touching one of its own. An adjacency built `acrossBridges` touches
// the far end of each bridge too.
export class Front {
    private flag: string | undefined
    private readonly lit = new Set<number>()

    // positions holds x, y, z per tile, tile id - 1 first.
    constructor(
        private readonly adjacency: Adjacency,
        private readonly ownerOf: (tile: number) => string | undefined,
        private readonly positions: ArrayLike<number>,
    ) {}

    follow(flag: string, prepared?: ReadonlyMap<number, FrontRange>): FrontChanges {
        const off = [...this.lit]
        this.forget()
        this.flag = flag
        for (let tile = 1; tile * 3 <= this.positions.length; tile++) {
            const batch = prepared?.get(tile)
            // Clicks, ghosts or a change of flag may have overtaken the worker. Use a range
            // only if all its membership bits still agree with the live board.
            if (batch && this.matches(flag, batch)) {
                for (const next of batch.adjacent) {
                    if (this.ownerOf(next) !== flag) this.lit.add(next)
                }
                tile += batch.held.length - 1
                continue
            }
            if (this.ownerOf(tile) !== flag) continue
            for (const next of this.adjacency.of(tile)) {
                if (this.ownerOf(next) !== flag) this.lit.add(next)
            }
        }
        return {on: [...this.lit], off: off.filter((tile) => !this.lit.has(tile))}
    }

    private matches(flag: string, {start, held}: HeldRange): boolean {
        for (let i = 0; i < held.length; i++) {
            if ((this.ownerOf(start + i) === flag) !== (held[i] !== 0)) return false
        }
        return held.length > 0
    }

    touch(tiles: readonly number[]): FrontChanges {
        const flag = this.flag
        if (flag === undefined || tiles.length === 0) return NONE
        // A newly held tile lights every unheld neighbour. A loss can only put neighbours
        // out. Keep the visit order, and look one ring farther only for lights in doubt.
        const around = new Map<number, boolean | undefined>()
        for (const tile of tiles) {
            const neighbours = this.adjacency.of(tile)
            const held = this.ownerOf(tile) === flag
            around.set(tile, !held && neighbours.some(next => this.ownerOf(next) === flag))
            for (const next of neighbours) {
                if (held) around.set(next, this.ownerOf(next) !== flag)
                else if (!around.has(next)) around.set(next, undefined)
            }
        }

        const changes: FrontChanges = {on: [], off: []}
        for (const [tile, known] of around) {
            const was = this.lit.has(tile)
            const lit = known ?? (was && this.onFront(tile, flag))
            if (lit === was) continue
            if (lit) {
                this.lit.add(tile)
                changes.on.push(tile)
            } else {
                this.lit.delete(tile)
                changes.off.push(tile)
            }
        }
        return changes
    }

    // A tile the flag holds, or one it can push into.
    reaches(tile: number): boolean {
        return this.flag !== undefined && (this.ownerOf(tile) === this.flag || this.lit.has(tile))
    }

    drop(): FrontChanges {
        const off = [...this.lit]
        this.forget()
        this.flag = undefined
        return {on: [], off}
    }

    nearestTo(point: Point, passes: (tile: number) => boolean = () => true): number | undefined {
        let nearest: number | undefined
        let closest = -Infinity
        for (const tile of this.lit) {
            if (!passes(tile)) continue
            const along = dot(pointOf(this.positions, tile), point)
            if (along > closest) {
                closest = along
                nearest = tile
            }
        }
        return nearest
    }

    facing(point: Point): boolean {
        for (const tile of this.lit) {
            if (dot(pointOf(this.positions, tile), point) > 0) return true
        }
        return false
    }

    private onFront(tile: number, flag: string): boolean {
        if (this.ownerOf(tile) === flag) return false
        return this.adjacency.of(tile).some((next) => this.ownerOf(next) === flag)
    }

    private forget() {
        this.lit.clear()
    }
}
