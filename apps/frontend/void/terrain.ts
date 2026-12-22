import type {Area, Tile} from "./engine"

export type Point = {x: number; y: number}
export type Camera = Point & {zoom: number; width: number; height: number; pixel: number}
export type Land = Tile & {shape: Path2D; corners: Point[]; seams: Path2D}

export const random = (seed: number) => () => (seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) / 4294967296
export const TAU = Math.PI * 2
export const canvas = (width: number, height: number) => {
    const layer = document.createElement("canvas")
    layer.width = Math.ceil(width)
    layer.height = Math.ceil(height)
    return layer
}

export function project(view: Camera, x: number, y: number): Point {
    return {x: (x - view.x) * view.zoom + view.width / 2, y: (y - view.y) * view.zoom + view.height / 2}
}

export function world(view: Camera, x: number, y: number): Point {
    return {x: (x - view.width / 2) / view.zoom + view.x, y: (y - view.height / 2) / view.zoom + view.y}
}

// Bisect the actual centres rather than imposing a second hex grid over the
// projection. The edges of two cells meet even at a distortion of the lattice.
function shape(tile: Tile, index: Map<number, Tile>): Land {
    const sides = (tile.Links ?? []).map(n => index.get(n)!)
    let poly = Array.from({length: 12}, (_, i) => ({
        x: 0.598 * Math.cos((i * TAU) / 12),
        y: 0.598 * Math.sin((i * TAU) / 12),
    }))
    for (const other of sides) {
        const dx = other.X - tile.X,
            dy = other.Y - tile.Y
        const signed = (p: Point) => p.x * dx + p.y * dy - (dx * dx + dy * dy) / 2
        const kept: Point[] = []
        for (let i = 0; i < poly.length; i++) {
            const a = poly[i],
                b = poly[(i + 1) % poly.length]
            const da = signed(a),
                db = signed(b)
            if (da <= 0) kept.push(a)
            if (da <= 0 !== db <= 0) {
                const f = da / (da - db)
                kept.push({x: a.x + (b.x - a.x) * f, y: a.y + (b.y - a.y) * f})
            }
        }
        poly = kept
    }
    const corners = poly.map(p => ({x: p.x + tile.X, y: p.y + tile.Y}))
    const shape = new Path2D(),
        seams = new Path2D()
    for (const p of corners) shape.lineTo(p.x, p.y)
    shape.closePath()
    for (const n of sides) {
        if (n.Flag === tile.Flag || n.ID < tile.ID) continue
        const dx = n.X - tile.X,
            dy = n.Y - tile.Y
        const edge = corners.filter(p => Math.abs((p.x - tile.X - dx / 2) * dx + (p.y - tile.Y - dy / 2) * dy) < 0.001)
        if (edge.length >= 2) {
            seams.moveTo(edge[0].x, edge[0].y)
            seams.lineTo(edge[1].x, edge[1].y)
        }
    }
    return {...tile, corners, shape, seams}
}

// Subtle grain over the game’s actual terrain palette, independent of ownership.
function topography(): HTMLCanvasElement {
    const side = 1024,
        layer = canvas(side, side)
    const ctx = layer.getContext("2d")!
    const surface = ctx.createImageData(side, side)
    const rnd = random(94722)
    const grid = Float32Array.from({length: 256 * 256}, rnd)
    const heights = new Float32Array(side * side)
    const noise = (x: number, y: number, mask: number) => {
        const i = Math.floor(x),
            j = Math.floor(y)
        let u = x - i,
            v = y - j
        u *= u * (3 - 2 * u)
        v *= v * (3 - 2 * v)
        const a = i & mask,
            b = (i + 1) & mask,
            c = (j & mask) * 256,
            d = ((j + 1) & mask) * 256
        return (grid[c + a] * (1 - u) + grid[c + b] * u) * (1 - v) + (grid[d + a] * (1 - u) + grid[d + b] * u) * v - 0.5
    }
    for (let y = 0; y < side; y++)
        for (let x = 0; x < side; x++) {
            const a = noise(x / 128, y / 128, 7),
                b = noise(x / 64, y / 64, 15)
            const c = noise(x / 32 + a, y / 32 + b, 31)
            heights[x + y * side] =
                24 * a +
                15 * b +
                8 * c +
                4 * noise(x / 16 + c, y / 16, 63) +
                2.6 * noise(x / 8, y / 8, 127) +
                1.4 * noise(x / 4, y / 4, 255) +
                rnd() * 0.52
        }
    const data = surface.data
    for (let i = 0; i < heights.length; i++) {
        const h = heights[i],
            l = (h - heights[(i - side - 1 + heights.length) % heights.length]) * 19 + 6 * rnd()
        data[4 * i] = 131 + h * 2.8 + l
        data[4 * i + 1] = 157 + h * 1.8 + l
        data[4 * i + 2] = 130 + h * 1.7 + l
        data[4 * i + 3] = 255
    }
    ctx.putImageData(surface, 0, 0)
    return layer
}

const countryInk: Record<string, string> = {
    fr: "#718db2",
    de: "#be976a",
    be: "#dbbb68",
    lu: "#8ccfc9",
    nl: "#bf6653",
    ch: "#c27b75",
    it: "#64ae8b",
}

export class Terrain {
    readonly byId = new Map<number, Land>()
    readonly cache = canvas(1, 1)
    private readonly texture = topography()
    private visible: Land[] = []
    portrait = false
    halfWidth = 0
    halfHeight = 0

    constructor(
        private readonly area: Area,
        readonly flags: Map<string, HTMLImageElement>
    ) {}

    // Turn the board through a quarter turn on tall screens. A long artery
    // now fits under a fingertip. Flags and muscles keep their upright pose.
    orient(portrait: boolean) {
        if (this.portrait === portrait && this.byId.size) return false
        this.portrait = portrait
        const tiles = portrait ? this.area.Tiles.map(t => ({...t, X: -t.Y, Y: t.X})) : this.area.Tiles
        // Leave a margin so even the outermost tile can be aimed at.
        this.halfWidth = Math.max(...tiles.map(t => Math.abs(t.X))) + 3
        this.halfHeight = Math.max(...tiles.map(t => Math.abs(t.Y))) + 3
        const table = new Map(tiles.map(t => [t.ID, t]))
        for (const tile of tiles) this.byId.set(tile.ID, shape(tile, table))
        this.visible = []
        return true
    }

    nearest(p: Point) {
        let best: Land | undefined,
            distance = 0.66 ** 2
        for (const t of this.visible) {
            const d = (t.X - p.x) ** 2 + (t.Y - p.y) ** 2
            if (d < distance) {
                best = t
                distance = d
            }
        }
        return best
    }

    paint(view: Camera) {
        const {pixel, width, height, zoom} = view
        this.cache.width = Math.ceil(width * pixel)
        this.cache.height = Math.ceil(height * pixel)
        const g = this.cache.getContext("2d")!
        g.scale(pixel, pixel)
        const sea = g.createLinearGradient(0, 0, 0, height)
        sea.addColorStop(0, "#102e48")
        sea.addColorStop(1, "#07172c")
        g.fillStyle = sea
        g.fillRect(0, 0, width, height)
        const x = width / 2 - view.x * zoom,
            y = height / 2 - view.y * zoom
        g.translate(x, y)
        g.scale(zoom, zoom)
        this.visible = []
        const land = new Path2D()
        for (const t of this.byId.values()) {
            if (Math.abs(t.X - view.x) > width / (2 * zoom) + 1 || Math.abs(t.Y - view.y) > height / (2 * zoom) + 1)
                continue
            this.visible.push(t)
            land.addPath(t.shape)
        }
        // Cache depth bands with the land so the shelf stays fixed while
        // the wet highlights on a crossing move over the water.
        g.save()
        g.lineJoin = "round"
        for (const thickness of [3.9, 2.45, 1.27, 0.53]) {
            g.lineWidth = thickness
            g.strokeStyle = "rgba(60, 151, 174, 0.078)"
            g.stroke(land)
        }
        const water = g.createPattern(this.texture, "repeat")!
        water.setTransform(new DOMMatrix().scale(1 / 20, 1 / 47))
        g.globalAlpha = 0.32
        g.globalCompositeOperation = "soft-light"
        g.fillStyle = water
        g.fillRect(-x / zoom, -y / zoom, width / zoom, height / zoom)
        g.restore()
        g.fillStyle = "#90a58b"
        g.strokeStyle = "#647b6f"
        g.lineWidth = 0.075
        g.lineJoin = "round"
        g.stroke(land)
        g.fill(land)
        for (const t of this.visible) {
            g.fillStyle = t.Color
            g.fill(t.shape)
        }
        g.globalAlpha = 0.52
        const pattern = g.createPattern(this.texture, "repeat")!
        pattern.setTransform(new DOMMatrix().scale(1 / 39))
        g.fillStyle = pattern
        g.fill(land)
        const flagSize = Math.min(0.46, 0.26 + zoom / 220)
        for (const t of this.visible) {
            g.globalAlpha = 0.37 + (t.ID % 11) * 0.006
            g.fillStyle = countryInk[t.Flag] ?? "#c0ad89"
            g.fill(t.shape)
            const f = this.flags.get(t.Flag)
            if (!f || zoom < 9) continue
            g.globalAlpha = Math.min(0.62, (zoom - 9) / 73)
            const h = flagSize * 0.65
            g.drawImage(f, t.X - flagSize / 2, t.Y - h / 2, flagSize, h)
        }
        g.globalAlpha = 1
        g.strokeStyle = "rgba(255,255,255,.22)"
        g.lineWidth = 0.85 / zoom
        g.translate(0, 1 / zoom)
        g.stroke(land)
        g.translate(0, -1 / zoom)
        g.strokeStyle = "rgba(17,34,41,.31)"
        g.stroke(land)
        const borders = new Path2D()
        for (const t of this.visible) borders.addPath(t.seams)
        g.lineCap = "round"
        g.lineWidth = 3.2 / zoom
        g.strokeStyle = "rgba(24,44,59,.55)"
        g.stroke(borders)
        g.lineWidth = 1.25 / zoom
        g.strokeStyle = "#ffedc8"
        g.stroke(borders)
    }
}
