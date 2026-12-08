import * as THREE from "three"

import glowVertex from "./shaders/atmosphere/vertex.glsl"
import glowFragment from "./shaders/atmosphere/fragment.glsl"

import {drawQuestionMark} from "./questionMark.ts"

const TILE_SHARE = 0.7
const LEAST_PX = 14
const MOST_PX = 44
// A finger's reach around a box: half of a 44 px touch target.
const FINGER_PX = 22

const SPIN_PER_SECOND = 0.8

const BURST_SECONDS = 0.45
const BURST_SCALE = 2.2
const BURST_GLOW = 3

const GLOW_RADIUS = 1.25
const GLOW_POWER = 2.6
const GLOW_INTENSITY = 1.4

export const BOX_PALETTE = {
    gold: {face: "#f2a91c", edge: "#4a2c02", glow: [1.0, 0.68, 0.16]},
    red: {face: "#e0412f", edge: "#4a0e07", glow: [1.0, 0.36, 0.3]},
    blue: {face: "#2f8cff", edge: "#0a2a55", glow: [0.35, 0.65, 1.0]},
    green: {face: "#25b872", edge: "#0b3d25", glow: [0.35, 0.95, 0.6]},
} as const

export type BoxColour = keyof typeof BOX_PALETTE

export const FACE_COLOURS: readonly BoxColour[] = ["blue", "green", "gold", "gold", "red", "red"]

type Glow = readonly [number, number, number]

const HALO_CYCLE: readonly Glow[] = (["gold", "red", "blue", "green"] as const).map((colour) => BOX_PALETTE[colour].glow)
const HALO_STEP_SECONDS = 0.7

export const FACE_TONES = [0.74, 0.74, 1, 0.4, 0.74, 0.74]

const TEXTURE_SIZE = 128

export type TileBoxes = {
    readonly object: THREE.Object3D
    show(tiles: ReadonlySet<number>): void
    // tilePx: a tile's spacing, in CSS pixels.
    update(seconds: number, camera: THREE.OrthographicCamera, tilePx: number): void
    // x, y, width and height in CSS pixels of the canvas.
    tileAt(camera: THREE.OrthographicCamera, x: number, y: number, width: number, height: number, finger: boolean): number | undefined
    dispose(): void
}

type Box = {
    readonly group: THREE.Group
    readonly box: THREE.Mesh
    readonly faces: THREE.MeshBasicMaterial[]
    readonly glow: THREE.ShaderMaterial
    bornAt?: number
    taken: boolean
    takenAt?: number
}

// ClickPlanet's bonus box (bonusBox.ts), on a tile: its cube and halo, its spin and its burst when taken.
export function createTileBoxes(positions: Float32Array, spacing: number): TileBoxes {
    const textures = new Map<BoxColour, THREE.CanvasTexture>()
    const textureFor = (colour: BoxColour) => {
        let texture = textures.get(colour)
        if (!texture) {
            texture = faceTexture(colour)
            textures.set(colour, texture)
        }
        return texture
    }
    const geometry = new THREE.BoxGeometry(1, 1, 1)
    const glowGeometry = new THREE.IcosahedronGeometry(GLOW_RADIUS, 8)
    const halo = haloColourAt(0)

    const group = new THREE.Group()
    group.renderOrder = 2
    const boxes = new Map<number, Box>()
    const toCamera = new THREE.Vector3()
    const onScreen = new THREE.Vector3()
    let tilePx = 1

    const place = (tile: number): Box | undefined => {
        const from = (tile - 1) * 3
        if (from < 0 || from + 2 >= positions.length) return undefined
        const faces = FACE_TONES.map((tone, face) => new THREE.MeshBasicMaterial({
            map: textureFor(FACE_COLOURS[face]),
            color: new THREE.Color(tone, tone, tone),
            transparent: true,
            depthTest: false,
            depthWrite: false,
        }))
        const box = new THREE.Mesh(geometry, faces)
        const glow = new THREE.ShaderMaterial({
            uniforms: {
                colour: {value: halo},
                power: {value: GLOW_POWER},
                intensity: {value: GLOW_INTENSITY},
            },
            vertexShader: glowVertex,
            fragmentShader: glowFragment,
            side: THREE.BackSide,
            transparent: true,
            blending: THREE.AdditiveBlending,
            depthTest: false,
            depthWrite: false,
        })
        const shell = new THREE.Mesh(glowGeometry, glow)
        // No depth over the ground: the halo first, the box over its middle, as ClickPlanet's depth draws it.
        shell.renderOrder = 0
        box.renderOrder = 1
        const one = new THREE.Group()
        one.add(shell, box)
        one.position.set(positions[from], positions[from + 1], positions[from + 2])
        group.add(one)
        return {group: one, box, faces, glow, taken: false}
    }

    const remove = (tile: number, one: Box) => {
        group.remove(one.group)
        for (const material of one.faces) material.dispose()
        one.glow.dispose()
        boxes.delete(tile)
    }

    return {
        object: group,

        show(on) {
            for (const [tile, one] of boxes) {
                if (on.has(tile) && one.taken) remove(tile, one)
                else if (!on.has(tile)) one.taken = true
            }
            for (const tile of on) {
                if (boxes.has(tile)) continue
                const one = place(tile)
                if (one) boxes.set(tile, one)
            }
        },

        update(seconds, camera, px) {
            tilePx = px
            const scale = boxTiles(tilePx) * spacing
            camera.getWorldDirection(toCamera).negate()
            haloColourAt(seconds, halo)
            for (const [tile, one] of boxes) {
                one.bornAt ??= seconds
                one.group.visible = !isBehindGlobe(one.group.position, toCamera)
                const age = seconds - one.bornAt
                one.box.rotation.set(age * SPIN_PER_SECOND, age * SPIN_PER_SECOND * 0.7, 0)
                if (!one.taken) {
                    one.group.scale.setScalar(scale)
                    continue
                }
                one.takenAt ??= seconds
                const pop = burstAt(seconds - one.takenAt)
                if (pop.opacity <= 0) {
                    remove(tile, one)
                    continue
                }
                one.group.scale.setScalar(scale * pop.scale)
                for (const material of one.faces) material.opacity = pop.opacity
                one.glow.uniforms.intensity.value = GLOW_INTENSITY * BURST_GLOW * pop.opacity
            }
        },

        tileAt(camera, x, y, width, height, finger) {
            const reach = Math.max(boxTiles(tilePx) * tilePx * Math.SQRT1_2, finger ? FINGER_PX : 0)
            let nearest: number | undefined
            let nearestPx = reach
            for (const [tile, one] of boxes) {
                if (one.taken || !one.group.visible) continue
                onScreen.copy(one.group.position).project(camera)
                const px = Math.hypot((onScreen.x + 1) / 2 * width - x, (1 - onScreen.y) / 2 * height - y)
                if (px <= nearestPx) {
                    nearest = tile
                    nearestPx = px
                }
            }
            return nearest
        },

        dispose() {
            for (const [tile, one] of boxes) remove(tile, one)
            geometry.dispose()
            glowGeometry.dispose()
            for (const texture of textures.values()) texture.dispose()
        },
    }
}

export function boxTiles(tilePx: number): number {
    return Math.min(Math.max(TILE_SHARE, LEAST_PX / tilePx), MOST_PX / tilePx)
}

export function haloColourAt(seconds: number, into = new THREE.Color()): THREE.Color {
    const steps = seconds / HALO_STEP_SECONDS
    const index = Math.floor(steps)
    const through = steps - index
    const eased = through * through * (3 - 2 * through)

    const glowAt = (step: number) => HALO_CYCLE[((step % HALO_CYCLE.length) + HALO_CYCLE.length) % HALO_CYCLE.length]
    const from = glowAt(index)
    const to = glowAt(index + 1)

    return into.setRGB(
        from[0] + (to[0] - from[0]) * eased,
        from[1] + (to[1] - from[1]) * eased,
        from[2] + (to[2] - from[2]) * eased,
    )
}

export function burstAt(since: number, duration = BURST_SECONDS): {scale: number, opacity: number} {
    const through = Math.min(1, Math.max(0, since / duration))

    return {
        scale: 1 + (BURST_SCALE - 1) * (1 - (1 - through) * (1 - through)),
        opacity: 1 - through,
    }
}

export function isBehindGlobe(
    position: THREE.Vector3,
    toCamera: THREE.Vector3,
    globeRadius = 1,
): boolean {
    const depth = position.dot(toCamera)
    if (depth >= 0) return false

    const across = Math.sqrt(Math.max(0, position.lengthSq() - depth * depth))

    return across < globeRadius
}

function faceTexture(colour: BoxColour): THREE.CanvasTexture {
    const {face, edge} = BOX_PALETTE[colour]

    const canvas = document.createElement("canvas")
    canvas.width = TEXTURE_SIZE
    canvas.height = TEXTURE_SIZE

    const context = canvas.getContext("2d")
    if (!context) throw new Error("failed to get a 2d context for the bonus box face")

    const size = TEXTURE_SIZE

    const ground = context.createLinearGradient(0, 0, size, size)
    ground.addColorStop(0, mix(face, "#ffffff", 0.35))
    ground.addColorStop(0.55, face)
    ground.addColorStop(1, mix(face, edge, 0.3))
    context.fillStyle = ground
    context.fillRect(0, 0, size, size)

    context.fillStyle = "rgba(255, 255, 255, 0.22)"
    context.beginPath()
    context.moveTo(0, size * 0.18)
    context.lineTo(size * 0.18, 0)
    context.lineTo(size * 0.46, 0)
    context.lineTo(0, size * 0.46)
    context.closePath()
    context.fill()

    context.strokeStyle = edge
    context.lineWidth = size * 0.09
    context.strokeRect(context.lineWidth / 2, context.lineWidth / 2, size - context.lineWidth, size - context.lineWidth)

    context.fillStyle = edge
    const inset = size * 0.19
    const rivet = size * 0.035
    for (const [x, y] of [[inset, inset], [size - inset, inset], [inset, size - inset], [size - inset, size - inset]]) {
        context.beginPath()
        context.arc(x, y, rivet, 0, 2 * Math.PI)
        context.fill()
    }

    const mark = size * 0.56
    drawQuestionMark(context, (size - mark) / 2, (size - mark) / 2, mark, "#fff6df", edge)

    const texture = new THREE.CanvasTexture(canvas)
    texture.colorSpace = THREE.SRGBColorSpace

    return texture
}

function mix(a: string, b: string, amount: number): string {
    const channel = (hex: string, at: number) => parseInt(hex.slice(at, at + 2), 16)
    const out = [1, 3, 5].map((at) => Math.round(channel(a, at) + (channel(b, at) - channel(a, at)) * amount))

    return `#${out.map((value) => value.toString(16).padStart(2, "0")).join("")}`
}
