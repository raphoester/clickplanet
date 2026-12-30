import {describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {GestureSurface} from "./gestureSurface.ts"

function setup() {
    const live = new THREE.ShaderMaterial()
    const layer = new THREE.Mesh(new THREE.BufferGeometry(), live)
    const surface = new GestureSurface(layer)
    const camera = new THREE.Camera()
    const previous = new THREE.WebGLRenderTarget()
    const background = new THREE.Color(0x132030)
    const renderer = {
        getRenderTarget: () => previous,
        setRenderTarget: vi.fn(),
        getClearAlpha: () => 0.75,
        getClearColor: (out: THREE.Color) => out.copy(background),
        setClearColor: vi.fn(),
        clear: vi.fn(),
        render: vi.fn(),
        compile: vi.fn(),
    }
    const draw = (changed: boolean) => surface.draw(renderer as unknown as THREE.WebGLRenderer, camera, changed)
    return {renderer, layer, live, surface, draw, camera, background, previous}
}

describe("GestureSurface", () => {
    it("prepares both programs without painting or allocating a full-size target", () => {
        const {surface, renderer, camera, previous} = setup()
        surface.prepare(renderer as unknown as THREE.WebGLRenderer, camera)
        expect(renderer.compile).toHaveBeenCalledTimes(2)
        expect(renderer.setRenderTarget.mock.calls[0][0]).toMatchObject({width: 1, height: 1})
        expect(renderer.setRenderTarget).toHaveBeenLastCalledWith(previous)
        expect(renderer.render).not.toHaveBeenCalled()
    })

    it("reuses the colours only until the next live change, then releases the buffer at rest", () => {
        const {renderer, layer, live, draw, surface} = setup()
        draw(false)
        const cached = layer.material
        expect(cached).not.toBe(live)
        const target = renderer.setRenderTarget.mock.calls[0][0] as THREE.WebGLRenderTarget
        const disposed = vi.fn()
        target.addEventListener("dispose", disposed)
        expect(cached.uniforms.surface.value).toBe(target.texture)
        draw(false)
        expect(renderer.render).toHaveBeenCalledOnce()
        draw(true)
        expect(layer.material).toBe(live)
        draw(false)
        expect(renderer.render).toHaveBeenCalledTimes(2)
        expect(layer.material).toBe(cached)
        surface.release()
        expect(layer.material).toBe(live)
        expect(cached.uniforms.surface.value).toBeNull()
        surface.dispose()
        expect(disposed).toHaveBeenCalledOnce()
    })

    it("restores the original target, clear colour and material after a failed paint", () => {
        const {renderer, layer, live, draw, previous, background} = setup()
        renderer.render.mockImplementationOnce(() => { throw new Error("context lost") })
        expect(() => draw(false)).toThrow("context lost")
        expect(renderer.setRenderTarget).toHaveBeenLastCalledWith(previous)
        expect(renderer.setClearColor).toHaveBeenLastCalledWith(background, 0.75)
        expect(layer.material).toBe(live)
    })
})
