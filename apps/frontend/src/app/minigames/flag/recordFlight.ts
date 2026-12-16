import type {Province} from "../loop/province.ts"
import {bandsOf} from "./weave.ts"
import type {Point} from "./types.ts"

type Context = CanvasRenderingContext2D
type Token = (name: string) => string

// A short flight over a large province can disappear behind the plane.
// Zoom into the record while keeping the north-up coastline in the same frame.
export function drawFlight(ctx: Context, token: Token, province: Province, trail: Point[], code: string, flag?: HTMLImageElement) {
    if (!trail.length) return
    const {minX, maxX, minY, maxY, ground, latticeAngle} = province
    const full = Math.min(912 / (maxX - minX + 1.2), 558 / (maxY - minY + 1.2))
    const xs = trail.map(p => p.x), ys = trail.map(p => p.y)
    const left = Math.min(...xs), right = Math.max(...xs), low = Math.min(...ys), high = Math.max(...ys)
    const close = Math.min(72, 746 / (right - left || 1), 406 / (high - low || 1))
    const zoom = close > full * 1.35
    const scale = zoom ? close : full
    const centreX = zoom ? (left + right) / 2 : (minX + maxX) / 2
    const centreY = zoom ? (low + high) / 2 : (minY + maxY) / 2
    const project = (x: number, y: number) => ({
        x: 540 + (x - centreX) * scale,
        y: 658 - (y - centreY) * scale,
    })

    // Each bit marks the side normal, half a hex step from the centre.
    // The exposed sides include islands and the shores of inland lakes.
    const corners = Array.from({length: 6}, (_, i) => {
        const a = latticeAngle + (i - 0.5) * Math.PI / 3
        return {x: Math.cos(a) * scale / Math.sqrt(3), y: -Math.sin(a) * scale / Math.sqrt(3)}
    })
    const tiles = new Path2D()
    const rim = new Path2D()
    for (let i = 0; i < ground.count; i++) {
        const cell = ground.tile[i]
        if (cell < 0) continue
        const {x, y} = project(province.xs[cell], province.ys[cell])
        if (x < -scale || x > 1080 + scale || y < 300 - scale || y > 1020 + scale) continue
        tiles.moveTo(x + corners[0].x, y + corners[0].y)
        for (let side = 0; side < 6; side++) {
            const a = corners[side], b = corners[(side + 1) % 6]
            tiles.lineTo(x + b.x, y + b.y)
            if (ground.walls[i] & (1 << side)) {
                rim.moveTo(x + a.x, y + a.y)
                rim.lineTo(x + b.x, y + b.y)
            }
        }
        tiles.closePath()
    }

    ctx.save()
    if (zoom) {
        ctx.beginPath()
        ctx.roundRect(52, 344, 976, 636, 48)
        ctx.lineWidth = 18
        ctx.strokeStyle = token("ink")
        ctx.stroke()
        ctx.clip()
    }
    ctx.translate(0, 13)
    ctx.lineWidth = 19
    ctx.strokeStyle = ctx.fillStyle = token("ink")
    ctx.stroke(rim)
    ctx.fill(tiles)
    ctx.translate(0, -5)
    ctx.lineWidth = 17
    ctx.strokeStyle = token("euros-shade")
    ctx.stroke(rim)
    ctx.translate(0, -8)
    ctx.strokeStyle = token("ink")
    ctx.lineWidth = 19
    ctx.stroke(rim)
    ctx.lineWidth = 9
    ctx.strokeStyle = token("prism-1")
    ctx.stroke(rim)
    const light = ctx.createLinearGradient(380, 357, 700, 942)
    light.addColorStop(0, token("quiz"))
    light.addColorStop(0.52, token("euros"))
    light.addColorStop(1, token("euros-shade"))
    ctx.fillStyle = light
    ctx.fill(tiles)
    ctx.strokeStyle = token("sheen")
    ctx.lineWidth = 1.15
    ctx.stroke(tiles)
    ctx.restore()

    const points = trail.map(p => project(p.x, p.y))
    const radius = Math.round(Math.max(12, Math.min(41, 1.42 * scale)))
    const pattern = cloth(ctx, token, radius, code, flag)
    const angle = ribbon(ctx, token, points, radius, pattern)
    const hook = points[points.length - 1]
    ctx.save()
    ctx.translate(hook.x, hook.y)
    ctx.rotate(angle)
    const size = zoom ? 1.4 : 0.88
    ctx.scale(size, size)
    plane(ctx, token)
    ctx.restore()
}

// A repeating swatch lit along one hem, shaded along the other.
function cloth(ctx: Context, token: Token, radius: number, code: string, flag?: HTMLImageElement) {
    const tile = document.createElement("canvas")
    tile.height = 2 * radius
    const width = tile.height - 4 // two pixels of piping on each side
    tile.width = Math.round(width * (flag ? flag.naturalWidth / flag.naturalHeight : 1.5))
    const paint = tile.getContext("2d")!
    paint.fillStyle = token(flag ? "text" : "text-faint")
    paint.fillRect(0, 0, tile.width, tile.height)
    if (flag && bandsOf(code) === "vertical") {
        paint.save()
        paint.translate(tile.width, 2)
        paint.rotate(Math.PI / 2)
        paint.drawImage(flag, 0, 0, width, tile.width)
        paint.restore()
    } else if (flag) paint.drawImage(flag, 0, 2, tile.width, width)
    const fold = paint.createLinearGradient(0, 0, tile.width, 0)
    fold.addColorStop(0, token("ink"))
    fold.addColorStop(0.38, token("text"))
    fold.addColorStop(0.7, "transparent")
    fold.addColorStop(1, token("ink"))
    paint.globalAlpha = 0.17
    paint.fillStyle = fold
    paint.fillRect(0, 0, tile.width, tile.height)
    paint.globalAlpha = 1
    paint.fillStyle = token("gold-light")
    paint.fillRect(0, 0, tile.width, 2)
    paint.fillStyle = token("streak")
    paint.fillRect(0, tile.height - 2, tile.width, 2)
    return ctx.createPattern(tile, "repeat")!
}

function ribbon(ctx: Context, token: Token, points: Point[], radius: number, pattern: CanvasPattern) {
    const path = new Path2D()
    const segments = []
    path.moveTo(points[0].x, points[0].y)
    for (let i = 1; i < points.length; i++) {
        const a = points[i - 1], b = points[i]
        const length = Math.hypot(b.x - a.x, b.y - a.y)
        if (!length) continue
        path.lineTo(b.x, b.y)
        segments.push({a, length, angle: Math.atan2(b.y - a.y, b.x - a.x)})
    }

    ctx.save()
    ctx.translate(0, 6)
    ctx.strokeStyle = token("scrim")
    ctx.lineCap = "butt"
    ctx.lineWidth = 2 * radius + 8
    ctx.stroke(path)
    ctx.translate(0, -6)
    ctx.strokeStyle = token("ink")
    ctx.stroke(path)
    ctx.fillStyle = pattern

    // Cut across the bisector of each bend so the outside hem doesn't gap.
    // Advance the weave by arc length. The newest cloth crosses over older turns.
    let distance = 0, left = 0
    for (let i = 0; i < segments.length; i++) {
        const {a, length, angle} = segments[i]
        const next = segments[i + 1]?.angle ?? angle
        const right = radius * Math.max(-1, Math.min(1, Math.tan((next - angle) / 2)))
        ctx.save()
        ctx.translate(a.x, a.y)
        ctx.rotate(angle)
        ctx.translate(-distance, -radius)
        ctx.beginPath()
        ctx.moveTo(distance - left - 0.7, 0)
        ctx.lineTo(distance + length + right + 0.7, 0)
        ctx.lineTo(distance + length - right + 0.7, 2 * radius)
        ctx.lineTo(distance + left - 0.7, 2 * radius)
        ctx.fill()
        ctx.restore()
        left = right
        distance += length
    }
    ctx.restore()
    return segments.at(-1)?.angle ?? -Math.PI / 4
}

function plane(ctx: Context, token: Token) {
    ctx.translate(25, 0)
    ctx.strokeStyle = token("ink")
    ctx.lineWidth = 5
    ctx.shadowColor = token("scrim")
    ctx.shadowOffsetY = 7
    const wings = new Path2D("M20 0 L-8 -44 Q-12 -49 -20 -45 L-12 0 L-20 45 Q-12 49 -8 44 Z M-20 0 L-36 -21 L-43 -21 L-39 0 L-43 21 L-36 21 Z")
    const gold = ctx.createLinearGradient(0, -44, 0, 44)
    gold.addColorStop(0, token("gold-light"))
    gold.addColorStop(0.42, token("gold"))
    gold.addColorStop(0.68, token("streak"))
    gold.addColorStop(1, token("gold"))
    ctx.fillStyle = gold
    ctx.stroke(wings)
    ctx.fill(wings)
    ctx.shadowColor = "transparent"
    const body = new Path2D("M-39 -5 Q26 -23 44 0 Q26 23 -39 5 Z")
    const shell = ctx.createLinearGradient(0, -10, 0, 10)
    shell.addColorStop(0, token("text"))
    shell.addColorStop(0.6, token("text-soft"))
    shell.addColorStop(1, token("text-faint"))
    ctx.fillStyle = shell
    ctx.stroke(body)
    ctx.fill(body)
    ctx.fillStyle = token("xp")
    ctx.beginPath()
    ctx.ellipse(12, 0, 12, 6.5, 0, 0, Math.PI * 2)
    ctx.fill()
    ctx.lineWidth = 3
    ctx.stroke()
    ctx.strokeStyle = token("text")
    ctx.stroke(new Path2D("M9 -2 L15 -2 M-28 -32 H-45 M-29 32 H-51"))
}
