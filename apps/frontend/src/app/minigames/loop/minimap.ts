import type {Province} from "./province.ts"
import type {Battle} from "./sim.ts"


const EMPTY = [24, 32, 46, 150]
const FRAME = "rgba(255,255,255,0.85)"

export class Minimap {
    private readonly tiles: HTMLCanvasElement
    private readonly tileContext: CanvasRenderingContext2D
    private readonly image: ImageData
    private readonly tileOfPixel: Int32Array
    private readonly rgb: number[][]
    private readonly light: number[][]
    private readonly context: CanvasRenderingContext2D

    constructor(private readonly canvas: HTMLCanvasElement, private readonly province: Province, private readonly colours: string[]) {
        const width = Math.ceil(province.maxX - province.minX) + 2
        const height = Math.ceil(province.maxY - province.minY) + 2
        this.tiles = document.createElement("canvas")
        this.tiles.width = width
        this.tiles.height = height
        this.tileContext = this.tiles.getContext("2d")!
        this.image = this.tileContext.createImageData(width, height)
        this.tileOfPixel = new Int32Array(width * height)
        for (let py = 0; py < height; py++) {
            for (let px = 0; px < width; px++) {
                this.tileOfPixel[py * width + px] = province.tileAt(province.minX - 1 + px + 0.5, province.maxY + 1 - py - 0.5)
            }
        }
        this.rgb = colours.map(rgbOf)
        this.light = this.rgb.map(([r, g, b]) => [r + (255 - r) * 0.55, g + (255 - g) * 0.55, b + (255 - b) * 0.55])
        this.context = canvas.getContext("2d")!
        canvas.style.aspectRatio = `${width} / ${height}`
    }

    draw(shown: Uint8Array, battle: Battle, corners: {x: number, y: number}[]) {
        const data = this.image.data
        for (let i = 0; i < this.tileOfPixel.length; i++) {
            const tile = this.tileOfPixel[i]
            const at = i * 4
            if (tile < 0) {
                data[at + 3] = 0
                continue
            }
            const trail = battle.trailOf[tile]
            const owner = shown[tile]
            const colour = trail > 0 ? this.light[trail - 1] : owner > 0 ? this.rgb[owner - 1] : EMPTY
            data[at] = colour[0]
            data[at + 1] = colour[1]
            data[at + 2] = colour[2]
            data[at + 3] = colour[3] ?? 255
        }
        this.tileContext.putImageData(this.image, 0, 0)

        const canvas = this.canvas
        const dpr = Math.min(window.devicePixelRatio || 1, 2)
        const width = Math.round(canvas.clientWidth * dpr), height = Math.round(canvas.clientHeight * dpr)
        if (width === 0 || height === 0) return
        if (canvas.width !== width || canvas.height !== height) {
            canvas.width = width
            canvas.height = height
        }
        const ctx = this.context
        ctx.clearRect(0, 0, width, height)
        ctx.imageSmoothingEnabled = false
        ctx.drawImage(this.tiles, 0, 0, width, height)
        const scale = width / this.tiles.width
        const p = this.province
        const toX = (x: number) => (x - p.minX + 1) * scale
        const toY = (y: number) => (p.maxY + 1 - y) * scale

        if (corners.length >= 3) {
            ctx.save()
            ctx.beginPath()
            ctx.rect(0, 0, width, height)
            ctx.clip()
            ctx.beginPath()
            corners.forEach((c, k) => k === 0 ? ctx.moveTo(toX(c.x), toY(c.y)) : ctx.lineTo(toX(c.x), toY(c.y)))
            ctx.closePath()
            ctx.strokeStyle = FRAME
            ctx.lineWidth = 1.2 * dpr
            ctx.stroke()
            ctx.restore()
        }

        for (const player of battle.players) {
            if (!player.alive) continue
            const r = (player.human ? 4 : 3) * dpr
            ctx.beginPath()
            ctx.arc(toX(player.x), toY(player.y), r, 0, Math.PI * 2)
            ctx.fillStyle = this.colours[player.index - 1]
            ctx.fill()
            ctx.lineWidth = (player.human ? 2 : 1.5) * dpr
            ctx.strokeStyle = player.human ? "#FFFFFF" : "#05070D"
            ctx.stroke()
        }
    }
}

function rgbOf(hex: string): number[] {
    const value = parseInt(hex.slice(1), 16)
    return [(value >> 16) & 255, (value >> 8) & 255, value & 255]
}
