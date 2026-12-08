import * as THREE from "three"
import {decodeBorderLines} from "../../domain/borderLinesFile.ts"
import {outlineSegments, type Segments} from "../../domain/outlineSegments.ts"

import vertexShader from "./shaders/borderLine/vertex.glsl"
import fragmentShader from "./shaders/borderLine/fragment.glsl"

// ClickPlanet's border lines (apps/frontend/src/app/viewer/borderLines.ts), cut to its over pass: a dark line on the
// cell edges between two countries' ground, and between land and sea, over the ground and the flags, as wide in screen
// pixels at every zoom. A board of 100 km draws about 10,000 pieces: no coarse sets, no cull, no worker.

// In CSS pixels: the line is this share of a tile's width on screen, at least WIDTH and at most MOST_WIDTH.
export const WIDTH = 1.3
export const MOST_WIDTH = 3.5
export const TILE_SHARE = 0.1

// Over a painted flag the line darkens what is under it rather than drawing grey across it.
const COLOUR = new THREE.Color(0, 0, 0)
export const INK = 0.7

const FEATHER = 1

// Just over the ground, which the territory layer draws at radius 1.
export const OVER = 1.0005

const EARTH = 0.999

// After the ground, before the air (atmosphere.ts).
const AFTER_THE_GROUND = 1

export function limbOf(lift: number): number {
    return Math.sin(Math.acos(Math.min(EARTH / lift, 1)))
}

// tileSize: a tile's width on screen, in CSS pixels.
export function widthOf(tileSize: number): number {
    return Math.min(MOST_WIDTH, Math.max(WIDTH, TILE_SHARE * tileSize))
}

export function halfWidthOf(pixelRatio: number, width: number): number {
    return width * pixelRatio / 2 + FEATHER
}

export async function loadBorderLines(url: string, signal?: AbortSignal): Promise<Segments> {
    const response = await fetch(url, {signal})
    if (!response.ok) throw new Error(`${url} answered ${response.status}`)
    return outlineSegments(decodeBorderLines(await response.arrayBuffer()))
}

export type BorderLines = {
    object: THREE.Object3D
    // tileSize: a tile's width on screen, in CSS pixels.
    update(width: number, height: number, pixelRatio: number, tileSize: number): void
}

// The scene disposes the lines' geometry and material with the rest (disposeScene).

export function createBorderLines({from, to}: Segments): BorderLines {
    const geometry = new THREE.InstancedBufferGeometry()
    geometry.setAttribute("corner", new THREE.BufferAttribute(new Float32Array([-1, -1, -1, 1, 1, -1, 1, 1]), 2))
    geometry.setIndex(new THREE.Uint16BufferAttribute([0, 1, 2, 2, 1, 3], 1))
    geometry.setAttribute("from", new THREE.InstancedBufferAttribute(from, 3, true))
    geometry.setAttribute("to", new THREE.InstancedBufferAttribute(to, 3, true))
    geometry.instanceCount = from.length / 3

    const material = new THREE.ShaderMaterial({
        uniforms: {
            halfViewport: {value: new THREE.Vector2(1, 1)},
            halfWidth: {value: halfWidthOf(1, WIDTH)},
            lift: {value: OVER},
            limb: {value: limbOf(OVER)},
            colour: {value: COLOUR},
            ink: {value: INK},
        },
        vertexShader,
        fragmentShader,
        transparent: true,
        side: THREE.DoubleSide,
        depthWrite: false,
    })
    const mesh = new THREE.Mesh(geometry, material)
    mesh.renderOrder = AFTER_THE_GROUND
    mesh.frustumCulled = false

    return {
        object: mesh,
        update(width, height, pixelRatio, tileSize) {
            material.uniforms.halfViewport.value.set(width / 2, height / 2)
            material.uniforms.halfWidth.value = halfWidthOf(pixelRatio, widthOf(tileSize))
        },
    }
}
