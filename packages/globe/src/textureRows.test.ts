import {describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {type TextureRows, uploadRows} from "./textureRows.ts"

function setup() {
    const textures: TextureRows[] = [
        new THREE.DataTexture(new Uint16Array(8 * 4), 8, 4, THREE.RedIntegerFormat, THREE.UnsignedShortType),
        new THREE.DataTexture(new Uint16Array(8 * 4 * 2), 8, 4, THREE.RGIntegerFormat, THREE.UnsignedShortType),
        new THREE.DataTexture(new Float32Array(8 * 4 * 4), 8, 4, THREE.RGBAFormat, THREE.FloatType),
    ].map(texture => ({texture, changed: new Set([3, 0, 1])}))
    const state = new Map<number, unknown>([[1, "original"], [2, 48], [3, 2], [4, 3], [5, true], [6, true]])
    const initial = new Map(state)
    const gl = {
        TEXTURE_BINDING_2D: 1, UNPACK_ROW_LENGTH: 2, UNPACK_SKIP_PIXELS: 3, UNPACK_SKIP_ROWS: 4,
        UNPACK_FLIP_Y_WEBGL: 5, UNPACK_PREMULTIPLY_ALPHA_WEBGL: 6,
        RED_INTEGER: 7, RG_INTEGER: 8, RGBA: 9, UNSIGNED_SHORT: 10, FLOAT: 11, TEXTURE_2D: 12,
        isContextLost: vi.fn(() => false),
        getParameter: vi.fn((key: number) => state.get(key)),
        pixelStorei: (key: number, value: unknown) => state.set(key, value),
        bindTexture: (_: number, value: unknown) => state.set(1, value),
        texSubImage2D: vi.fn(() => {
            expect(state.get(1)).not.toBe("original")
            expect([...state.values()].slice(1)).toEqual([0, 0, 0, 0, 0])
        }),
    }
    const properties = vi.fn((texture: THREE.DataTexture) => ({__version: texture.version, __webglTexture: {texture}}))
    const renderer = {getContext: () => gl, properties: {get: properties}, copyTextureToTexture: vi.fn()} as unknown as THREE.WebGLRenderer
    return {gl, renderer, textures, properties, initial, state}
}

describe("uploadRows", () => {
    it("reads state once across all textures, sending only the dirty rows at the right offsets", () => {
        const {gl, renderer, textures, initial, state} = setup()
        uploadRows(renderer, textures)
        expect(gl.texSubImage2D).toHaveBeenCalledTimes(6)
        for (const [i, {texture, changed}] of textures.entries()) {
            const format = [gl.RED_INTEGER, gl.RG_INTEGER, gl.RGBA][i]
            const type = i === 2 ? gl.FLOAT : gl.UNSIGNED_SHORT
            expect(gl.texSubImage2D).toHaveBeenNthCalledWith(2 * i + 1, gl.TEXTURE_2D, 0, 0, 0, 8, 2, format, type, texture.image.data, 0)
            expect(gl.texSubImage2D).toHaveBeenNthCalledWith(2 * i + 2, gl.TEXTURE_2D, 0, 0, 3, 8, 1, format, type, texture.image.data, 3 * 8 * 2 ** i)
            expect(changed.size).toBe(0)
        }
        expect(state).toEqual(initial)
        expect(gl.getParameter).toHaveBeenCalledTimes(initial.size)
        expect(renderer.copyTextureToTexture).not.toHaveBeenCalled()
        gl.getParameter.mockClear()
        uploadRows(renderer, textures)
        expect(gl.getParameter).not.toHaveBeenCalled()
        expect(gl.texSubImage2D).toHaveBeenCalledTimes(6)
    })

    it("restores the binding and unpack state on failure, keeping the rows for another draw", () => {
        const {gl, renderer, textures, initial, state} = setup()
        gl.texSubImage2D.mockImplementationOnce(() => { throw new Error("upload failed") })
        expect(() => uploadRows(renderer, textures)).toThrow("upload failed")
        expect(state).toEqual(initial)
        expect(textures[0].changed.size).toBe(3)
        uploadRows(renderer, textures)
        expect(textures[0].changed.size).toBe(0)
    })

    it("waits out a lost context and lets Three initialize the textures again", () => {
        const {gl, renderer, textures, properties} = setup()
        gl.isContextLost.mockReturnValueOnce(true)
        uploadRows(renderer, textures)
        expect(properties).not.toHaveBeenCalled()
        expect(textures[0].changed.size).toBe(3)
        properties.mockReturnValue({__webglTexture: undefined, __version: -1} as never)
        uploadRows(renderer, textures)
        expect(gl.texSubImage2D).not.toHaveBeenCalled()
        expect(renderer.copyTextureToTexture).toHaveBeenCalledTimes(6)
        expect(textures[0].changed.size).toBe(0)
    })

    it("uses Three for a new texture version or an incompatible layout", () => {
        const {gl, renderer, textures, properties} = setup()
        properties.mockReturnValueOnce({__version: -1, __webglTexture: {texture: textures[0].texture}})
        textures[1].texture.flipY = true
        textures[2].texture.generateMipmaps = true
        uploadRows(renderer, textures)
        expect(renderer.copyTextureToTexture).toHaveBeenCalledTimes(6)
        expect(gl.getParameter).not.toHaveBeenCalled()
    })
})
