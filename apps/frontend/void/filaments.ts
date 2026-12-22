import type {Cell, Filament, Scene} from "./engine"
import {TAU, type Land} from "./terrain"

// The two shores and the tick counter come from Planet. Water has no hit
// target. Only a paid approach, a living connection or a dying stump is drawn.
const travel = 4
const charge = 4
const bud = travel + charge + 1

export function crossingStatus(scene: Scene) {
    const links = scene.Filaments
    if (!links?.length) return ""
    const live = links.filter(l => !l.Remaining).length
    const moving = links.filter(l => l.Remaining > 0 && l.Remaining <= travel).length
    if (live) return live + (live > 1 ? " filaments actifs" : " filament actif")
    const n = moving || links.length
    return n + (n > 1 ? " filaments" : " filament") + (moving ? " en mer" : " en formation")
}

export function crossingGuide(scene: Scene) {
    if (!scene.Filaments?.length) return ""
    if (scene.Filaments.some(l => l.Remaining === 0)) return "Frappe 3 fois un point doré sur l’une des deux rives."
    return "Frappe 3 fois le même point doré avant l’arrivée."
}

export function anchor(g: CanvasRenderingContext2D, c: Cell, zoom: number, lit: boolean) {
    const radius = Math.max(2.6, Math.min(zoom * 0.29, 17))
    g.lineWidth = Math.max(1.3, radius * 0.37)
    g.lineCap = "butt"
    g.beginPath()
    g.arc(0, 0, radius, 0, TAU)
    g.fillStyle = "#19101a"
    g.strokeStyle = "#090610"
    g.fill()
    g.stroke()
    for (let i = 0; i < 3; i++) {
        const a = i * TAU / 3 - Math.PI / 2
        g.beginPath()
        g.arc(0, 0, radius * 0.88, a + 0.13, a + TAU / 3 - 0.13)
        g.strokeStyle = i >= c.HP ? "#514652" : lit ? "#fff6b8" : c.Dying ? "#ff8e69" : "#ffce63"
        g.stroke()
    }
    g.beginPath()
    g.arc(0, 0, radius * (lit ? 0.49 : 0.32), 0, TAU)
    g.fillStyle = lit ? "#fff" : "#ffeab1"
    g.fill()
}

// Draw the moving skin along the route in local coordinates. The two
// endpoints are pinned to their real tiles even when the map rotates.
export function strand(
    g: CanvasRenderingContext2D,
    a: Land,
    b: Land,
    link: Filament,
    zoom: number,
    phase: number,
    tick: number,
    lit: boolean,
    time: number
) {
    const dx = b.X - a.X, dy = b.Y - a.Y
    const span = Math.hypot(dx, dy)
    if (!span) return
    const seed = link.From % 113
    const connected = link.Remaining === 0
    const loaded = link.Remaining === bud ? 0 : Math.min(1, (travel + charge - link.Remaining + tick) / charge)
    const advance = Math.min(1, Math.max(0, (travel - link.Remaining + tick) / travel))
    const coil = Math.min(span * 0.42, 2.7 + 0.95 * Math.cos(seed))
    const length = connected ? span : (0.44 + (coil - 0.44) * loaded) * (1 - advance) + span * advance
    const steps = Math.max(8, Math.min(58, Math.ceil(length * 4)))
    const width = 0.141 + 0.066 * Math.sin(seed * 3.2)
    const beat = (phase + seed * 0.037) % 1
    const swell = new Path2D(), ridge = new Path2D(), gleam = new Path2D()
    const lower = []
    g.save()
    g.translate(a.X, a.Y)
    g.rotate(Math.atan2(dy, dx))
    let tip = 0
    for (let i = 0; i <= steps; i++) {
        const t = i / steps, x = length * t, u = x / span
        const wave = Math.sin(u * Math.PI)
        const pulse = Math.exp(-((u - beat) ** 2) * 145)
        const curl = t ** 3 * (1 - advance) * 0.33 * Math.sin(4 * t + time * 2.1 + seed)
        const y = curl + wave * (0.34 * Math.sin(6.7 * u + seed + time) + 0.16 * Math.sin(2.1 * x + 3 * time + seed * 0.7))
        const base = width * (1 + pulse * 0.75 + 0.21 * Math.sin(6 * x + seed - time) + 0.14 * Math.sin(11 * x + seed))
        const flare = 0.34 * (Math.exp(-1.5 * x) + (connected ? Math.exp(-1.5 * (span - x)) : 0))
        const r = (base + flare) * (connected ? 1 : 1 - t ** 4)
        swell.lineTo(x, y - r)
        lower.push([x, y + r])
        ridge.lineTo(x, y - r * 0.57)
        if (pulse > 0.38) gleam.lineTo(x, y - r * 0.67)
        tip = y
    }
    for (let i = steps; i >= 0; i--) swell.lineTo(lower[i][0], lower[i][1])
    swell.closePath()
    g.lineJoin = "round"
    g.lineCap = "round"
    g.save()
    g.translate(0.06, 0.105)
    g.lineWidth = 0.14
    g.strokeStyle = "#0204134a"
    g.stroke(swell)
    g.restore()
    g.strokeStyle = lit ? "#ffcc69" : "#6447869c"
    g.lineWidth = (lit ? 3.3 : 1.15) / zoom
    g.stroke(swell)
    g.fillStyle = "#020105"
    g.fill(swell)
    g.strokeStyle = lit ? "#ffde8a" : "#4d3e61"
    g.lineWidth = Math.max(0.7 / zoom, width * 0.31)
    g.stroke(ridge)
    g.strokeStyle = lit ? "#fff3c9" : "#b5a2cf"
    g.lineWidth = Math.max(0.6 / zoom, width * 0.21)
    g.stroke(gleam)
    if (!connected) {
        // Fine, asymmetric feelers reach beyond each tip. They do not
        // confer a hit target or imply occupation of any water tile.
        const reach = 1 - advance
        for (let j = 0; j < 1 + (seed % 3); j++) {
            const sign = (seed + j) % 2 ? -1 : 1
            const curl = sign * (0.31 + Math.sin(seed + time * 3 + j) * 0.22) * reach
            const end = length + (0.51 - j * 0.19) * reach
            g.beginPath()
            g.moveTo(length - 0.19, tip - 0.045)
            g.bezierCurveTo(length + 0.14, tip, length + 0.19, tip + curl, end, tip + 0.69 * curl)
            g.quadraticCurveTo(length + 0.23, tip + curl * 1.13, length - 0.2, tip + 0.079)
            g.fillStyle = "#06030b"
            g.fill()
        }
    }
    g.restore()
}
