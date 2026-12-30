import * as THREE from "three"
import surfaceShader from "./shaders/territory/surface.glsl"

const WIDTH = 2048

// Only colours, never tile ids. Reuse them while the camera alone is moving. A changed frame
// always draws the live material, including while a new flag, a blast or a highlight is appearing.
export class GestureSurface {
    private readonly live: THREE.ShaderMaterial
    private readonly projected: THREE.ShaderMaterial
    private readonly plane: THREE.Mesh<THREE.PlaneGeometry, THREE.ShaderMaterial>
    private readonly scene = new THREE.Scene()
    private readonly clear = new THREE.Color()
    private target?: THREE.WebGLRenderTarget
    private valid = false

    constructor(private readonly layer: THREE.Mesh<THREE.BufferGeometry, THREE.ShaderMaterial>) {
        this.live = layer.material
        this.plane = new THREE.Mesh(new THREE.PlaneGeometry(2, 2), new THREE.ShaderMaterial({
            defines: {PAINT_SURFACE: 1},
            uniforms: this.live.uniforms,
            vertexShader: `
                varying vec3 vWorld;
                void main() {
                    vWorld = position;
                    gl_Position = vec4(position.xy, 0.0, 1.0);
                }`,
            fragmentShader: this.live.fragmentShader,
            blending: THREE.NoBlending,
            depthWrite: false,
            depthTest: false,
        }))
        this.plane.frustumCulled = false
        this.scene.add(this.plane)
        this.projected = new THREE.ShaderMaterial({
            uniforms: {surface: {value: null}},
            vertexShader: this.live.vertexShader,
            fragmentShader: surfaceShader,
            transparent: true,
            depthWrite: false,
        })
    }

    // The paint program targets a linear texture, the projection targets the screen. Compile
    // each against the right colour space without holding a full-size target while at rest.
    prepare(renderer: THREE.WebGLRenderer, camera: THREE.Camera) {
        const previous = renderer.getRenderTarget()
        const tiny = new THREE.WebGLRenderTarget(1, 1, {depthBuffer: false})
        try {
            renderer.setRenderTarget(tiny)
            renderer.compile(this.scene, camera)
        } finally {
            renderer.setRenderTarget(previous)
            tiny.dispose()
        }
        renderer.compile(new THREE.Mesh(this.layer.geometry, this.projected), camera)
    }

    draw(renderer: THREE.WebGLRenderer, camera: THREE.Camera, changed: boolean) {
        this.layer.material = this.live
        if (changed) {
            this.valid = false
            return
        }
        if (!this.valid) {
            const target = this.target ??= new THREE.WebGLRenderTarget(WIDTH, WIDTH / 2, {
                wrapS: THREE.RepeatWrapping, minFilter: THREE.LinearFilter, magFilter: THREE.LinearFilter,
                depthBuffer: false, stencilBuffer: false, generateMipmaps: false,
            })
            const previous = renderer.getRenderTarget()
            const alpha = renderer.getClearAlpha()
            renderer.getClearColor(this.clear)
            try {
                renderer.setRenderTarget(target)
                renderer.setClearColor(0, 0)
                renderer.clear(true, false, false)
                renderer.render(this.scene, camera)
            } finally {
                renderer.setRenderTarget(previous)
                renderer.setClearColor(this.clear, alpha)
            }
            this.projected.uniforms.surface.value = target.texture
            this.valid = true
        }
        this.layer.material = this.projected
    }

    // Release the 8 MiB target as soon as the gesture ends. The programs can be reused.
    release() {
        if (!this.target) return
        this.layer.material = this.live
        this.valid = false
        this.projected.uniforms.surface.value = null
        this.target.dispose()
        this.target = undefined
    }

    dispose() {
        this.release()
        this.projected.dispose()
        this.plane.geometry.dispose()
        // The uniforms and their textures still belong to the live layer.
        this.plane.material.dispose()
    }
}
