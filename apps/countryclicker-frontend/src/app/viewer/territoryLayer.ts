import * as THREE from "three"
import type {Lattice} from "../../domain/lattice.ts"
import {latticeFaces, type TileCells} from "../../domain/latticeCells.ts"
import {ATLAS_SIZE, aspectOf, frameOf, loadAtlas} from "./atlas.ts"
import {drawShieldMarks, shieldCellsOf} from "./shieldMarks.ts"
import {EARTH_RADIUS} from "./sphere.ts"
import {terrainColours, terrainTexture} from "./terrain.ts"

import vertexShader from "./shaders/territory/vertex.glsl"
import fragmentShader from "./shaders/territory/fragment.glsl"

// Must match CELL_COLUMNS, TILE_COLUMNS and MOST_NATIONS in shaders/territory/fragment.glsl.
const CELL_COLUMNS = 256
const TILE_COLUMNS = 1024
export const MOST_NATIONS = 16

// Just outside the tiles' sphere, so every pixel of it is under the layer's mesh: the shader finds the sphere itself.
const CARRIER_RADIUS = 1.002

const FACE_TEXELS = 8

// A nation's flag is painted over its land at least this many tiles high, and as its land grows, about as high as it.
const LEAST_FLAG_TILES = 3
const FLAG_REACH = 0.7
// The ring around your capital, in tiles from it.
const RING_TILES = 1.8

export type NationPaint = {flag: string, capital: number, tiles: number}

// The ground and the nations' flags over it (ClickPlanet's territory layer, trimmed): each pixel finds its lattice
// point's cell, wears its terrain, and on a held tile its nation's flag.
export class TerritoryLayer {
    readonly mesh: THREE.Mesh
    private readonly owners: Uint8Array
    private readonly ownerTexture: THREE.DataTexture
    private readonly material: THREE.ShaderMaterial
    // The most shields the marks draw a count for: a capital's at the start, the most it ever holds.
    private shieldMost = 0

    constructor(
        sphere: THREE.BufferGeometry,
        private readonly cells: TileCells,
        terrain: Uint8Array,
        private readonly positions: Float32Array,
        private readonly spacing: number,
    ) {
        const faces = latticeFaces(cells.lattice)
        const faceData = new Float32Array(FACE_TEXELS * faces.length * 4)
        faces.forEach(({origin, toB, toC, alongOf, downOf, ids}, face) => {
            const texels = [
                [...origin, 0], [...toB, 0], [...toC, 0], [...alongOf, 0], [...downOf, 0],
                [...ids.corners, ids.inside],
                [...ids.edges.map(({at}) => at), 0],
                [...ids.edges.map(({by}) => by), 0],
            ]
            texels.forEach((texel, column) => faceData.set(texel, (face * FACE_TEXELS + column) * 4))
        })
        const faceTexture = new THREE.DataTexture(faceData, FACE_TEXELS, faces.length, THREE.RGBAFormat, THREE.FloatType)
        faceTexture.needsUpdate = true

        const rows = Math.ceil(cells.tiles.length / TILE_COLUMNS)
        this.owners = new Uint8Array(TILE_COLUMNS * rows)
        this.ownerTexture = new THREE.DataTexture(this.owners, TILE_COLUMNS, rows, THREE.RedIntegerFormat, THREE.UnsignedByteType)
        this.ownerTexture.internalFormat = "R8UI"
        this.ownerTexture.needsUpdate = true

        this.material = new THREE.ShaderMaterial({
            uniforms: {
                atlasTexture: {value: loadAtlas()},
                atlasTextureSize: {value: new THREE.Vector2(ATLAS_SIZE.width, ATLAS_SIZE.height)},
                faceNormals: {value: faces.map(({normal, height}) => new THREE.Vector4(...normal, height))},
                latticeFaces: {value: faceTexture},
                latticeCols: {value: cells.lattice.cols},
                latticeWarp: {value: warpUniform(cells.lattice)},
                tileCells: {value: cellTexture(cells.words)},
                tileOwners: {value: this.ownerTexture},
                terrain: {value: terrainTexture(terrain)},
                terrainColours: {value: terrainColours()},
                nationFlags: {value: Array.from({length: MOST_NATIONS}, () => new THREE.Vector4())},
                nationFrames: {value: Array.from({length: MOST_NATIONS}, () => new THREE.Vector4())},
                nationCapitals: {value: new Array(MOST_NATIONS).fill(-1)},
                nationShields: {value: new Array(MOST_NATIONS).fill(0)},
                shieldMarks: {value: drawShieldMarks(1, () => undefined)},
                shieldCells: {value: shieldCellsOf(1)},
                shieldMost: {value: 1},
                tileSpacing: {value: spacing},
                pixelRatio: {value: window.devicePixelRatio || 1},
                yourCapital: {value: new THREE.Vector4()},
            },
            vertexShader,
            fragmentShader,
            transparent: true,
            depthWrite: false,
        })

        this.mesh = new THREE.Mesh(sphere, this.material)
        this.mesh.scale.setScalar(CARRIER_RADIUS / EARTH_RADIUS)
    }

    // Every tile's owner, in tile order: 0 neutral, else the nation's index plus one.
    paintAll(owners: Uint8Array): void {
        this.owners.fill(0)
        owners.forEach((owner, tile) => {
            if (tile < this.cells.texels.length) this.owners[this.cells.texels[tile]] = owner
        })
        this.ownerTexture.needsUpdate = true
    }

    // One tile, by its wire id.
    paint(tile: number, owner: number): void {
        const index = tile - 1
        if (index < 0 || index >= this.cells.texels.length) return
        this.owners[this.cells.texels[index]] = owner
        this.ownerTexture.needsUpdate = true
    }

    // A gold ring around your capital, by its wire id; none for 0.
    yours(capital: number): void {
        const ring = this.material.uniforms.yourCapital.value as THREE.Vector4
        if (capital < 1 || capital > this.cells.texels.length) {
            ring.set(0, 0, 0, 0)
            return
        }
        const at = (capital - 1) * 3
        const centre = new THREE.Vector3(this.positions[at], this.positions[at + 1], this.positions[at + 2]).normalize()
        ring.set(centre.x, centre.y, centre.z, this.spacing * RING_TILES)
    }

    nations(nations: readonly NationPaint[]): void {
        const {nationFlags, nationFrames, nationCapitals} = this.material.uniforms
        for (let n = 0; n < MOST_NATIONS; n++) {
            const nation = nations[n]
            const flags = nationFlags.value as THREE.Vector4[]
            const frames = nationFrames.value as THREE.Vector4[]
            const capitals = nationCapitals.value as number[]
            if (nation === undefined || nation.capital < 1 || nation.capital > this.cells.texels.length) {
                flags[n].set(0, 0, 0, 0)
                capitals[n] = -1
                continue
            }
            const at = (nation.capital - 1) * 3
            const halfHeight = this.spacing * Math.max(LEAST_FLAG_TILES, FLAG_REACH * Math.sqrt(nation.tiles)) / Math.sqrt(aspectOf(nation.flag))
            flags[n].copy(frameOf(nation.flag))
            frames[n].set(this.positions[at], this.positions[at + 1], this.positions[at + 2], halfHeight)
            capitals[n] = this.cells.texels[nation.capital - 1]
        }
    }

    // Each nation's capital's shields, by nation index.
    shields(counts: readonly number[]): void {
        const {nationShields, shieldMarks, shieldCells, shieldMost} = this.material.uniforms
        const most = Math.max(this.shieldMost, ...counts)
        if (most > this.shieldMost) {
            this.shieldMost = most
            ;(shieldMarks.value as THREE.Texture).dispose()
            shieldMarks.value = drawShieldMarks(most, () => undefined)
            shieldCells.value = shieldCellsOf(most)
            shieldMost.value = most
        }
        const values = nationShields.value as number[]
        for (let n = 0; n < MOST_NATIONS; n++) values[n] = counts[n] ?? 0
    }
}

// TerritoryLayer.shields draws each nation's capital's shields, ClickPlanet's marks: the count, by nation index.
export function shieldsOf(nations: readonly {index: number, capital: number}[], shields: ReadonlyMap<number, number>): number[] {
    const counts = new Array<number>(MOST_NATIONS).fill(0)
    for (const nation of nations) {
        if (nation.index < MOST_NATIONS) counts[nation.index] = shields.get(nation.capital) ?? 0
    }
    return counts
}

// The shader's latticeWarp: a, b, c, and 1 when the board is warped.
export function warpUniform({warp}: Lattice): THREE.Vector4 {
    return warp === null ? new THREE.Vector4(0, 0, 0, 0) : new THREE.Vector4(warp.a, warp.b, warp.c, 1)
}

function cellTexture(words: Uint32Array): THREE.DataTexture {
    const pairs = words.length / 2
    const rows = Math.ceil(pairs / CELL_COLUMNS)
    const data = new Uint32Array(CELL_COLUMNS * rows * 2)
    data.set(words)
    const texture = new THREE.DataTexture(data, CELL_COLUMNS, rows, THREE.RGIntegerFormat, THREE.UnsignedIntType)
    texture.internalFormat = "RG32UI"
    texture.needsUpdate = true
    return texture
}
