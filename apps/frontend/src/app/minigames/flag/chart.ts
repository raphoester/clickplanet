import type {Province} from "../loop/province.ts"
import {CREAM, GOLD, INK} from "../plane/draw.ts"
import {flagsOf} from "./objectives.ts"
import type {FlagFrame, Point} from "./types.ts"

const SIZE = 256
const PAD = 28

export function chart(canvas: HTMLCanvasElement, province: Province, teamOf: number[], colours: string[]) {
    const {minX, minY, maxX, maxY, xs, ys} = province
    const scale = (SIZE - PAD * 2) / Math.max(maxX - minX, maxY - minY, 1)
    const x = (n: number) => SIZE / 2 + (n - (maxX + minX) / 2) * scale
    const y = (n: number) => SIZE / 2 - (n - (maxY + minY) / 2) * scale
    const coast = document.createElement("canvas")
    coast.width = coast.height = canvas.width = canvas.height = SIZE
    const terrain = coast.getContext("2d")!
    terrain.fillStyle = "#637185"
    for (let i = 0; i < xs.length; i++) {
        const d = scale * 1.15
        terrain.fillRect(x(xs[i]) - d / 2, y(ys[i]) - d / 2, d, d)
    }
    const ctx = canvas.getContext("2d")!
    const dot = (p: Point, colour: string, radius: number, stroke: string, heading?: number) => {
        ctx.beginPath()
        const cx = x(p.x), cy = y(p.y)
        if (heading === undefined) {
            ctx.arc(cx, cy, radius, 0, Math.PI * 2)
        } else {
            // North is up. Show which way the carrier is actually flying,
            // even while the hook is off screen or the ribbon is still short.
            ctx.moveTo(cx + 2 * radius * Math.cos(heading), cy - 2 * radius * Math.sin(heading))
            ctx.arc(cx, cy, radius, Math.PI / 3 - heading, 5 * Math.PI / 3 - heading)
            ctx.closePath()
        }
        ctx.fillStyle = colour
        ctx.fill()
        ctx.lineWidth = 3
        ctx.strokeStyle = stroke
        ctx.stroke()
    }
    return (frame: FlagFrame, follow: number) => {
        ctx.clearRect(0, 0, SIZE, SIZE)
        ctx.drawImage(coast, 0, 0)
        const flags = flagsOf(frame)
        for (const flag of flags) {
            if (!flag.trail.length) continue
            ctx.beginPath()
            for (const p of flag.trail) ctx.lineTo(x(p.x), y(p.y))
            ctx.lineWidth = Math.max(5, flag.halfWidth * 2 * scale)
            ctx.lineJoin = "round"
            ctx.strokeStyle = colours[teamOf[flag.carrier]]
            ctx.stroke()
        }
        frame.pilots.forEach((p, i) => {
            if (i !== follow) dot(p, colours[teamOf[i]], 6, INK)
        })
        for (const drop of frame.shields ?? []) {
            const cx = x(drop.x), cy = y(drop.y)
            ctx.beginPath()
            ctx.moveTo(cx - 10, cy - 9)
            ctx.lineTo(cx + 10, cy - 9)
            ctx.lineTo(cx + 9, cy + 3)
            ctx.lineTo(cx, cy + 13)
            ctx.lineTo(cx - 9, cy + 3)
            ctx.closePath()
            ctx.fillStyle = "#b36bff"
            ctx.fill()
            ctx.strokeStyle = CREAM
            ctx.lineWidth = 3
            ctx.stroke()
        }
        if (frame.volley) {
            const cx = x(frame.volley.x), cy = y(frame.volley.y)
            ctx.beginPath()
            ctx.moveTo(cx - 13, cy + 6)
            ctx.lineTo(cx - 13, cy - 1)
            ctx.lineTo(cx - 10, cy - 1)
            ctx.lineTo(cx - 10, cy - 11)
            ctx.lineTo(cx - 4, cy - 11)
            ctx.lineTo(cx - 4, cy - 1)
            ctx.lineTo(cx + 4, cy - 1)
            ctx.lineTo(cx + 4, cy - 11)
            ctx.lineTo(cx + 10, cy - 11)
            ctx.lineTo(cx + 10, cy - 1)
            ctx.lineTo(cx + 13, cy - 1)
            ctx.lineTo(cx + 13, cy + 6)
            ctx.lineTo(cx + 4, cy + 6)
            ctx.lineTo(cx, cy + 12)
            ctx.lineTo(cx - 4, cy + 6)
            ctx.closePath()
            ctx.fillStyle = "#ff762f"
            ctx.fill()
            ctx.lineWidth = 3
            ctx.strokeStyle = CREAM
            ctx.stroke()
        }
        for (const flag of flags) if (flag.gust) dot(flag.gust, "#30f7ea", 9, INK)
        for (const flag of flags) dot(flag.hook, GOLD, 12, INK, frame.pilots[flag.carrier]?.heading)
        dot(frame.pilots[follow], colours[teamOf[follow]], 8, CREAM)
    }
}

export function aim(arrow: HTMLElement, target: Point, width: number, height: number) {
    const dx = target.x - width / 2, dy = target.y - height / 2
    const t = Math.min((width / 2 - 30) / Math.abs(dx), (height / 2 - 84) / Math.abs(dy))
    arrow.hidden = t >= 1
    if (t < 1) arrow.style.transform = `translate(${width / 2 + dx * t}px,${height / 2 + dy * t}px) rotate(${Math.atan2(dy, dx)}rad)`
}
