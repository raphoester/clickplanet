// The bet picker's small grey planet: the board's tiles projected flat on a 2D canvas, from the positions the one globe
// already holds. No WebGL and no copy of the board: a canvas the size of a card.

type Vec = [number, number, number]

export type PlanetMarks = {
    own: readonly number[]
    chosen: readonly number[]
    epicentre: number | undefined
}

// The colours, read from the design tokens on the canvas: the system has no colour of its own for a picture.
type Paint = {sea: string, land: number, own: string, chosen: string, ring: string, ink: string}

const LEAST_ZOOM = 1
const MOST_ZOOM = 16
// About this many land points are drawn at zoom 1: enough to read the coasts on a phone, cheap to redraw on a drag.
const LAND_POINTS = 90_000
const MARGIN = 0.94
const OWN_ALPHA = 0.45
// The share of the planet's radius a framed set of tiles spans.
const FRAMED = 0.5

export class SmallPlanet {
    private forward: Vec = [0, 0, 1]
    private right: Vec = [1, 0, 0]
    private up: Vec = [0, 1, 0]
    private zoom = LEAST_ZOOM
    private marks: PlanetMarks = {own: [], chosen: [], epicentre: undefined}
    private paint: Paint | undefined
    private frame: number | undefined
    private readonly context: CanvasRenderingContext2D

    constructor(private readonly canvas: HTMLCanvasElement, private readonly positions: Float32Array) {
        const context = canvas.getContext("2d")
        if (!context) throw new Error("no 2D canvas for the small planet")
        this.context = context
    }

    get tiles(): number {
        return this.positions.length / 3
    }

    // Turns the planet so the tile faces the viewer.
    face(tile: number) {
        const at = (tile - 1) * 3
        this.aim([this.positions[at], this.positions[at + 1], this.positions[at + 2]], this.up)
        this.draw()
    }

    // Turns the planet to the tile and zooms in until the tiles fill about half of it: a player's tiles are a dot at
    // the whole planet's scale.
    fit(tile: number, tiles: readonly number[]) {
        const p = this.positions
        const at = (tile - 1) * 3
        const centre: Vec = [p[at], p[at + 1], p[at + 2]]
        let nearest = 1
        for (const other of tiles) {
            const i = (other - 1) * 3
            nearest = Math.min(nearest, p[i] * centre[0] + p[i + 1] * centre[1] + p[i + 2] * centre[2])
        }
        const spread = Math.sqrt(Math.max(0, 1 - nearest * nearest))
        this.zoom = Math.min(MOST_ZOOM, Math.max(LEAST_ZOOM, FRAMED / Math.max(spread, FRAMED / MOST_ZOOM)))
        this.aim(centre, this.up)
        this.draw()
    }

    show(marks: PlanetMarks) {
        this.marks = marks
        this.draw()
    }

    // A drag of the finger, in CSS pixels: the ground under it follows.
    turn(dx: number, dy: number) {
        const radius = this.radius() * this.zoom
        const f = this.forward, r = this.right, u = this.up
        this.aim([f[0] - (r[0] * dx - u[0] * dy) / radius, f[1] - (r[1] * dx - u[1] * dy) / radius, f[2] - (r[2] * dx - u[2] * dy) / radius], u)
        this.draw()
    }

    zoomBy(factor: number) {
        const next = Math.min(MOST_ZOOM, Math.max(LEAST_ZOOM, this.zoom * factor))
        if (next === this.zoom) return
        this.zoom = next
        this.draw()
    }

    // The tile under a point of the canvas, in CSS pixels; none off the planet.
    tileAt(x: number, y: number): number | undefined {
        const {width, height} = this.canvas.getBoundingClientRect()
        const radius = this.radius() * this.zoom
        const a = (x - width / 2) / radius, b = -(y - height / 2) / radius
        const flat = a * a + b * b
        if (flat > 1) return undefined
        const c = Math.sqrt(1 - flat)
        const f = this.forward, r = this.right, u = this.up
        const px = a * r[0] + b * u[0] + c * f[0], py = a * r[1] + b * u[1] + c * f[1], pz = a * r[2] + b * u[2] + c * f[2]
        let best = 0, along = -Infinity
        const p = this.positions
        for (let i = 0; i < p.length; i += 3) {
            const d = p[i] * px + p[i + 1] * py + p[i + 2] * pz
            if (d > along) {
                along = d
                best = i / 3 + 1
            }
        }
        return best === 0 ? undefined : best
    }

    dispose() {
        if (this.frame !== undefined) cancelAnimationFrame(this.frame)
        this.frame = undefined
    }

    private aim(forward: Vec, upHint: Vec) {
        const f = normalised(forward)
        let r = cross(upHint, f)
        if (Math.hypot(...r) < 1e-6) r = cross([1, 0, 0], f)
        r = normalised(r)
        this.forward = f
        this.right = r
        this.up = cross(f, r)
    }

    private radius(): number {
        const {width} = this.canvas.getBoundingClientRect()
        return (width / 2) * MARGIN
    }

    private draw() {
        if (this.frame !== undefined) return
        this.frame = requestAnimationFrame(() => {
            this.frame = undefined
            this.render()
        })
    }

    private render() {
        const {canvas, context} = this
        const box = canvas.getBoundingClientRect()
        if (box.width === 0) return
        const scale = Math.min(2, window.devicePixelRatio || 1)
        const size = Math.round(box.width * scale)
        if (canvas.width !== size || canvas.height !== size) {
            canvas.width = size
            canvas.height = size
            this.paint = undefined
        }
        const paint = this.paint ??= paintOf(canvas)
        const centre = size / 2
        const radius = centre * MARGIN * this.zoom
        const f = this.forward, r = this.right, u = this.up

        context.clearRect(0, 0, size, size)
        context.save()
        context.beginPath()
        context.arc(centre, centre, Math.min(radius, size), 0, Math.PI * 2)
        context.fillStyle = paint.sea
        context.fill()
        context.restore()

        const image = context.getImageData(0, 0, size, size)
        const pixels = new Uint32Array(image.data.buffer)
        const p = this.positions
        const stride = Math.max(1, Math.round(this.tiles / (LAND_POINTS * this.zoom * this.zoom)))
        const dot = Math.max(1, Math.round(scale * (this.zoom > 4 ? 2 : 1)))
        for (let base = 0; base < this.tiles; base += stride) {
            // One tile of each stride, picked by a hash: a regular step draws the lattice's rows as stripes.
            const tile = Math.min(this.tiles - 1, base + (Math.imul(base, 2654435761) >>> 0) % stride)
            const i = tile * 3
            const z = p[i] * f[0] + p[i + 1] * f[1] + p[i + 2] * f[2]
            if (z <= 0) continue
            const x = Math.round(centre + (p[i] * r[0] + p[i + 1] * r[1] + p[i + 2] * r[2]) * radius)
            const y = Math.round(centre - (p[i] * u[0] + p[i + 1] * u[1] + p[i + 2] * u[2]) * radius)
            for (let dy = 0; dy < dot; dy++) {
                const row = y + dy
                if (row < 0 || row >= size) continue
                for (let dx = 0; dx < dot; dx++) {
                    const column = x + dx
                    if (column >= 0 && column < size) pixels[row * size + column] = paint.land
                }
            }
        }
        context.putImageData(image, 0, 0)

        const mark = Math.max(2, Math.round(scale * Math.min(6, 2 + this.zoom / 2)))
        const project = (tile: number): [number, number] | undefined => {
            const i = (tile - 1) * 3
            if (i < 0 || i + 2 >= p.length) return undefined
            const z = p[i] * f[0] + p[i + 1] * f[1] + p[i + 2] * f[2]
            if (z <= 0) return undefined
            return [centre + (p[i] * r[0] + p[i + 1] * r[1] + p[i + 2] * r[2]) * radius,
                centre - (p[i] * u[0] + p[i + 1] * u[1] + p[i + 2] * u[2]) * radius]
        }
        const dots = (tiles: readonly number[], colour: string, alpha: number) => {
            context.fillStyle = colour
            context.globalAlpha = alpha
            for (const tile of tiles) {
                const at = project(tile)
                if (at) context.fillRect(at[0] - mark / 2, at[1] - mark / 2, mark, mark)
            }
            context.globalAlpha = 1
        }
        // The player's tiles and the bet's are two reds of the system: the tiles held stay dim so the bet stands out.
        dots(this.marks.own, paint.own, OWN_ALPHA)
        dots(this.marks.chosen, paint.chosen, 1)

        const epicentre = this.marks.epicentre === undefined ? undefined : project(this.marks.epicentre)
        if (epicentre) {
            context.lineWidth = Math.max(2, scale * 2)
            context.strokeStyle = paint.ink
            context.beginPath()
            context.arc(epicentre[0], epicentre[1], mark * 2.2, 0, Math.PI * 2)
            context.stroke()
            context.lineWidth = Math.max(1, scale)
            context.strokeStyle = paint.ring
            context.stroke()
        }
    }
}

function paintOf(canvas: HTMLCanvasElement): Paint {
    const style = getComputedStyle(canvas)
    const token = (name: string) => style.getPropertyValue(name).trim()
    return {
        sea: token("--panel-sunk"),
        land: packed(token("--text-faint")),
        own: token("--action"),
        chosen: token("--war"),
        ring: token("--text"),
        ink: token("--ink"),
    }
}

// A CSS colour as one pixel of the canvas's image data.
function packed(colour: string): number {
    const probe = document.createElement("canvas").getContext("2d")
    if (!probe) return 0
    probe.fillStyle = colour
    probe.fillRect(0, 0, 1, 1)
    const [r, g, b, a] = probe.getImageData(0, 0, 1, 1).data
    return new Uint32Array(new Uint8ClampedArray([r, g, b, a]).buffer)[0]
}

function cross(a: Vec, b: Vec): Vec {
    return [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]]
}

function normalised(v: Vec): Vec {
    const length = Math.hypot(...v) || 1
    return [v[0] / length, v[1] / length, v[2] / length]
}
