import * as THREE from "three"
import type {World} from "./world.ts"

export const CHOICES = [
    {id: 55, name: "Brittany and Pays de la Loire", size: "Small", country: "fr", tiles: 402},
    {id: 173, name: "Ohio", size: "Medium", country: "us", tiles: 728},
    {id: 181, name: "Iowa", size: "Big", country: "us", tiles: 989},
] as const

export type Choice = (typeof CHOICES)[number]

const TOUCH = 1.4
const MARGIN = 60
const COUNT_SLACK = 0.04
export const STEPS: readonly (readonly [number, number])[] = [[1, 0], [0, 1], [-1, 1], [-1, 0], [0, -1], [1, -1]]

export type Ground = {
    count: number
    xs: Float32Array
    ys: Float32Array
    kinds: Uint8Array
    tile: Int32Array
    walls: Uint8Array
    points: Int32Array
}

export type GridSource = {
    centre: {x: number, y: number, z: number}
    unit: number
    cols: number
    rows: number
    x0: number
    y0: number
    cells: readonly number[]
}

type Lattice = {
    unit?: number
    angle: number
    originX: number
    originY: number
    aMin: number
    aMax: number
    bMin: number
    bMax: number
    sample: (a: number, b: number, x: number, y: number) => {kind: number, inside: boolean} | undefined
    largestOnly: boolean
    rank?: (a: number, b: number) => number
}

export function provinceFor(world: World, choice: Choice, players: number, tilesPerPlayer: number): Province {
    const target = players * tilesPerPlayer
    let density = Math.sqrt(target / choice.tiles)
    let province = new Province(worldLattice(world, choice, density))
    for (let k = 0; k < 2 && Math.abs(province.count / target - 1) > COUNT_SLACK; k++) {
        density *= Math.sqrt(target / province.count)
        province = new Province(worldLattice(world, choice, density))
    }
    return province
}

export function provinceOfGrid(grid: GridSource, kindAt: (x: number, y: number, z: number) => number): Province {
    const centre = new THREE.Vector3(grid.centre.x, grid.centre.y, grid.centre.z).normalize()
    const {north, east} = frameOf(centre)
    const tiles = new Map(grid.cells.map((cell, k) => [cell, k]))
    const sphere = new THREE.Vector3()
    return new Province({
        angle: 0, unit: grid.unit,
        originX: grid.x0,
        originY: grid.y0,
        aMin: -Math.floor((grid.rows - 1) / 2),
        aMax: grid.cols - 1,
        bMin: 0,
        bMax: grid.rows - 1,
        sample: (a, b, x, y) => {
            const i = a + Math.floor(b / 2)
            if (i < 0 || i >= grid.cols) return undefined
            sphere.copy(centre).addScaledVector(east, x * grid.unit).addScaledVector(north, y * grid.unit).normalize()
            return {kind: kindAt(sphere.x, sphere.y, sphere.z), inside: tiles.has(b * grid.cols + i)}
        },
        largestOnly: false,
        rank: (a, b) => tiles.get(b * grid.cols + a + Math.floor(b / 2)) ?? 0,
    })
}

function frameOf(centre: THREE.Vector3): {north: THREE.Vector3, east: THREE.Vector3} {
    const pole = new THREE.Vector3(0, 1, 0)
    const north = pole.clone().addScaledVector(centre, -pole.dot(centre)).normalize()
    const east = new THREE.Vector3().crossVectors(north, centre).normalize()
    return {north, east}
}

function worldLattice(world: World, choice: Choice, density: number): Lattice {
    const named = world.names[String(choice.id)]
    if (named !== choice.name) throw new Error(`province ${choice.id} is "${named}", not "${choice.name}"`)
    const {province, frames} = world.provinces
    const centre = new THREE.Vector3(frames[choice.id * 5], frames[choice.id * 5 + 1], frames[choice.id * 5 + 2]).normalize()
    const {north, east} = frameOf(centre)
    const spacing = world.spacing

    const all: number[] = []
    for (let t = 0; t < province.length; t++) if (province[t] === choice.id) all.push(t + 1)
    const p = new THREE.Vector3()
    const flat = all.map((id) => {
        const at = (id - 1) * 3
        p.set(world.positions[at], world.positions[at + 1], world.positions[at + 2]).normalize()
        const d = p.dot(centre)
        return {id, x: p.dot(east) / d / spacing, y: p.dot(north) / d / spacing}
    })
    const kept = largestPiece(flat)
    const keptIds = new Set(kept.map((t) => t.id))
    const angle = latticeAngleOf(kept)
    const axes = axesOf(angle)
    let wMinX = Infinity, wMaxX = -Infinity, wMinY = Infinity, wMaxY = -Infinity
    for (const t of kept) {
        wMinX = Math.min(wMinX, t.x * density)
        wMaxX = Math.max(wMaxX, t.x * density)
        wMinY = Math.min(wMinY, t.y * density)
        wMaxY = Math.max(wMaxY, t.y * density)
    }
    const lowX = wMinX - MARGIN, highX = wMaxX + MARGIN, lowY = wMinY - MARGIN, highY = wMaxY + MARGIN
    let aMin = Infinity, aMax = -Infinity, bMin = Infinity, bMax = -Infinity
    for (const [x, y] of [[lowX, lowY], [lowX, highY], [highX, lowY], [highX, highY]]) {
        const [a, b] = axialOf(axes, x, y)
        aMin = Math.min(aMin, Math.floor(a))
        aMax = Math.max(aMax, Math.ceil(a))
        bMin = Math.min(bMin, Math.floor(b))
        bMax = Math.max(bMax, Math.ceil(b))
    }
    const sphere = new THREE.Vector3()
    return {
        angle, unit: spacing / density, originX: 0, originY: 0, aMin, aMax, bMin, bMax, largestOnly: true,
        sample: (_a, _b, x, y) => {
            if (x < lowX || x > highX || y < lowY || y > highY) return undefined
            sphere.copy(centre)
                .addScaledVector(east, x / density * spacing)
                .addScaledVector(north, y / density * spacing)
                .normalize()
            return {kind: world.kindAt(sphere.x, sphere.y, sphere.z), inside: keptIds.has(world.tileAt(sphere.x, sphere.y, sphere.z))}
        },
    }
}

type Axes = {ax: number, ay: number, bx: number, by: number}

function axesOf(angle: number): Axes {
    return {ax: Math.cos(angle), ay: Math.sin(angle), bx: Math.cos(angle + Math.PI / 3), by: Math.sin(angle + Math.PI / 3)}
}

function axialOf({ax, ay, bx, by}: Axes, x: number, y: number): [number, number] {
    const det = ax * by - bx * ay
    return [(x * by - y * bx) / det, (ax * y - ay * x) / det]
}

export class Province {
    // Length of one tile step on the tangent plane of the unit globe.
    readonly unit: number
    readonly count: number
    readonly xs: Float64Array
    readonly ys: Float64Array
    readonly minX: number
    readonly maxX: number
    readonly minY: number
    readonly maxY: number
    readonly first: Int32Array
    readonly neighbours: Int32Array
    readonly edge: Uint8Array
    readonly depth: Int32Array
    readonly latticeAngle: number
    readonly ground: Ground
    readonly spanA: number
    readonly spanB: number
    readonly pointOf: Int32Array
    private readonly axes: Axes
    private readonly originX: number
    private readonly originY: number
    private readonly aMin: number
    private readonly bMin: number
    private readonly tileOfPoint: Int32Array

    constructor(lattice: Lattice) {
        const {angle, aMin, aMax, bMin, bMax} = lattice
        this.latticeAngle = angle
        this.unit = lattice.unit ?? 0
        this.axes = axesOf(angle)
        this.originX = lattice.originX
        this.originY = lattice.originY
        this.aMin = aMin
        this.bMin = bMin
        this.spanA = aMax - aMin + 1
        this.spanB = bMax - bMin + 1
        const {ax, ay, bx, by} = this.axes

        const pointCount = this.spanA * this.spanB
        const groundOf = new Int32Array(pointCount).fill(-1)
        const inside = new Uint8Array(pointCount)
        const gx: number[] = [], gy: number[] = [], gk: number[] = [], gp: number[] = []
        for (let a = aMin; a <= aMax; a++) {
            for (let b = bMin; b <= bMax; b++) {
                const x = this.originX + a * ax + b * bx, y = this.originY + a * ay + b * by
                const sampled = lattice.sample(a, b, x, y)
                if (!sampled) continue
                const point = (a - aMin) * this.spanB + (b - bMin)
                groundOf[point] = gx.length
                gx.push(x)
                gy.push(y)
                gk.push(sampled.kind)
                gp.push(point)
                if (sampled.inside) inside[point] = 1
            }
        }

        const piece = lattice.largestOnly ? this.largestPointPiece(inside) : inside
        this.tileOfPoint = new Int32Array(pointCount).fill(-1)
        const tilePoints: number[] = []
        for (let point = 0; point < pointCount; point++) if (piece[point]) tilePoints.push(point)
        if (lattice.rank) {
            const rank = lattice.rank
            const ranks = new Map(tilePoints.map((point) => [point, rank(aMin + Math.floor(point / this.spanB), bMin + point % this.spanB)]))
            tilePoints.sort((a, b) => ranks.get(a)! - ranks.get(b)!)
        }
        tilePoints.forEach((point, k) => this.tileOfPoint[point] = k)
        this.count = tilePoints.length
        this.pointOf = Int32Array.from(tilePoints)
        this.xs = new Float64Array(this.count)
        this.ys = new Float64Array(this.count)
        let minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity
        tilePoints.forEach((point, i) => {
            const g = groundOf[point]
            this.xs[i] = gx[g]
            this.ys[i] = gy[g]
            minX = Math.min(minX, gx[g])
            maxX = Math.max(maxX, gx[g])
            minY = Math.min(minY, gy[g])
            maxY = Math.max(maxY, gy[g])
        })
        this.minX = minX
        this.maxX = maxX
        this.minY = minY
        this.maxY = maxY

        const first = new Int32Array(this.count + 1)
        const list: number[] = []
        const walls = new Uint8Array(gx.length)
        tilePoints.forEach((point, i) => {
            first[i] = list.length
            const a = Math.floor(point / this.spanB), b = point % this.spanB
            STEPS.forEach(([da, db], k) => {
                const j = this.tileOfCell(a + da, b + db)
                if (j >= 0) list.push(j)
                else walls[groundOf[point]] |= 1 << k
            })
        })
        first[this.count] = list.length
        this.first = first
        this.neighbours = Int32Array.from(list)
        this.edge = this.outerEdge(tilePoints)
        this.depth = this.depthFromWalls()

        const tile = new Int32Array(gx.length).fill(-1)
        tilePoints.forEach((point, i) => tile[groundOf[point]] = i)
        this.ground = {
            count: gx.length,
            xs: Float32Array.from(gx),
            ys: Float32Array.from(gy),
            kinds: Uint8Array.from(gk),
            tile,
            walls,
            points: Int32Array.from(gp),
        }
    }

    above(x: number, y: number, h: number, out: THREE.Vector3): THREE.Vector3 {
        return out.set(x, y, h)
    }

    tileAt(x: number, y: number): number {
        const [fa, fb] = this.axial(x, y)
        const [a, b] = roundAxial(fa, fb)
        return this.tileOfCell(a - this.aMin, b - this.bMin)
    }

    tilesWithin(x: number, y: number, r: number, out: number[]): number[] {
        out.length = 0
        const [fa, fb] = this.axial(x, y)
        const reach = Math.ceil(r / 0.866) + 1
        const r2 = r * r
        for (let a = Math.floor(fa) - reach; a <= Math.ceil(fa) + reach; a++) {
            for (let b = Math.floor(fb) - reach; b <= Math.ceil(fb) + reach; b++) {
                const i = this.tileOfCell(a - this.aMin, b - this.bMin)
                if (i >= 0 && (this.xs[i] - x) ** 2 + (this.ys[i] - y) ** 2 <= r2) out.push(i)
            }
        }
        return out
    }

    distance(i: number, x: number, y: number): number {
        return Math.hypot(this.xs[i] - x, this.ys[i] - y)
    }

    private axial(x: number, y: number): [number, number] {
        return axialOf(this.axes, x - this.originX, y - this.originY)
    }

    private tileOfCell(a: number, b: number): number {
        if (a < 0 || b < 0 || a >= this.spanA || b >= this.spanB) return -1
        return this.tileOfPoint[a * this.spanB + b]
    }

    private largestPointPiece(inside: Uint8Array): Uint8Array {
        const piece = new Int32Array(inside.length).fill(-1)
        const sizes: number[] = []
        const stack: number[] = []
        for (let s = 0; s < inside.length; s++) {
            if (!inside[s] || piece[s] >= 0) continue
            const n = sizes.length
            let size = 0
            stack.push(s)
            piece[s] = n
            while (stack.length > 0) {
                const point = stack.pop()!
                size++
                const a = Math.floor(point / this.spanB), b = point % this.spanB
                for (const [da, db] of STEPS) {
                    const na = a + da, nb = b + db
                    if (na < 0 || nb < 0 || na >= this.spanA || nb >= this.spanB) continue
                    const o = na * this.spanB + nb
                    if (!inside[o] || piece[o] >= 0) continue
                    piece[o] = n
                    stack.push(o)
                }
            }
            sizes.push(size)
        }
        const biggest = sizes.indexOf(Math.max(...sizes))
        const out = new Uint8Array(inside.length)
        for (let s = 0; s < inside.length; s++) if (piece[s] === biggest) out[s] = 1
        return out
    }

    private outerEdge(tilePoints: number[]): Uint8Array {
        const outside = new Uint8Array(this.spanA * this.spanB)
        const queue: number[] = []
        for (let a = 0; a < this.spanA; a++) {
            for (let b = 0; b < this.spanB; b++) {
                if (a > 0 && b > 0 && a < this.spanA - 1 && b < this.spanB - 1) continue
                const point = a * this.spanB + b
                if (this.tileOfPoint[point] >= 0) continue
                outside[point] = 1
                queue.push(point)
            }
        }
        for (let head = 0; head < queue.length; head++) {
            const point = queue[head]
            const a = Math.floor(point / this.spanB), b = point % this.spanB
            for (const [da, db] of STEPS) {
                const na = a + da, nb = b + db
                if (na < 0 || nb < 0 || na >= this.spanA || nb >= this.spanB) continue
                const o = na * this.spanB + nb
                if (outside[o] || this.tileOfPoint[o] >= 0) continue
                outside[o] = 1
                queue.push(o)
            }
        }
        const edge = new Uint8Array(this.count)
        tilePoints.forEach((point, i) => {
            const a = Math.floor(point / this.spanB), b = point % this.spanB
            for (const [da, db] of STEPS) {
                const na = a + da, nb = b + db
                if (na < 0 || nb < 0 || na >= this.spanA || nb >= this.spanB || outside[na * this.spanB + nb]) edge[i] = 1
            }
        })
        return edge
    }

    private depthFromWalls(): Int32Array {
        const depth = new Int32Array(this.count).fill(-1)
        const queue: number[] = []
        for (let i = 0; i < this.count; i++) {
            if (this.first[i + 1] - this.first[i] < 6) {
                depth[i] = 0
                queue.push(i)
            }
        }
        for (let head = 0; head < queue.length; head++) {
            const i = queue[head]
            for (let k = this.first[i]; k < this.first[i + 1]; k++) {
                const j = this.neighbours[k]
                if (depth[j] >= 0) continue
                depth[j] = depth[i] + 1
                queue.push(j)
            }
        }
        return depth
    }
}

function roundAxial(a: number, b: number): [number, number] {
    const c = -a - b
    let ra = Math.round(a), rb = Math.round(b)
    const rc = Math.round(c)
    const da = Math.abs(ra - a), db = Math.abs(rb - b), dc = Math.abs(rc - c)
    if (da > db && da > dc) ra = -rb - rc
    else if (db > dc) rb = -ra - rc
    return [ra, rb]
}

function latticeAngleOf(tiles: {x: number, y: number}[]): number {
    let cx = 0, cy = 0
    for (const t of tiles) {
        cx += t.x
        cy += t.y
    }
    cx /= tiles.length
    cy /= tiles.length
    let mid = tiles[0]
    for (const t of tiles) if (Math.hypot(t.x - cx, t.y - cy) < Math.hypot(mid.x - cx, mid.y - cy)) mid = t
    let near = tiles[0] === mid ? tiles[1] : tiles[0]
    for (const t of tiles) {
        if (t === mid) continue
        if (Math.hypot(t.x - mid.x, t.y - mid.y) < Math.hypot(near.x - mid.x, near.y - mid.y)) near = t
    }
    return Math.atan2(near.y - mid.y, near.x - mid.x)
}

function largestPiece<T extends {x: number, y: number}>(tiles: T[]): T[] {
    const cells = new Map<number, number[]>()
    tiles.forEach((t, i) => {
        const key = cellKey(Math.floor(t.x), Math.floor(t.y))
        const list = cells.get(key)
        if (list) list.push(i)
        else cells.set(key, [i])
    })
    const piece = new Int32Array(tiles.length).fill(-1)
    const sizes: number[] = []
    for (let s = 0; s < tiles.length; s++) {
        if (piece[s] >= 0) continue
        const n = sizes.length
        let size = 0
        const stack = [s]
        piece[s] = n
        while (stack.length > 0) {
            const t = tiles[stack.pop()!]
            size++
            for (let dx = -2; dx <= 2; dx++) {
                for (let dy = -2; dy <= 2; dy++) {
                    for (const o of cells.get(cellKey(Math.floor(t.x) + dx, Math.floor(t.y) + dy)) ?? []) {
                        if (piece[o] >= 0 || Math.hypot(tiles[o].x - t.x, tiles[o].y - t.y) > TOUCH) continue
                        piece[o] = n
                        stack.push(o)
                    }
                }
            }
        }
        sizes.push(size)
    }
    const biggest = sizes.indexOf(Math.max(...sizes))
    return tiles.filter((_, i) => piece[i] === biggest)
}

function cellKey(x: number, y: number): number {
    return (x + 4096) * 8192 + (y + 4096)
}
