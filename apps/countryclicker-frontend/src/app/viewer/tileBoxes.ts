import * as THREE from "three"
import {
    BURST_GLOW,
    burstAt,
    type BoxColour,
    FACE_COLOURS,
    FACE_TONES,
    faceTexture,
    GLOW_INTENSITY,
    GLOW_POWER,
    GLOW_RADIUS,
    haloColourAt,
    isBehindGlobe,
    SPIN_PER_SECOND,
} from "@clickplanet/globe/bonusBox.ts"

import glowVertex from "@clickplanet/globe/shaders/atmosphere/vertex.glsl"
import glowFragment from "@clickplanet/globe/shaders/atmosphere/fragment.glsl"

const TILE_SHARE = 0.7
const LEAST_PX = 14
const MOST_PX = 44
// A finger's reach around a box: half of a 44 px touch target.
const FINGER_PX = 22

export type TileBoxes = {
    readonly object: THREE.Object3D
    // The boxes on the map: one that left it bursts, or goes at once where no burst can be watched (a hidden tab, or
    // the first tiles after `renew`).
    show(tiles: ReadonlySet<number>): void
    // The stream opened again after a gap: the tiles shown next are the map as it is, and every box not on them goes
    // with no burst. A pile of them bursting together read as boxes nobody had taken.
    renew(): void
    // tilePx: a tile's spacing, in CSS pixels. True while a box turns on the camera's side of the globe.
    update(seconds: number, camera: THREE.OrthographicCamera, tilePx: number): boolean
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

// ClickPlanet's bonus box (the shared bonusBox.ts), on a tile: its cube and halo, its spin and its burst when taken.
export function createTileBoxes(positions: Float32Array, spacing: number, isHidden: () => boolean = () => document.hidden): TileBoxes {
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
    let renewing = false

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
            // A hidden tab draws no frames: a burst would wait for the page to come back, with every other one.
            const unseen = renewing || isHidden()
            renewing = false
            for (const [tile, one] of boxes) {
                if (on.has(tile) && one.taken) remove(tile, one)
                else if (!on.has(tile) && unseen) remove(tile, one)
                else if (!on.has(tile)) one.taken = true
            }
            for (const tile of on) {
                if (boxes.has(tile)) continue
                const one = place(tile)
                if (one) boxes.set(tile, one)
            }
        },

        renew() {
            renewing = true
            for (const [tile, one] of boxes) {
                if (one.taken) remove(tile, one)
            }
        },

        update(seconds, camera, px) {
            tilePx = px
            const scale = boxTiles(tilePx) * spacing
            camera.getWorldDirection(toCamera).negate()
            haloColourAt(seconds, halo)
            let turning = false
            for (const [tile, one] of boxes) {
                one.bornAt ??= seconds
                one.group.visible = !isBehindGlobe(one.group.position, toCamera)
                turning ||= one.group.visible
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
            return turning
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
