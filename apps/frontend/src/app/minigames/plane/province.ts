import * as THREE from "three"
import {cellOf, latticeFaces} from "@clickplanet/globe/domain/latticeCells.ts"
import type {Lattice} from "@clickplanet/globe/domain/lattice.ts"

export type Grid = {
    centre: {x: number, y: number, z: number}
    unit: number
    cols: number
    rows: number
    x0: number
    y0: number
    cells: readonly number[]
}

export type Terrain = {lattice: Lattice, kinds: Uint8Array}

export class Province {
    readonly cols: number
    readonly rows: number
    readonly x0: number
    readonly y0: number
    readonly s = 1
    readonly h = Math.sqrt(3) / 2
    readonly kind: Uint8Array
    readonly tileOf: Int32Array
    readonly cells: Int32Array
    readonly xs: Float32Array
    readonly ys: Float32Array
    readonly count: number
    readonly minX: number
    readonly maxX: number
    readonly minY: number
    readonly maxY: number

    constructor(grid: Grid, terrain: Terrain) {
        this.cols = grid.cols
        this.rows = grid.rows
        this.x0 = grid.x0
        this.y0 = grid.y0
        const total = this.cols * this.rows
        this.kind = kindsOf(grid, terrain, (at) => this.cellX(at % this.cols, Math.floor(at / this.cols)), (at) => this.y0 + Math.floor(at / this.cols) * this.h)
        this.tileOf = new Int32Array(total).fill(-1)
        this.cells = Int32Array.from(grid.cells)
        this.count = this.cells.length
        this.xs = new Float32Array(this.count)
        this.ys = new Float32Array(this.count)
        let minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity
        this.cells.forEach((at, k) => {
            this.tileOf[at] = k
            const x = this.cellX(at % this.cols, Math.floor(at / this.cols))
            const y = this.y0 + Math.floor(at / this.cols) * this.h
            this.xs[k] = x
            this.ys[k] = y
            minX = Math.min(minX, x)
            maxX = Math.max(maxX, x)
            minY = Math.min(minY, y)
            maxY = Math.max(maxY, y)
        })
        this.minX = minX
        this.maxX = maxX
        this.minY = minY
        this.maxY = maxY
    }

    cellX(i: number, j: number): number {
        return this.x0 + (i + 0.5 * (j & 1)) * this.s
    }

    cellAt(x: number, y: number): number {
        const j0 = Math.floor((y - this.y0) / this.h)
        let best = -1, bestD = Infinity
        for (let j = j0; j <= j0 + 1; j++) {
            if (j < 0 || j >= this.rows) continue
            const i = Math.round((x - this.x0) / this.s - 0.5 * (j & 1))
            if (i < 0 || i >= this.cols) continue
            const d = (this.cellX(i, j) - x) ** 2 + (this.y0 + j * this.h - y) ** 2
            if (d < bestD) {
                bestD = d
                best = j * this.cols + i
            }
        }
        return best
    }

    tileAt(x: number, y: number): number {
        const cell = this.cellAt(x, y)
        return cell < 0 ? -1 : this.tileOf[cell]
    }

    tilesWithin(x: number, y: number, r: number, out: number[]): number[] {
        out.length = 0
        const r2 = r * r
        const jFrom = Math.max(0, Math.floor((y - r - this.y0) / this.h))
        const jTo = Math.min(this.rows - 1, Math.ceil((y + r - this.y0) / this.h))
        for (let j = jFrom; j <= jTo; j++) {
            const cy = this.y0 + j * this.h
            const shift = 0.5 * (j & 1)
            const iFrom = Math.max(0, Math.floor((x - r - this.x0) / this.s - shift))
            const iTo = Math.min(this.cols - 1, Math.ceil((x + r - this.x0) / this.s - shift))
            for (let i = iFrom; i <= iTo; i++) {
                const tile = this.tileOf[j * this.cols + i]
                if (tile < 0) continue
                if ((this.x0 + (i + shift) * this.s - x) ** 2 + (cy - y) ** 2 <= r2) out.push(tile)
            }
        }
        return out
    }
}

function kindsOf(grid: Grid, terrain: Terrain, xOf: (at: number) => number, yOf: (at: number) => number): Uint8Array {
    const centre = new THREE.Vector3(grid.centre.x, grid.centre.y, grid.centre.z).normalize()
    const pole = new THREE.Vector3(0, 1, 0)
    const north = pole.clone().addScaledVector(centre, -pole.dot(centre)).normalize()
    const east = new THREE.Vector3().crossVectors(north, centre).normalize()
    const faces = latticeFaces(terrain.lattice)
    const p = new THREE.Vector3()
    const kinds = new Uint8Array(grid.cols * grid.rows)
    for (let at = 0; at < kinds.length; at++) {
        p.copy(centre).addScaledVector(east, xOf(at) * grid.unit).addScaledVector(north, yOf(at) * grid.unit).normalize()
        kinds[at] = terrain.kinds[cellOf(faces, terrain.lattice, p.x, p.y, p.z)]
    }
    return kinds
}
