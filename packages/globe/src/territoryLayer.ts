import * as THREE from "three"
import type {Lattice} from "./domain/lattice.ts"
import {latticeFaces, type TileCells} from "./domain/latticeCells.ts"
import {EARTH_RADIUS} from "./sphere.ts"
import {terrainColours, terrainTexture} from "./terrain.ts"

import vertexShader from "./shaders/territory/vertex.glsl"
import fragmentShader from "./shaders/territory/fragment.glsl"

// Must match CELL_COLUMNS and PROVINCE_COLUMNS in shaders/territory/fragment.glsl.
const CELL_COLUMNS = 256
const PROVINCE_COLUMNS = 1024

// Just outside the tiles' sphere, so every pixel of it is under the layer's mesh: the shader finds the sphere itself.
const CARRIER_RADIUS = 1.002

const FACE_TEXELS = 8

// Drawn after the earth and before the tiles, which fade in over it.
const BEFORE_THE_TILES = -1

// An app outlines one tile's cell in gold by passing `outlinedCell`, the cell's canonical id (`cellOf` in
// domain/latticeCells.ts), with its uniforms; this is none.
export const NO_CELL = -1

export type TerritoryLayerInputs = {
    sphere: THREE.BufferGeometry
    cells: TileCells
    terrain: Uint8Array
    tileData: THREE.Texture
    // Each tile's flag's footprint on its province, and the footprints' frames (footprintField.ts).
    footprintData: THREE.Texture
    footprintFrames: THREE.Texture
    // Each province's landmass: from orbit, the countries' flags are painted in the landmass's frame.
    provinceLandmass: Uint16Array
    flagRectangles: THREE.Texture
    uniforms: {[uniform: string]: THREE.IUniform}
}

// The ground, and the flags painted on it zoomed out: each pixel finds its lattice point's cell, wears its terrain, and
// on a tile its holder's flag over it. The open sea is left to the earth.
export function createTerritoryLayer({sphere, cells, terrain, tileData, footprintData, footprintFrames, provinceLandmass, flagRectangles, uniforms}: TerritoryLayerInputs): THREE.Mesh {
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

    const material = new THREE.ShaderMaterial({
        uniforms: {
            outlinedCell: {value: NO_CELL},
            ...uniforms,
            faceNormals: {value: faces.map(({normal, height}) => new THREE.Vector4(...normal, height))},
            latticeFaces: {value: faceTexture},
            latticeCols: {value: cells.lattice.cols},
            latticeWarp: {value: warpUniform(cells.lattice)},
            tileCells: {value: cellTexture(cells.words)},
            terrain: {value: terrainTexture(terrain)},
            terrainColours: {value: terrainColours()},
            tileData: {value: tileData},
            footprintData: {value: footprintData},
            footprintFrames: {value: footprintFrames},
            provinceLandmass: {value: provinceTexture(provinceLandmass)},
            flagRectangles: {value: flagRectangles},
        },
        vertexShader,
        fragmentShader,
        transparent: true,
        depthWrite: false,
    })

    const mesh = new THREE.Mesh(sphere, material)
    mesh.scale.setScalar(CARRIER_RADIUS / EARTH_RADIUS)
    mesh.renderOrder = BEFORE_THE_TILES
    return mesh
}

// The shader's latticeWarp: a, b, c, and 1 when the board is warped.
export function warpUniform({warp}: Lattice): THREE.Vector4 {
    return warp === null ? new THREE.Vector4(0, 0, 0, 0) : new THREE.Vector4(warp.a, warp.b, warp.c, 1)
}

function provinceTexture(landmass: Uint16Array): THREE.DataTexture {
    const rows = Math.ceil(landmass.length / PROVINCE_COLUMNS)
    const data = new Uint16Array(PROVINCE_COLUMNS * rows)
    data.set(landmass)
    const texture = new THREE.DataTexture(data, PROVINCE_COLUMNS, rows, THREE.RedIntegerFormat, THREE.UnsignedShortType)
    texture.internalFormat = "R16UI"
    texture.needsUpdate = true
    return texture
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
