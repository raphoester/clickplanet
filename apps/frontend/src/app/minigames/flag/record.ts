import clock from "../../art/clock.svg"
import finish from "../../art/finish.svg"
import target from "../../art/target.svg"
import {flagPictureUrl} from "../../flags/flagPicture.ts"
import {flagCatalog} from "../../flags/flagsStore.ts"
import type {Province} from "../loop/province.ts"
import {drawFlight} from "./recordFlight.ts"
import type {FlagSetup, Point} from "./types.ts"

export type FlagRecord = {team: number, ticks: number, trail: Point[], interceptions: number}
type Labels = {country: string, province: string, duration: string, interceptions: string, length: string}

const WIDTH = 1080
const HEIGHT = 1350
const TITLE = "Flag Chase"
const BRAND = "ClickPlanet"

type Context = CanvasRenderingContext2D
type Token = (name: string) => string

async function image(url: string) {
    const picture = new Image()
    picture.crossOrigin = "anonymous"
    picture.src = url
    await picture.decode()
    return picture
}

export async function recordImage(province: Province, setup: FlagSetup, record: FlagRecord, labels: Labels): Promise<Blob> {
    const style = getComputedStyle(document.documentElement)
    const token: Token = name => style.getPropertyValue(`--${name}`).trim()
    const code = setup.teams[record.team]
    const letters = TITLE + BRAND + Object.values(labels).join(" ")
    const [planet, timer, distance, hits, flag, faces] = await Promise.all([
        image("/static/logo-planet.svg"), image(clock), image(finish), image(target),
        flagCatalog().knows(code) ? image(flagPictureUrl(code)).catch(() => undefined) : undefined,
        document.fonts.load(`48px ${token("font-display")}`, letters).catch(() => []),
        document.fonts.load(`800 48px ${token("font-text")}`, letters).catch(() => []),
    ])

    const canvas = document.createElement("canvas")
    canvas.width = WIDTH
    canvas.height = HEIGHT
    const ctx = canvas.getContext("2d")
    if (!ctx) throw new Error("Cannot draw the record")
    ctx.lineJoin = ctx.lineCap = "round"
    ctx.textAlign = "center"
    sky(ctx, token)
    drawFlight(ctx, token, province, record.trail, flag)
    const display = token("font-display")
    const weight = faces.length ? "" : "800 "
    const text = token("font-text")
    const ink = token("ink")
    const white = token("text")

    const label = (value: string, x: number, y: number, room: number, size: number, fill: string | CanvasGradient, small = false) => {
        if (!value) return
        const font = (px: number) => small ? `800 ${px}px ${text}` : `${weight}${px}px ${display}`
        ctx.font = font(size)
        const natural = ctx.measureText(value)
        const height = natural.actualBoundingBoxAscent + natural.actualBoundingBoxDescent
        const fitted = size * Math.min(1, room / natural.width, 110 / height)
        ctx.font = font(fitted)
        const bounds = ctx.measureText(value)
        const base = y + (bounds.actualBoundingBoxAscent - bounds.actualBoundingBoxDescent) / 2
        ctx.lineWidth = fitted * (small ? 0.1 : 0.14)
        ctx.strokeStyle = ink
        ctx.shadowColor = ink
        ctx.shadowOffsetY = ctx.lineWidth * 0.65
        ctx.strokeText(value, x, base)
        ctx.shadowColor = "transparent"
        ctx.fillStyle = fill
        ctx.fillText(value, x, base)
    }

    ctx.font = `${weight}50px ${display}`
    ctx.drawImage(planet, 502 - ctx.measureText(BRAND).width / 2, 16, 64, 64)
    label(BRAND, 578, 48, 450, 50, white)
    ctx.save()
    ctx.translate(540, 165)
    ctx.rotate(-0.055)
    const gold = ctx.createLinearGradient(0, -60, 0, 60)
    gold.addColorStop(0, token("gold-light"))
    gold.addColorStop(0.55, token("gold"))
    gold.addColorStop(1, token("streak"))
    label(TITLE, 0, 0, 866, 152, gold)
    ctx.restore()
    label(labels.province, 540, 289, 904, 48, token("text-soft"), true)

    // One score plate, with the time and the team large enough to read as a thumbnail.
    const plate = (y: number, height: number, fill: string) => {
        ctx.beginPath()
        ctx.roundRect(52, y, 976, height, 48)
        ctx.fillStyle = fill
        ctx.fill()
    }
    plate(1020, 289, ink)
    plate(1020, 276, token("panel-shade"))
    plate(1020, 266, token("panel-light"))
    plate(1029, 257, token("panel"))
    ctx.beginPath()
    ctx.roundRect(52, 1020, 976, 276, 48)
    ctx.lineWidth = 9
    ctx.strokeStyle = ink
    ctx.stroke()
    ctx.fillStyle = token("panel-sunk")
    ctx.beginPath()
    ctx.roundRect(80, 1172, 920, 92, 26)
    ctx.fill()

    const aspect = flag ? flag.naturalWidth / flag.naturalHeight : 1.5
    const h = Math.min(86, 136 / aspect), w = h * aspect
    ctx.font = `${weight}75px ${display}`
    const nameWidth = Math.min(460 - w, Math.ceil(ctx.measureText(labels.country).width))
    const flagX = 344 - (w + 30 + nameWidth) / 2
    ctx.fillStyle = ink
    ctx.fillRect(flagX - 5, 1100 - h / 2, w + 10, h + 14)
    if (flag) ctx.drawImage(flag, flagX, 1105 - h / 2, w, h)
    else {
        ctx.fillStyle = token("text-faint")
        ctx.fillRect(flagX, 1105 - h / 2, w, h)
    }
    label(labels.country, flagX + w + 30 + nameWidth / 2, 1105, nameWidth, 75, white)
    ctx.drawImage(timer, 621, 1060, 90, 90)
    label(labels.duration, 848, 1105, 248, 93, token("gold"))
    ctx.drawImage(distance, 118, 1186, 62, 62)
    label(labels.length, 308, 1218, 226, 48, white, true)
    ctx.drawImage(hits, 468, 1186, 62, 62)
    label(labels.interceptions, 756, 1218, 422, 48, white, true)

    return new Promise((resolve, reject) => canvas.toBlob(
        blob => blob ? resolve(blob) : reject(new Error("Cannot encode the record")), "image/png"))
}

function sky(ctx: Context, token: Token) {
    const light = ctx.createRadialGradient(540, 650, 50, 540, 650, 795)
    light.addColorStop(0, token("panel-light"))
    light.addColorStop(0.68, token("ground-glow"))
    light.addColorStop(1, token("ground"))
    ctx.fillStyle = light
    ctx.fillRect(0, 0, WIDTH, HEIGHT)

    ctx.save()
    ctx.translate(540, 650)
    ctx.fillStyle = token("sheen")
    for (let i = 0; i < 24; i++) {
        ctx.rotate(Math.PI / 12)
        ctx.beginPath()
        ctx.moveTo(0, 0)
        ctx.lineTo(950, -48)
        ctx.lineTo(950, 48)
        ctx.fill()
    }
    ctx.restore()

    ctx.fillStyle = token("sheen")
    ctx.beginPath()
    for (let y = 0; y < HEIGHT; y += 16) {
        for (let x = y % 32 / 2; x < WIDTH; x += 16) {
            const r = (Math.abs(540 - x) - 320) / 48
            if (r <= 0) continue
            ctx.moveTo(x + r, y)
            ctx.arc(x, y, r, 0, 2 * Math.PI)
        }
    }
    ctx.fill()
    for (const [x, y, size] of [[81, 101, 19], [125, 66, 9], [963, 239, 23], [1004, 195, 10],
        [146, 371, 11], [58, 770, 17], [995, 544, 12], [928, 915, 19], [966, 946, 9], [188, 951, 14]]) {
        ctx.save()
        ctx.translate(x, y)
        ctx.scale(size, size)
        ctx.fillStyle = token(size > 15 ? "gold-light" : "text-soft")
        ctx.fill(new Path2D("M0 -1.35 Q.13 -.12 1 0 Q.13 .12 0 1.35 Q-.13 .12 -1 0 Q-.13 -.12 0 -1.35"))
        ctx.restore()
    }
}
