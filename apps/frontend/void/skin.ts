import type {Cell, Scene} from "./engine"
import {along, arteries, type Artery} from "./arteries"
import {canvas, random, TAU, type Land} from "./terrain"

// Build one relief across all touching hexes. The footprint changes when
// tissue moves, never when the heart merely spends its reserve.
export class Skin {
    private readonly sheet = canvas(1, 1)
    private x = 0
    private y = 0
    private d = 0
    private stamp = ""
    private lastFrame?: Scene
    private paths: Artery[] = []
    private borders: {x: number; y: number; dir: number; length: number; seed: number}[] = []

    constructor(private readonly board: Map<number, Land>) {}

    update(frame: Scene, cells: Map<number, Cell>) {
        if (frame === this.lastFrame) return
        this.lastFrame = frame
        const stamp = frame.Cells.length
            ? frame.Hearts.map(h => h.ID).join(",") + ":" + frame.Cells.map(c => c.ID + (c.Dying ? "-" : "+")).join("")
            : ""
        if (stamp === this.stamp) return
        this.stamp = stamp
        this.borders = []
        if (!frame.Cells.length) return
        this.paths = arteries(this.board, cells, frame)
        const occupied = frame.Cells.map(c => this.board.get(c.ID)!)
        const left = Math.min(...occupied.map(t => t.X)) - 1.6
        const top = Math.min(...occupied.map(t => t.Y)) - 1.6
        const width = Math.max(...occupied.map(t => t.X)) - left + 1.6
        const height = Math.max(...occupied.map(t => t.Y)) - top + 1.6
        // Anchor samples to the terrain. A change to one far edge must not
        // shift the highlights on every other vessel by half a pixel.
        const d = (this.d = Math.min(52, Math.max(6, Math.floor(176 / Math.sqrt(width * height)) * 4)))
        const x = (this.x = Math.floor(left * d) / d),
            y = (this.y = Math.floor(top * d) / d)
        const w = (this.sheet.width = Math.ceil(width * d) + 1)
        const h = (this.sheet.height = Math.ceil(height * d) + 1)
        const pixels = w * h
        const skin = new Float32Array(pixels),
            cord = new Float32Array(pixels),
            vein = new Float32Array(pixels)
        const {cos, sin, sqrt, abs, max, min, ceil, floor} = Math
        function bead(map: Float32Array, cx: number, cy: number, radius: number, lift: number) {
            cx = (cx - x) * d
            cy = (cy - y) * d
            const r = Math.max(0.65, radius * d)
            const ix = max(1, ceil(cx - r)),
                ex = min(w - 2, floor(cx + r))
            const iy = max(1, ceil(cy - r)),
                ey = min(h - 2, floor(cy + r))
            for (let j = iy; j <= ey; j++) {
                const f = r * r - (j - cy) ** 2
                for (let i = ix; i <= ex; i++) {
                    const value = f - (i - cx) ** 2
                    if (value <= 0) continue
                    const k = j * w + i
                    map[k] = max(map[k], lift * sqrt(value))
                }
            }
        }
        function strand(
            map: Float32Array,
            sx: number,
            sy: number,
            dx: number,
            dy: number,
            bend: number,
            r: number,
            tip: number,
            seed: number,
            height: number
        ) {
            const length = Math.hypot(dx, dy) || 1
            const count = max(4, ceil((length + abs(bend)) * d * 1.26))
            for (let i = 0; i <= count; i++) {
                const t = i / count
                const l = (sin(t * Math.PI) * (bend + 0.035 * cos(t * 7 + seed))) / length
                const a = (r + (tip - r) * t) * (1 + 0.1 * sin(13 * t + seed))
                bead(map, sx + dx * t - dy * l, sy + dy * t + dx * l, a, height)
            }
        }
        for (const t of occupied) {
            const rnd = random(Math.imul(t.ID, 0x9e3779b1))
            const cell = cells.get(t.ID)!
            const stale = cell.Dying > 0
            const radius = stale ? 0.47 : 0.567
            bead(skin, t.X, t.Y, radius, 0.34)
            const inner = t.Links?.length === 6 && t.Links.every(n => cells.has(n))
            for (let i = 0; !inner && i < 12; i++) {
                const a = (TAU * i) / 12
                const bulge = (0.11 + rnd() * 0.14) * (stale ? 0.8 : 1)
                bead(skin, t.X + radius * 0.7 * cos(a), t.Y + radius * 0.7 * sin(a), bulge, 0.6)
            }
            // Draw shared strands once. Their uneven width keeps the body
            // joined even through a diagonal, one-cell attachment.
            for (const n of t.Links ?? []) {
                const near = this.board.get(n)!
                const dx = near.X - t.X,
                    dy = near.Y - t.Y
                if (cells.has(n)) {
                    if (n < t.ID) continue
                    // Inside the mass the membrane is continuous. Leave
                    // only occasional capillaries between the main trunks.
                    bead(skin, t.X + dx * 0.5, t.Y + dy * 0.5, 0.375, 0.66)
                    if (inner && rnd() > 0.29) continue
                    const thick = rnd() * 0.061 + 0.028,
                        bend = 0.58 * rnd() - 0.29
                    const offset = (rnd() - 0.5) * 0.4
                    strand(cord, t.X, t.Y, dx - dy * offset, dy + dx * offset, bend, thick, 0.011, n, 0.89)
                    strand(
                        vein,
                        t.X - dy * offset,
                        t.Y + dx * offset,
                        dx,
                        dy,
                        bend * 0.62,
                        rnd() * 0.026 + 0.019,
                        0.009,
                        n,
                        1.1
                    )
                } else {
                    const direction = Math.atan2(dy, dx)
                    for (let j = 0; j < 7; j++) {
                        const a = direction + (rnd() - 0.5) * 1.35
                        const r = radius * (0.88 + rnd() * 1.05)
                        const curve = (rnd() - 0.5) * 0.39
                        const root = 0.033 + rnd() * 0.14
                        strand(skin, t.X, t.Y, r * cos(a), r * sin(a), curve, root, 0.003, j + t.ID, 1)
                        strand(vein, t.X, t.Y, r * cos(a), r * sin(a), curve, root * 0.48, 0.002, j + t.ID, 1.1)
                    }
                    this.borders.push({x: t.X, y: t.Y, dir: direction, length: 0.68 + 0.23 * rnd(), seed: rnd() * TAU})
                }
            }
        }
        const bundle = new Float32Array(pixels)
        for (const {path, thickness} of this.paths) {
            const count = ceil(d * 1.17 * path.length)
            const seed = path[0].x + path[1].y
            let prev = path[0]
            for (let i = 1; i <= count; i++) {
                const u = i / count,
                    p = along(path, u)
                const length = Math.hypot(p.x - prev.x, p.y - prev.y) || 1
                const nx = (prev.y - p.y) / length,
                    ny = (p.x - prev.x) / length
                const r = thickness * (1 - 0.9 * u ** 2) * (1 + 0.095 * sin(18 * u + seed))
                bead(bundle, p.x, p.y, r, 0.84)
                for (let j = -2; j <= 2; j++) {
                    const shift = (j * 0.5 + 0.18 * sin(10 * u + j * 2 + seed)) * r
                    bead(cord, p.x + nx * shift, p.y + ny * shift, r * 0.27, 1.46)
                    bead(vein, p.x + nx * (shift + 0.14 * r), p.y + ny * (shift + 0.14 * r), 0.083 * r, 0.89)
                }
                prev = p
            }
        }
        const g = this.sheet.getContext("2d")!
        const im = g.createImageData(w, h)
        const buffer = im.data
        const power = (x: number) => {
            x *= x
            x *= x
            return x * x
        }
        for (let i = 0; i < pixels; i++) {
            skin[i] = min(skin[i], d * 0.092) + bundle[i] + cord[i] * 0.77 + vein[i] * 0.72
        }
        for (let i = w + 1; i < pixels - w - 1; i++) {
            if (skin[i] <= 0) continue
            let nx = (skin[i - 1] - skin[i + 1]) * 0.56
            let ny = (skin[i - w] - skin[i + w]) * 0.56
            const z = 1 / sqrt(nx * nx + ny * ny + 1)
            nx *= z
            ny *= z
            const a = power(max(0, -0.54 * nx - 0.67 * ny + 0.51 * z))
            const b = power(max(0, 0.8 * nx - 0.43 * ny + 0.39 * z))
            const side = power(max(0, -0.41 * nx + 0.78 * ny + 0.42 * z))
            const strip = max(0, 1 - abs(ny + 0.61 + nx * 0.24) * 8.6) * max(0, z - 0.25)
            const scale = 0.54 + 0.78 * min(1, (bundle[i] / d) * 6)
            const key = scale * (122 * a * a * a * a + 19 * a + strip * 62 + 22 * side * side)
            const violet = scale * (b * b * 75 + b * 13 + 19 * (1 - z) ** 3)
            buffer[4 * i] = 1 + 0.89 * key + 0.58 * violet
            buffer[4 * i + 1] = 1 + 0.81 * key + 0.45 * violet
            buffer[4 * i + 2] = 3 + 1.11 * key + 0.92 * violet
            buffer[4 * i + 3] = min(255, skin[i] * 430)
        }
        g.putImageData(im, 0, 0)
    }

    draw(g: CanvasRenderingContext2D, zoom: number, phase: number, frame: Scene) {
        if (!this.stamp) return
        g.save()
        g.shadowColor = "rgba(10,4,22,.80)"
        g.shadowBlur = Math.min(17, zoom * 0.32)
        g.shadowOffsetY = Math.min(9, zoom * 0.21)
        g.drawImage(this.sheet, this.x, this.y, this.sheet.width / this.d, this.sheet.height / this.d)
        g.restore()
        if (zoom < 12) return
        g.save()
        g.fillStyle = "#06040b"
        g.beginPath()
        for (const tip of this.borders) {
            const angle = tip.dir + 0.19 * Math.sin(phase * TAU + tip.seed)
            const a = Math.cos(angle),
                b = Math.sin(angle)
            const reach = tip.length + 0.18 * Math.sin(phase * TAU - tip.seed) + 0.09 * Math.cos(phase * 2 * TAU)
            const bend = 0.24 * Math.sin(tip.seed + phase * TAU)
            const x = tip.x,
                y = tip.y
            g.moveTo(x + a * 0.35 + b * 0.066, y + b * 0.35 - a * 0.066)
            g.quadraticCurveTo(
                x + a * 0.63 + b * (bend + 0.035),
                y + b * 0.63 - a * (bend + 0.035),
                x + a * reach,
                y + b * reach
            )
            g.quadraticCurveTo(
                x + a * 0.63 + b * (bend - 0.04),
                y + b * 0.63 - a * (bend - 0.04),
                x + a * 0.35 - b * 0.066,
                y + b * 0.35 + a * 0.066
            )
            g.closePath()
        }
        g.fill()
        g.restore()
        if (phase < 0.15 || phase > 0.94) return
        g.save()
        g.lineCap = "round"
        const strength = new Map(frame.Hearts.map(h => [h.ID, h.Energy / h.Max]))
        for (const arm of this.paths) {
            const power = strength.get(arm.source) ?? 0
            const at = (((phase - 0.15) / 0.79) * (arm.path.length + 2)) / (arm.path.length - 1) - 0.22
            if (at < 0 || at > 1 || at > 0.18 + power * 1.26) continue
            const intensity = Math.min(1, (power * 1.26 + 0.18 - at) * 4, at * 4, (1 - at) * 6)
            g.strokeStyle = "rgba(187,157,222," + 0.42 * intensity + ")"
            g.lineWidth = 0.026 + arm.thickness * 0.136 * (1 - at)
            const radius = 0.32 / arm.path.length
            g.beginPath()
            for (let j = -3; j <= 3; j++) {
                const p = along(arm.path, Math.min(1, Math.max(0, at + (j * radius) / 3)))
                g.lineTo(p.x, p.y)
            }
            g.stroke()
        }
        g.restore()
    }
}
