import {heartAnatomy} from "../src/app/viewer/voidAnatomy"
import type {Area, Cell, Filament, Scene} from "./engine"
import {anchor, strand} from "./filaments"
import {Skin} from "./skin"
import {project, random, TAU, Terrain, world, type Camera, type Point} from "./terrain"

const shield = new Path2D("M0 -5.9 Q2.1 -4.1 5 -4 V-.2 Q4.7 3.8 0 6.1 Q-4.7 3.8 -5 -.2 V-4 Q-2.1 -4.1 0 -5.9Z")
const clamp = (x: number, lo: number, hi: number) => Math.max(lo, Math.min(hi, x))
const reduced = matchMedia("(prefers-reduced-motion: reduce)")
const regions = new Intl.DisplayNames(["fr"], {type: "region"})
export const country = (code: string) => regions.of(code.toUpperCase()) ?? code

type Flash = {at: number; id: number; freed: boolean; you: boolean; healed?: boolean}
type Grip = {at: number; id: number; from: number; growing: boolean}

export class Front {
    private readonly g: CanvasRenderingContext2D
    private tissue!: Skin
    private readonly heart = heartAnatomy(1.48)
    private frame!: Scene
    private flashes: Flash[] = []
    private grips: Grip[] = []
    private needsTerrain = true
    private following = false
    private coastal = false
    private pullback?: {start: number; from: Camera; to: Camera}
    readonly map: Terrain
    readonly camera: Camera = {x: 0, y: 0, width: 0, height: 0, pixel: 1, zoom: 40}
    cells = new Map<number, Cell>()
    readonly anchors = new Map<number, Filament>()
    aim = 0

    constructor(
        private readonly canvas: HTMLCanvasElement,
        area: Area,
        flags: Map<string, HTMLImageElement>,
        private readonly panel?: HTMLElement
    ) {
        this.g = canvas.getContext("2d", {alpha: false})!
        this.map = new Terrain(area, flags)
    }

    resize() {
        const c = this.camera
        c.pixel = Math.min(2, window.devicePixelRatio || 1)
        c.width = this.canvas.clientWidth
        c.height = this.canvas.clientHeight
        this.canvas.width = Math.round(c.width * c.pixel)
        this.canvas.height = Math.round(c.height * c.pixel)
        if (this.map.orient(c.height - 155 > c.width * 1.16)) {
            this.tissue = new Skin(this.map.byId)
        }
        this.fit(undefined, this.coastal)
    }

    // Measure the part of the map left free by the controls. At large
    // occupations this can be much smaller than the canvas itself.
    private viewport() {
        const c = this.camera
        const desk = this.panel && !this.panel.hidden ? this.panel : undefined
        const side = desk && c.width >= 660 ? c.width - desk.offsetLeft + 12 : 0
        const bottom = desk && !side ? c.height - desk.offsetTop : 0
        return {
            width: c.width - side,
            height: Math.max(100, c.height - bottom - 185),
            offsetX: side / 2,
            offsetY: bottom / 2 + (bottom ? -16 : Math.min(c.height * 0.027, 20)),
        }
    }

    // On the coastal view the entire target, including both end points,
    // must clear the controls. Reserve the wallet even before launch, when
    // it is still hidden by the button.
    private straitViewport() {
        const c = this.camera
        const base = this.viewport()
        const header = document.querySelector("header")!
        const phase = document.getElementById("phase")!
        const controls = document.querySelector<HTMLElement>(".controls")!
        const footer = document.querySelector("footer")!
        const top = Math.max(header.offsetTop + header.offsetHeight, phase.offsetTop + phase.offsetHeight)
        const wallet = c.height <= 500 ? 74 : c.width <= 620 ? 131 : 158
        const bottom = Math.min(footer.offsetTop, c.height - wallet)
        const right = controls.offsetWidth ? Math.min(c.width - base.offsetX * 2, controls.offsetLeft) : base.width
        const width = right < base.width / 2 ? base.width : right
        return {
            width, height: Math.max(100, bottom - top),
            offsetX: (c.width - width) / 2, offsetY: (c.height - bottom - top) / 2,
        }
    }

    fit(time?: number, coastal = false) {
        const c = this.camera
        if (!this.frame.Cells.length) return
        this.pullback = undefined
        this.following = this.frame.Regulation.Remaining > 0
        const from = {...c}
        const links = this.frame.Filaments ?? []
        this.coastal = coastal && links.length > 0
        const occupied = this.coastal ? [] : this.frame.Cells.map(a => this.land(a.ID))
        const {Spore, SporeIn} = this.frame.Regulation
        if (Spore && SporeIn > 0 && SporeIn <= 3) occupied.push(this.land(Spore))
        for (const l of links) occupied.push(this.land(l.From), this.land(l.To))
        const x1 = Math.min(...occupied.map(t => t.X)),
            x2 = Math.max(...occupied.map(t => t.X))
        const y1 = Math.min(...occupied.map(t => t.Y)),
            y2 = Math.max(...occupied.map(t => t.Y))
        const view = this.coastal ? this.straitViewport() : this.viewport()
        const pad = this.coastal ? 1.9 : view.width < 600 ? 2.8 : 5.2
        c.zoom = Math.min(88, view.width / (x2 - x1 + pad), view.height / (y2 - y1 + (this.coastal ? 2.4 : 3.2)))
        c.x = (x1 + x2) / 2 + view.offsetX / c.zoom
        c.y = (y1 + y2) / 2 + view.offsetY / c.zoom
        if (time !== undefined && !reduced.matches && c.zoom < from.zoom && c.zoom / from.zoom < 0.98) {
            this.pullback = {start: time, from, to: {...c}}
            Object.assign(c, from)
        }
        this.needsTerrain = true
    }

    move(dx: number, dy: number) {
        this.following = false
        this.pullback = undefined
        const c = this.camera
        const view = this.viewport()
        const limitX = Math.max(0, this.map.halfWidth - view.width / (2 * c.zoom))
        const limitY = Math.max(0, this.map.halfHeight - view.height / (2 * c.zoom))
        const x = view.offsetX / c.zoom, y = view.offsetY / c.zoom
        c.x = clamp(c.x - dx / c.zoom, x - limitX, x + limitX)
        c.y = clamp(c.y - dy / c.zoom, y - limitY, y + limitY)
        this.aim = 0
        this.needsTerrain = true
    }

    zoom(ratio: number, x?: number, y?: number) {
        const c = this.camera
        const view = this.viewport()
        x ??= c.width / 2 - view.offsetX
        y ??= c.height / 2 - view.offsetY
        const before = world(c, x, y)
        const overview = Math.min(view.width / (2 * this.map.halfWidth), view.height / (2 * this.map.halfHeight))
        c.zoom = clamp(c.zoom * ratio, overview, 123)
        const after = world(c, x, y)
        this.move((after.x - before.x) * c.zoom, (after.y - before.y) * c.zoom)
    }

    at(x: number, y: number) {
        return this.map.nearest(world(this.camera, x, y))
    }

    set(frame: Scene, time: number, reset = false) {
        const previous = this.cells
        const before = this.frame
        this.frame = frame
        this.cells = new Map(frame.Cells.map(c => [c.ID, c]))
        this.anchors.clear()
        for (const l of frame.Filaments ?? []) {
            this.anchors.set(l.From, l)
            if (this.cells.has(l.To)) this.anchors.set(l.To, l)
        }
        document.getElementById("coast")!.hidden = this.anchors.size === 0
        if (reset) {
            this.coastal = this.anchors.size > 0
            this.pullback = undefined
            this.flashes = []
            this.grips = []
            this.aim = 0
            return
        }
        if (this.following && before.Regulation.Remaining !== frame.Regulation.Remaining) this.fit(time)
        for (const hit of frame.Hits ?? []) {
            this.flashes.push({at: time, id: hit.Tile, freed: hit.Freed, you: hit.You})
            if (hit.Freed) {
                for (const from of this.land(hit.Tile).Links ?? []) {
                    if (this.cells.has(from)) this.grips.push({at: time, id: hit.Tile, from, growing: false})
                }
            }
        }
        for (const c of frame.Cells) {
            const was = previous.get(c.ID)
            if (!was) {
                const links = this.land(c.ID).Links ?? []
                const from = links.find(n => previous.has(n) && this.cells.has(n)) ?? links.find(n => this.cells.has(n))
                if (from) this.grips.push({at: time, id: c.ID, from, growing: true})
            }
            if (was && c.HP > was.HP) this.flashes.push({at: time, id: c.ID, freed: false, you: false, healed: true})
        }
    }

    private land(id: number) {
        return this.map.byId.get(id)!
    }

    private screen(id: number) {
        const t = this.land(id)
        return project(this.camera, t.X, t.Y)
    }

    paint(now: number, phase: number, crossing = true) {
        const g = this.g,
            v = this.camera
        const shot = this.pullback
        if (shot) {
            const t = clamp((now - shot.start) / 630, 0, 1)
            const ease = 1 - (1 - t) ** 3
            for (const key of ["x", "y", "zoom"] as const) {
                v[key] = shot.from[key] + (shot.to[key] - shot.from[key]) * ease
            }
            if (t >= 1) this.pullback = undefined
        }
        const z = v.zoom
        if (this.needsTerrain) {
            this.map.paint(shot?.to ?? v)
            this.needsTerrain = false
        }
        // A fast replay may advance several ticks before a single draw.
        // Only the last footprint needs a new height field.
        this.tissue.update(this.frame, this.cells)
        g.setTransform(1, 0, 0, 1, 0, 0)
        if (shot) {
            // Draw the terrain once per beat. Scale that cache and the
            // live tissue around the same point during the pullback.
            const k = z / shot.to.zoom
            const x = ((v.width * (1 - k)) / 2 + (shot.to.x - v.x) * z) * v.pixel
            const y = ((v.height * (1 - k)) / 2 + (shot.to.y - v.y) * z) * v.pixel
            g.drawImage(this.map.cache, x, y, v.width * v.pixel * k, v.height * v.pixel * k)
        } else g.drawImage(this.map.cache, 0, 0)
        g.setTransform(v.pixel, 0, 0, v.pixel, 0, 0)
        if (reduced.matches) phase = 0.45
        const erupting = this.frame.Regulation.Remaining
        if (erupting) {
            g.fillStyle = "rgba(17,5,21," + (0.25 * erupting) / 10 + ")"
            g.fillRect(0, 0, v.width, v.height)
        }
        g.save()
        g.translate(v.width / 2 - v.x * z, v.height / 2 - v.y * z)
        g.scale(z, z)
        if (erupting >= 9) this.probes(phase)
        const links = this.frame.Filaments
        const draw = (l: Filament, lit: boolean) =>
            strand(g, this.land(l.From), this.land(l.To), l, z, phase, crossing ? phase : 0, lit, reduced.matches ? 0 : now / 1300)
        if (links?.length) {
            for (const l of links) if (l.From !== this.aim && l.To !== this.aim) draw(l, false)
            for (const l of links) if (l.From === this.aim || l.To === this.aim) draw(l, true)
        }
        this.spread(now, phase)
        g.restore()
        this.spore(phase)
        this.pulse(phase)
        const lobes = new Map<number, number>()
        for (const c of this.frame.Cells) {
            if (c.Core) lobes.set(c.Core, (lobes.get(c.Core) ?? 0) + 1)
        }
        for (const h of this.frame.Hearts) {
            const center = this.screen(h.ID)
            const strength = h.Energy / h.Max
            const tissue = Math.sqrt((lobes.get(h.ID) ?? 1) / (h.Mature ? 19 : 7))
            const level = h.Level || (h.Mature ? 2 : 1)
            const r = z * (h.Mature ? 3.04 + 0.24 * level : 2.16) * tissue * (0.78 + 0.22 * strength)
            if (center.x + r < 0 || center.x - r > v.width || center.y + r < 0 || center.y - r > v.height) continue
            g.save()
            g.translate(center.x, center.y)
            g.rotate(((h.ID % 27) - 13) * 0.023)
            const drawing = this.cells.get(h.ID)?.Contracting
            if (drawing && !reduced.matches) {
                const squeeze = Math.max(0, Math.sin(phase * TAU)) ** 4
                g.scale(1 - 0.18 * squeeze, 1 - 0.11 * squeeze)
            }
            g.shadowColor = drawing ? "rgba(161,80,209,.88)" : "rgba(0,0,0,.92)"
            g.shadowBlur = z * 0.39
            g.shadowOffsetY = z * 0.19
            g.drawImage(this.heart.paint(phase, 0.39 + 0.61 * strength, level), -r, -r, r * 2, r * 2)
            g.restore()
        }
        for (const c of this.frame.Cells) {
            if (c.Gestation > 0) this.egg(c, phase)
        }
        this.marks()
        this.feedback(now)
        const shade = g.createRadialGradient(
            v.width / 2,
            v.height * 0.44,
            Math.min(v.width, v.height) * 0.19,
            v.width / 2,
            v.height * 0.44,
            Math.hypot(v.width, v.height) * 0.61
        )
        shade.addColorStop(0, "rgba(3,8,22,0)")
        shade.addColorStop(0.64, erupting ? "rgba(16,3,21,.29)" : "rgba(6,11,26,.12)")
        shade.addColorStop(1, erupting ? "rgba(12,1,18,.89)" : "rgba(3,7,18,.66)")
        g.fillStyle = shade
        g.fillRect(0, 0, v.width, v.height)
    }

    // Thin exploratory strands reach over the neighbouring flags before
    // the first beat. The tile beneath stays visibly intact until occupied.
    private probes(phase: number) {
        const g = this.g
        const origin = this.land(this.frame.Regulation.Origin)
        const rnd = random(origin.ID)
        const time = TAU * phase
        g.save()
        g.translate(origin.X, origin.Y)
        g.lineCap = "round"
        for (let i = 0; i < 19; i++) {
            const angle = (TAU * (i + rnd() * 0.68)) / 19
            const length = 0.88 + rnd() * 1.34 + 0.1 * Math.sin(time + i)
            const width = 0.032 + 0.094 * rnd() ** 2
            const drift = rnd() * TAU
            const bend = (rnd() - 0.5) * 0.8
            g.save()
            g.rotate(angle)
            let px = 0,
                py = 0
            for (let j = 1; j <= 21; j++) {
                const u = j / 21,
                    x = length * u
                const y =
                    (Math.sin(drift + 6 * u) * 0.2 +
                        bend * u +
                        Math.sin(17 * u + drift + Math.sin(time) * 0.85) * 0.065 +
                        Math.sin(9 * u + time + drift) * 0.052) *
                    Math.sqrt(u)
                const r = width * (1 - u) ** 1.37 + 0.003
                g.beginPath()
                g.moveTo(px, py)
                g.lineTo(x, y)
                g.lineWidth = 2 * r
                g.strokeStyle = "#030108"
                g.stroke()
                g.beginPath()
                g.moveTo(px, py - r * 0.6)
                g.lineTo(x, y - r * 0.6)
                g.lineWidth = r * 0.21
                g.strokeStyle = "rgba(165,135,192,.65)"
                g.stroke()
                if (j === 9 || j === 14) {
                    const side = (i + j) % 2 === 0 ? -1 : 1
                    g.beginPath()
                    g.moveTo(x, y)
                    g.quadraticCurveTo(x + 0.09, y + side * 0.24, x + 0.33, y + side * (0.35 + 0.09 * Math.sin(time + i)))
                    g.quadraticCurveTo(x + 0.12, y + side * 0.21, x + 0.075, y)
                    g.fillStyle = "#08050b"
                    g.fill()
                }
                px = x
                py = y
            }
            g.restore()
        }
        g.restore()
    }

    // Let the flag show between probing filaments until the sheet closes.
    // Cutting the cell snaps the same strands back towards living neighbours.
    private spread(now: number, phase: number) {
        const g = this.g,
            z = this.camera.zoom
        this.grips = this.grips.filter(
            a => now - a.at < 440 && this.cells.has(a.id) === a.growing && this.cells.has(a.from)
        )
        if (reduced.matches || (z < 15 && !this.frame.Regulation.Remaining) || !this.grips.length) {
            this.tissue.draw(g, z, phase, this.frame)
            return
        }
        g.save()
        const film = new Path2D()
        film.rect(-60, -60, 120, 120)
        for (const a of this.grips) {
            if (!a.growing) continue
            const t = this.land(a.id),
                base = this.land(a.from)
            const f = (now - a.at) / 440
            const radius = 1 - f * f
            const x = t.X + (t.X - base.X) * 0.32 * (1 - radius)
            const y = t.Y + (t.Y - base.Y) * 0.32 * (1 - radius)
            for (const [i, p] of t.corners.entries()) {
                const px = x + (p.x - t.X) * radius,
                    py = y + (p.y - t.Y) * radius
                if (i === 0) film.moveTo(px, py)
                else film.lineTo(px, py)
            }
            film.closePath()
        }
        g.clip(film, "evenodd")
        this.tissue.draw(g, z, phase, this.frame)
        g.restore()
        for (const grip of this.grips) {
            const tip = this.land(grip.id),
                base = this.land(grip.from)
            const rnd = random(grip.id ^ grip.from)
            const f = (now - grip.at) / 440
            const length = grip.growing ? 1 - (1 - f) ** 3 : (1 - f) ** 2
            g.save()
            g.translate(base.X, base.Y)
            g.rotate(Math.atan2(tip.Y - base.Y, tip.X - base.X))
            for (let i = 0; i < 7; i++) {
                const x = 0.35 + length * (0.41 + rnd() * 0.57)
                const y = (rnd() - 0.5) * 0.95
                const curve = y * 0.5 + (rnd() - 0.5) * 0.52 * Math.sin(Math.PI * f)
                const width = (0.028 + rnd() * 0.085) * (grip.growing ? 0.9 : length)
                g.beginPath()
                g.moveTo(0.27, y * 0.27 - width)
                g.quadraticCurveTo(0.59, curve - width, x, y)
                g.quadraticCurveTo(0.59, curve + width, 0.27, y * 0.27 + width)
                g.fillStyle = "#030207"
                g.fill()
                g.lineWidth = 0.013
                g.strokeStyle = "rgba(132,111,163,.38)"
                g.stroke()
            }
            g.restore()
        }
    }

    private pulse(phase: number) {
        const z = this.camera.zoom,
            g = this.g
        // The vein to each neighbour carries the same contraction. Once cut,
        // a missing cell immediately invalidates the animated route.
        for (const transfer of this.frame.Transfers ?? []) {
            const path = transfer.Path
            if (path.some(id => !this.cells.has(id))) continue
            const at = ((phase - 0.1) * (path.length - 1)) / 0.86
            g.save()
            g.lineCap = "round"
            for (let i = 1; i < path.length; i++) {
                // The marine segment has its own moving pulse.
                if (!this.land(path[i - 1]).Links?.includes(path[i])) continue
                const a = this.screen(path[i - 1]),
                    b = this.screen(path[i])
                const peak = Math.exp(-((at - i) ** 2) / 1.45)
                g.beginPath()
                g.moveTo(a.x, a.y)
                g.lineTo(b.x, b.y)
                g.lineWidth = z * (0.15 + peak * 0.16)
                g.strokeStyle = "rgba(0,0,0,.74)"
                g.stroke()
                g.strokeStyle = "rgba(177,154,209," + (0.18 + 0.71 * peak) + ")"
                g.lineWidth = z * (0.041 + 0.082 * peak)
                g.stroke()
            }
            g.restore()
        }
    }

    private egg(c: Cell, phase: number) {
        const g = this.g,
            t = this.screen(c.ID)
        const r = this.camera.zoom * (0.62 + c.Gestation / 214) * (1 - 0.04 * Math.sin(TAU * phase))
        g.save()
        g.translate(t.x, t.y)
        g.rotate(0.22)
        g.scale(r, r * 1.19)
        const sheen = g.createRadialGradient(-0.36, -0.54, 0.02, -0.12, -0.16, 1.09)
        sheen.addColorStop(0, "#e1cce3")
        sheen.addColorStop(0.11, "#7b6985")
        sheen.addColorStop(0.26, "#382743")
        sheen.addColorStop(0.6, "#100817")
        sheen.addColorStop(0.89, "#010104")
        sheen.addColorStop(1, "#60436b")
        g.beginPath()
        g.arc(0, 0, 1, 0, TAU)
        g.fillStyle = sheen
        g.fill()
        g.clip()
        const rnd = random(c.ID)
        for (let i = 0; i < 16; i++) {
            g.beginPath()
            g.moveTo(0, 1.13)
            const x = rnd() * 2 - 1
            g.bezierCurveTo(x, 0.8, x + 0.24, rnd() * 2 - 1, x * 1.04, -rnd() * 0.94)
            g.strokeStyle = "rgba(137,101,147,.46)"
            g.lineWidth = 0.006 + 0.021 * rnd()
            g.stroke()
        }
        g.restore()
        if (r > 12) {
            g.beginPath()
            g.arc(t.x, t.y, r * 1.27, -TAU / 4, TAU * (c.Gestation / 100 - 0.25))
            g.strokeStyle = "#ffcf57"
            g.lineWidth = 2.8
            g.stroke()
        }
    }

    private marks() {
        const g = this.g,
            z = this.camera.zoom
        const size = clamp(z / 47, 0.55, 1.17)
        for (const c of this.frame.Cells) {
            const link = this.anchors.get(c.ID)
            if (!c.Open && c.ID !== this.aim && !link) continue
            const at = this.screen(c.ID)
            if (at.x < -z || at.y < -z || at.x > this.camera.width + z || at.y > this.camera.height + z) continue
            g.save()
            g.translate(at.x, at.y)
            const land = this.land(c.ID)
            g.beginPath()
            for (const p of land.corners) g.lineTo((p.x - land.X) * z, (p.y - land.Y) * z)
            g.closePath()
            if (c.ID === this.aim) {
                g.strokeStyle = c.Open ? "#ffe681" : "#b2a1be"
                g.fillStyle = c.Open ? "rgba(255,215,95,.24)" : "rgba(228,215,250,.1)"
                g.lineWidth = 2.3
                g.fill()
            } else {
                g.strokeStyle = c.Dying ? "rgba(255,162,115,.56)" : "rgba(229,219,255,.28)"
                g.lineWidth = z < 22 ? 0.54 : 0.97
            }
            g.stroke()
            if (link) {
                anchor(g, c, z, this.aim === link.From || this.aim === link.To)
            } else if (c.Open && (z >= 23 || c.ID === this.aim || c.HP < 3 || c.Capacity > 0)) {
                g.scale(size, size)
                g.lineWidth = 2.1
                g.strokeStyle = "#0c0a15"
                g.fillStyle = c.Dying ? "#ffae91" : c.Core ? "#ffcf57" : "#a8ddce"
                if (c.Capacity > 0) {
                    g.beginPath()
                    g.arc(0, 0, 13, 0, TAU)
                    g.fillStyle = "#ffcf57"
                    g.fill()
                    g.stroke()
                    g.font = c.HP >= 100 ? "bold 10px system-ui" : "bold 14px system-ui"
                    g.textAlign = "center"
                    g.textBaseline = "middle"
                    g.fillStyle = "#0c0a15"
                    g.fillText(String(c.HP), 0, 0)
                } else if (c.HP === 1) {
                    g.beginPath()
                    g.arc(0, 0, 4.5, 0, TAU)
                    g.fillStyle = c.Core ? "#ffcf57" : "#edfff9"
                    g.stroke()
                    g.fill()
                } else {
                    if (c.HP === 3) g.translate(-6.2, 0)
                    for (let i = 1; i < c.HP; i++) {
                        g.stroke(shield)
                        g.fill(shield)
                        g.beginPath()
                        g.moveTo(0, -4)
                        g.lineTo(0, 4)
                        g.strokeStyle = "rgba(24,60,67,.4)"
                        g.lineWidth = 1.1
                        g.stroke()
                        g.lineWidth = 2.1
                        g.strokeStyle = "#0c0a15"
                        g.translate(12.4, 0)
                    }
                }
            }
            g.restore()
        }
    }

    private feedback(now: number) {
        const g = this.g,
            z = this.camera.zoom
        this.flashes = this.flashes.filter(f => now - f.at <= (f.freed ? 750 : 380))
        for (const f of this.flashes) {
            const p = this.screen(f.id),
                u = (now - f.at) / (f.freed ? 750 : 380)
            const r = (reduced.matches ? 0.4 : 0.18 + 0.56 * Math.sqrt(u)) * z
            g.save()
            g.globalAlpha = 1 - u
            g.strokeStyle = f.healed ? "#bda0fe" : f.freed ? "#fede84" : f.you ? "#f5fffa" : "#7fcbff"
            g.lineWidth = Math.max(1.8, 0.075 * z * (1 - u))
            g.beginPath()
            g.arc(p.x, p.y, r, 0, TAU)
            g.stroke()
            if (f.freed && !reduced.matches) {
                const rng = random(f.id)
                g.fillStyle = "#090714"
                for (let n = 0; n < 13; n++) {
                    const a = rng() * TAU,
                        magnitude = (0.6 + rng()) * r
                    g.beginPath()
                    g.ellipse(
                        p.x + Math.cos(a) * magnitude,
                        p.y + Math.sin(a) * magnitude,
                        z * 0.085 * (1 - u),
                        z * 0.026,
                        a,
                        0,
                        TAU
                    )
                    g.fill()
                }
                const icon = this.map.flags.get(this.land(f.id).Flag)
                if (icon) g.drawImage(icon, p.x - 12, p.y - u * 40 - 9, 24, 16)
            }
            g.restore()
        }
    }

    // The spore crosses the gap between the two map insets. It has no
    // hit area or supply path. Only the server can create the new heart.
    private spore(phase: number) {
        const {Origin, Spore, SporeIn, Remaining} = this.frame.Regulation
        if (!Spore || !Remaining || SporeIn > 3 || (!SporeIn && !this.cells.has(Spore))) return
        const g = this.g, a = this.screen(Origin), b = this.screen(Spore)
        const length = Math.hypot(b.x - a.x, b.y - a.y)
        const rise = Math.min(64, length * 0.13)
        const travel = reduced.matches ? 1 : Math.min(1, (3 - SporeIn + phase) / 3)
        const t = travel * travel * (3 - 2 * travel)
        const tail = SporeIn ? 1 : Math.max(0, (Remaining - phase - 2) / 4)
        if (tail <= 0) return
        g.save()
        g.translate(a.x, a.y)
        g.rotate(Math.atan2(b.y - a.y, b.x - a.x))
        g.lineCap = "round"
        for (let i = 0; i < 5; i++) {
            g.beginPath()
            for (let j = 0; j <= 90; j++) {
                const u = t * j / 90
                const spread = Math.sin(u * Math.PI) * (1 - j / 90)
                const wiggle = Math.sin(u * 18 + i * 5 + t * 7) * (i + 1) * 2.7
                g.lineTo(u * length, Math.sin(Math.PI * u) * rise + spread * wiggle)
            }
            g.globalAlpha = tail * (i ? 0.65 : 0.95)
            g.strokeStyle = "#090311"
            g.lineWidth = i ? 1.6 : 5
            g.stroke()
            g.strokeStyle = "#b994f7"
            g.lineWidth = i ? 0.4 : 1
            g.stroke()
        }
        if (SporeIn && !reduced.matches) {
            g.translate(t * length, Math.sin(t * Math.PI) * rise)
            g.rotate(Math.atan2(Math.cos(t * Math.PI) * Math.PI * rise, length))
            g.globalAlpha = 1
            g.shadowColor = "#be91ff"
            g.shadowBlur = 14
            const ink = g.createRadialGradient(2, -3, 0, 0, 0, 10)
            ink.addColorStop(0, "#ecd6ff")
            ink.addColorStop(0.26, "#4a255f")
            ink.addColorStop(0.62, "#040109")
            ink.addColorStop(1, "#130923")
            g.fillStyle = ink
            g.beginPath()
            g.ellipse(0, 0, 13, 8, 0, 0, TAU)
            g.fill()
        }
        g.restore()
    }

    center(id: number): Point {
        return this.screen(id)
    }
}
