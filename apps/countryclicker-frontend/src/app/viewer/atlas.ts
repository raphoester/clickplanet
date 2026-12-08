import * as THREE from "three"
import atlasRegion from "../../../static/countries/atlas.json"
import {ATLAS_SIZE, ATLAS_URL} from "./atlasAsset.ts"

export type Region = {
    x: number,
    y: number,
    width: number,
    height: number,
}

export const regions: Map<string, Region> = new Map(Object.entries(atlasRegion))

// A flag's rectangle in the atlas, as the shader's atlasFrameOf reads it: x, y, width and height in texels from the
// top left. A flag the atlas lacks is a zero rectangle: the shader draws its tiles in the neutral ground.
export function frameOf(code: string): THREE.Vector4 {
    const region = regions.get(code)
    if (region === undefined) return new THREE.Vector4(0, 0, 0, 0)
    return new THREE.Vector4(region.x, region.y, region.width, region.height)
}

// Width over height of a flag's picture; 3:2 for one the atlas lacks.
export function aspectOf(code: string): number {
    const region = regions.get(code)
    return region ? region.width / region.height : 1.5
}

export function loadAtlas(): THREE.Texture {
    const texture = new THREE.TextureLoader().load(ATLAS_URL)
    texture.colorSpace = THREE.NoColorSpace
    texture.generateMipmaps = true
    texture.minFilter = THREE.LinearMipmapLinearFilter
    texture.magFilter = THREE.LinearFilter
    texture.flipY = true
    return texture
}

export {ATLAS_SIZE}
