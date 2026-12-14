// The bet picker's small grey planet: the board's tiles drawn on a 2D canvas as a planet seen from the front. No second
// WebGL context and no copy of the board: the camera, the controls, the tile under a finger and the tiles out of sight
// are the main globe's own (OrbitControls, TilePicker, ChunkSight, ClickOrDrag); only the drawing is this file's.
import * as THREE from "three"
import {OrbitControls} from "three/addons/controls/OrbitControls.js"
import {TilePicker} from "@clickplanet/globe/tilePicker.ts"
import {ChunkSight, CULL_SLACK} from "@clickplanet/globe/chunkSight.ts"
import {chunkCount} from "@clickplanet/globe/domain/tileChunks.ts"
import {maxZoomOf} from "@clickplanet/globe/zoom.ts"
import {EARTH_1_SPACING, scaledLength} from "@clickplanet/globe/domain/boardScale.ts"
import {ClickOrDrag} from "@clickplanet/globe/domain/clickOrDrag.ts"
import {endStrayFingers} from "@clickplanet/globe/strayFingers.ts"
import type {BoardGround} from "../viewer/globe.ts"

export type PlanetMarks = {
    own: readonly number[]
    chosen: readonly number[]
    epicentre: number | undefined
}

export type PlanetGround = Pick<BoardGround, "positions" | "cells" | "chunks" | "scale">

// Like the globe, the picture keeps its own colours (DESIGN.md), read from tokens: grey land on a dark sea, the
// player's tiles light, the bet in the "at stake" gold the globe and the room use.
type Paint = {sea: string, rim: string, land: number[], own: string, chosen: string, ring: string, ink: string}

// The whole planet with a margin: zoom 1 is a planet as wide as the canvas.
const LEAST_ZOOM = 0.92
// The main globe's: a tap moves less than this.
const CLICK_TOLERANCE = {mousePx: 6, touchPx: 12}
// The ranges joined as the globe joins its draws.
const MOST_RANGES = 16
const LEAST_GAP = 8192
// At most this many tiles are looked at for a frame: past it, one tile of each run of `stride` is drawn, as wide as
// the run, so the land stays solid and shows no bands.
const LAND_BUDGET = 160_000
// A land dot this many tile spacings wide: the warped lattice leaves specks of sea between narrower dots.
const LAND_DOT = 1.4
// Tiles narrower than this many canvas pixels: the land is drawn at half the canvas's size, then scaled up. A tile is
// then under a pixel either way, and the frame writes a quarter of the pixels.
const HALF_SIZE_BELOW = 1
// The light falls from the front: the land darkens toward the rim and never brightens (docs/terrain.md's rule).
const SHADES = 16
const RIM_LIGHT = 0.55
// The bet and the epicentre fill about this share of the view when the picker opens.
const FRAMED_SHARE = 1 / 3
// A bet of no tile is framed as this many tiles would be.
const FRAMED_LEAST = 40

export class SmallPlanet {
    private readonly camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.01, 100)
    private readonly controls: OrbitControls
    private readonly picker: TilePicker
    private readonly sight: ChunkSight
    private readonly toClip = new THREE.Matrix4()
    private readonly press = new ClickOrDrag(CLICK_TOLERANCE)
    private readonly lifetime = new AbortController()
    private readonly context: CanvasRenderingContext2D
    private readonly spacing: number
    private marks: PlanetMarks = {own: [], chosen: [], epicentre: undefined}
    private paint: Paint | undefined
    private frame: number | undefined
    private image: ImageData | undefined
    // The last frame's cost, for the phone's measure.
    lastDrawMs = 0

    constructor(private readonly canvas: HTMLCanvasElement, private readonly ground: PlanetGround, onTap: (tile: number) => void) {
        const context = canvas.getContext("2d")
        if (!context) throw new Error("no 2D canvas for the small planet")
        this.context = context
        this.spacing = scaledLength(EARTH_1_SPACING, ground.scale)
        this.camera.position.set(0, 0, 5)

        const controls = new OrbitControls(this.camera, canvas)
        controls.minZoom = LEAST_ZOOM
        controls.maxZoom = maxZoomOf(ground.scale)
        controls.enablePan = false
        this.controls = controls
        this.followFinger()
        controls.addEventListener("change", () => {
            this.followFinger()
            this.draw()
        })
        endStrayFingers(canvas, this.lifetime.signal)

        // The panel gives the planet the height it has left: a turned phone or a moved foot resizes it.
        if (typeof ResizeObserver !== "undefined") {
            const resized = new ResizeObserver(() => this.draw())
            resized.observe(canvas)
            this.lifetime.signal.addEventListener("abort", () => resized.disconnect())
        }

        this.picker = new TilePicker(canvas, ground.cells)
        this.sight = new ChunkSight(ground.chunks, new Uint32Array(chunkCount(ground.chunks)), MOST_RANGES, LEAST_GAP)

        const listening = {signal: this.lifetime.signal}
        canvas.addEventListener("pointerdown", (event) => this.press.begin(event), listening)
        canvas.addEventListener("pointermove", (event) => this.press.move(event), listening)
        canvas.addEventListener("pointerup", (event) => this.press.end(event), listening)
        canvas.addEventListener("click", (event) => {
            const spot = this.press.spotOf(event)
            if (!spot) return
            const box = canvas.getBoundingClientRect()
            const tile = this.picker.pick(this.camera, (spot.clientX - box.left) * canvas.width / box.width, (spot.clientY - box.top) * canvas.height / box.height)
            if (tile !== undefined) onTap(tile)
        }, listening)
    }

    // Turns the planet to the tile and zooms so the tiles, around it, fill a third of the view.
    fit(centre: number, tiles: readonly number[]) {
        const p = this.ground.positions
        const at = (centre - 1) * 3
        const direction = new THREE.Vector3(p[at], p[at + 1], p[at + 2])
        let nearest = Math.cos(this.spacing * Math.sqrt(FRAMED_LEAST / Math.PI))
        for (const tile of tiles) {
            const i = (tile - 1) * 3
            nearest = Math.min(nearest, p[i] * direction.x + p[i + 1] * direction.y + p[i + 2] * direction.z)
        }
        const spread = Math.sqrt(Math.max(0, 1 - nearest * nearest)) + this.spacing
        const zoom = Math.min(this.controls.maxZoom, Math.max(LEAST_ZOOM, FRAMED_SHARE / spread))
        // The main globe's aim: the camera on the tile's direction, looking at the centre.
        const distance = this.camera.position.length()
        this.camera.position.copy(direction).setLength(distance)
        this.camera.lookAt(0, 0, 0)
        this.camera.zoom = zoom
        this.camera.updateProjectionMatrix()
        this.followFinger()
        this.controls.update()
        this.draw()
    }

    // The planet turns as fast as the finger moves over its middle: OrbitControls turns 2π per canvas height times
    // rotateSpeed, and the planet's radius spans half the canvas times the zoom. The main globe's 1 / zoom / 1.5 is for
    // its own camera, and turned this one twice as far as the finger.
    private followFinger() {
        this.controls.rotateSpeed = 1 / (Math.PI * this.camera.zoom)
    }

    show(marks: PlanetMarks) {
        this.marks = marks
        this.draw()
    }

    dispose() {
        if (this.frame !== undefined) cancelAnimationFrame(this.frame)
        this.frame = undefined
        this.lifetime.abort()
        this.controls.dispose()
        this.image = undefined
    }

    private draw() {
        if (this.frame !== undefined) return
        this.frame = requestAnimationFrame(() => {
            this.frame = undefined
            const started = performance.now()
            this.render()
            this.lastDrawMs = performance.now() - started
        })
    }

    private render() {
        const {canvas, context, camera} = this
        const box = canvas.getBoundingClientRect()
        if (box.width === 0) return
        const scale = Math.min(2, window.devicePixelRatio || 1)
        const size = Math.round(box.width * scale)
        if (canvas.width !== size || canvas.height !== size) {
            canvas.width = size
            canvas.height = size
            this.paint = undefined
            this.image = undefined
        }
        const paint = this.paint ??= paintOf(canvas)
        const half = size / 2
        // Pixels per unit of the planet's radius: the camera's frustum spans -1 to 1.
        const k = half * camera.zoom

        camera.updateMatrixWorld()
        const e = camera.matrixWorld.elements
        const rx = e[0], ry = e[1], rz = e[2], ux = e[4], uy = e[5], uz = e[6], bx = e[8], by = e[9], bz = e[10]

        context.clearRect(0, 0, size, size)
        const sea = context.createRadialGradient(half, half, 0, half, half, k)
        sea.addColorStop(0.7, paint.sea)
        sea.addColorStop(1, paint.rim)
        context.fillStyle = sea
        context.beginPath()
        context.arc(half, half, k, 0, Math.PI * 2)
        context.fill()

        const tileWide = Math.max(1, this.spacing * k * 1.15)
        // The land's own picture: at half size when the tiles are under a pixel.
        const shrink = this.spacing * k < HALF_SIZE_BELOW ? 2 : 1
        const landSize = Math.ceil(size / shrink)
        const landHalf = half / shrink
        const landK = k / shrink
        if (this.image?.width !== landSize) this.image = context.createImageData(landSize, landSize)
        const image = this.image
        const pixels = new Uint32Array(image.data.buffer)
        pixels.fill(0)

        this.toClip.multiplyMatrices(camera.projectionMatrix, camera.matrixWorldInverse)
        const m = this.toClip.elements
        const height = 2 / Math.hypot(m[1], m[5], m[9])
        const ranges = this.sight.rangesFor(camera, m, 0, 0, CULL_SLACK * height / 2)
        let looked = 0
        for (const {count} of ranges) looked += count
        const stride = Math.max(1, Math.ceil(looked / LAND_BUDGET))
        // Each drawn tile stands for its run: as wide as the run along the row, so no pixel of the land is left out.
        const dot = Math.max(1, Math.ceil(this.spacing * landK * stride * LAND_DOT))
        const mask = discOf(dot)
        const lift = Math.floor(dot / 2)
        const p = this.ground.positions
        const land = paint.land

        for (const {start, count} of ranges) {
            const end = start + count
            for (let tile = start - (start % stride); tile < end; tile += stride) {
                if (tile < start) continue
                const i = tile * 3
                const x0 = p[i], y0 = p[i + 1], z0 = p[i + 2]
                const z = x0 * bx + y0 * by + z0 * bz
                if (z <= 0) continue
                const x = Math.round(landHalf + (x0 * rx + y0 * ry + z0 * rz) * landK) - lift
                const y = Math.round(landHalf - (x0 * ux + y0 * uy + z0 * uz) * landK) - lift
                if (x <= -dot || y <= -dot || x >= landSize || y >= landSize) continue
                const colour = land[Math.min(SHADES - 1, Math.floor(z * SHADES))]
                for (let j = 0; j < mask.length; j += 2) {
                    const column = x + mask[j], row = y + mask[j + 1]
                    if (column >= 0 && row >= 0 && column < landSize && row < landSize) pixels[row * landSize + column] = colour
                }
            }
        }
        // The land goes over the sea's gradient, not in place of it.
        const layer = this.layer(landSize)
        layer.putImageData(image, 0, 0)
        context.drawImage(layer.canvas, 0, 0, landSize, landSize, 0, 0, landSize * shrink, landSize * shrink)

        const project = (tile: number): [number, number] | undefined => {
            const i = (tile - 1) * 3
            if (i < 0 || i + 2 >= p.length) return undefined
            const x0 = p[i], y0 = p[i + 1], z0 = p[i + 2]
            if (x0 * bx + y0 * by + z0 * bz <= 0) return undefined
            const x = half + (x0 * rx + y0 * ry + z0 * rz) * k, y = half - (x0 * ux + y0 * uy + z0 * uz) * k
            if (x < -tileWide || y < -tileWide || x > size + tileWide || y > size + tileWide) return undefined
            return [x, y]
        }
        const dots = (tiles: readonly number[], colour: string, least: number) => {
            const wide = Math.max(least * scale, tileWide)
            context.fillStyle = colour
            context.beginPath()
            for (const tile of tiles) {
                const at = project(tile)
                if (!at) continue
                if (wide < 6) {
                    context.rect(at[0] - wide / 2, at[1] - wide / 2, wide, wide)
                } else {
                    context.moveTo(at[0] + wide / 2, at[1])
                    context.arc(at[0], at[1], wide / 2, 0, Math.PI * 2)
                }
            }
            context.fill()
        }
        dots(this.marks.own, paint.own, 2)
        dots(this.marks.chosen, paint.chosen, 3)

        const epicentre = this.marks.epicentre === undefined ? undefined : project(this.marks.epicentre)
        if (epicentre) {
            const radius = Math.max(6 * scale, tileWide * 1.4)
            context.beginPath()
            context.arc(epicentre[0], epicentre[1], radius, 0, Math.PI * 2)
            // Thin, so that a small bet's tiles show through it.
            context.lineWidth = 1.5 * scale
            context.strokeStyle = paint.ink
            context.stroke()
            context.lineWidth = 0.75 * scale
            context.strokeStyle = paint.ring
            context.stroke()
        }
    }

    private layered: CanvasRenderingContext2D | undefined

    private layer(size: number): CanvasRenderingContext2D {
        if (!this.layered || this.layered.canvas.width !== size) {
            const canvas = document.createElement("canvas")
            canvas.width = size
            canvas.height = size
            const context = canvas.getContext("2d")
            if (!context) throw new Error("no 2D canvas for the small planet's land")
            this.layered = context
        }
        return this.layered
    }
}

// The pixels of a round dot as wide as `wide`, as column and row offsets: a square under 3 pixels.
const discs = new Map<number, Int16Array>()

function discOf(wide: number): Int16Array {
    const known = discs.get(wide)
    if (known) return known
    const offsets: number[] = []
    const centre = (wide - 1) / 2, reach = (wide / 2) * (wide / 2) + 0.5
    for (let row = 0; row < wide; row++) {
        for (let column = 0; column < wide; column++) {
            if (wide < 3 || (column - centre) ** 2 + (row - centre) ** 2 <= reach) offsets.push(column, row)
        }
    }
    const disc = Int16Array.from(offsets)
    discs.set(wide, disc)
    return disc
}

function paintOf(canvas: HTMLCanvasElement): Paint {
    const style = getComputedStyle(canvas)
    const token = (name: string) => style.getPropertyValue(name).trim()
    const land = token("--text-faint")
    return {
        sea: token("--panel-sunk"),
        rim: token("--ink"),
        land: Array.from({length: SHADES}, (_, shade) => packed(land, RIM_LIGHT + (1 - RIM_LIGHT) * (shade + 1) / SHADES)),
        own: token("--text"),
        chosen: token("--gold"),
        ring: token("--text"),
        ink: token("--ink"),
    }
}

// A CSS colour, its light scaled, as one pixel of the canvas's image data.
function packed(colour: string, light: number): number {
    const probe = document.createElement("canvas").getContext("2d")
    if (!probe) return 0
    probe.fillStyle = colour
    probe.fillRect(0, 0, 1, 1)
    const [r, g, b, a] = probe.getImageData(0, 0, 1, 1).data
    return new Uint32Array(new Uint8ClampedArray([r * light, g * light, b * light, a]).buffer)[0]
}
