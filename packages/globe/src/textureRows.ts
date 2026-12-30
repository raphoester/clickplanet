import * as THREE from "three"
import {joinSpans, spansOf} from "./domain/spans.ts"

export type TextureRows = {texture: THREE.DataTexture, changed: Set<number>}
const MAX_ROW_UPLOADS = 16

// Three r170's copyTextureToTexture reads five unpack settings back from the driver for *each*
// region. For these three ordinary 2D data textures we can save state once for the whole draw.
// Only use a handle Three already initialized for this version and context. Leave allocation,
// context restoration, new formats and changes to Three's private properties to its public API.
function destination(renderer: THREE.WebGLRenderer, gl: WebGL2RenderingContext, texture: THREE.DataTexture) {
    const properties = renderer.properties?.get(texture) as {__webglTexture?: WebGLTexture, __version?: number} | undefined
    const handle = properties?.__webglTexture
    if (!handle || properties?.__version !== texture.version) return
    if (texture.flipY || texture.premultiplyAlpha || texture.generateMipmaps) return
    const {width, height, data} = texture.image
    const stride = data.length / height
    // Every row of these textures is a multiple of even the largest UNPACK_ALIGNMENT.
    if ((stride * data.BYTES_PER_ELEMENT) % 8 !== 0) return
    if (texture.type === THREE.UnsignedShortType) {
        if (texture.format === THREE.RedIntegerFormat && stride === width) return {handle, format: gl.RED_INTEGER, type: gl.UNSIGNED_SHORT}
        if (texture.format === THREE.RGIntegerFormat && stride === 2 * width) return {handle, format: gl.RG_INTEGER, type: gl.UNSIGNED_SHORT}
    }
    if (texture.type === THREE.FloatType && texture.format === THREE.RGBAFormat && stride === 4 * width) {
        return {handle, format: gl.RGBA, type: gl.FLOAT}
    }
}

export function uploadRows(renderer: THREE.WebGLRenderer, textures: readonly TextureRows[]) {
    if (!textures.some(({changed}) => changed.size)) return
    const context = renderer.getContext?.()
    const gl = context && "UNPACK_ROW_LENGTH" in context ? context : undefined
    if (gl?.isContextLost()) return

    const pending = []
    for (const {texture, changed} of textures) {
        if (!changed.size) continue
        const spans = joinSpans(spansOf(Uint32Array.from(changed).sort()), MAX_ROW_UPLOADS)
        const target = gl && destination(renderer, gl, texture)
        if (target) {
            pending.push({texture, changed, spans, target})
            continue
        }
        for (const {start, count} of spans) {
            renderer.copyTextureToTexture(texture, texture,
                new THREE.Box2(new THREE.Vector2(0, start), new THREE.Vector2(texture.image.width, start + count)),
                new THREE.Vector2(0, start))
        }
        changed.clear()
    }
    if (!gl || !pending.length) return

    // Only 2D rows from typed arrays. Keep the active texture unit and restore its binding so
    // Three's state cache is still right. No calls into Three while its binding is borrowed.
    const previous = gl.getParameter(gl.TEXTURE_BINDING_2D)
    const unpack = [gl.UNPACK_ROW_LENGTH, gl.UNPACK_SKIP_PIXELS, gl.UNPACK_SKIP_ROWS, gl.UNPACK_FLIP_Y_WEBGL, gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL]
    const saved = unpack.map(key => gl.getParameter(key))
    try {
        unpack.forEach((key, i) => { if (saved[i]) gl.pixelStorei(key, 0) })
        for (const {texture, changed, spans, target} of pending) {
            gl.bindTexture(gl.TEXTURE_2D, target.handle)
            const {width, height, data} = texture.image
            const stride = data.length / height
            for (const {start, count} of spans) {
                gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, start, width, count, target.format, target.type, data, start * stride)
            }
            changed.clear()
        }
    } finally {
        gl.bindTexture(gl.TEXTURE_2D, previous)
        unpack.forEach((key, i) => { if (saved[i]) gl.pixelStorei(key, saved[i]) })
    }
}
