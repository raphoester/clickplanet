import * as THREE from "three"

import ringVertex from "@clickplanet/globe/shaders/ring/vertex.glsl"
import ringFragment from "@clickplanet/globe/shaders/ring/fragment.glsl"

// ClickPlanet's aiming ring (blasts.ts): a flat quad laid on the globe with a per-pixel ring shader, its edge filling in
// clockwise while the press is held. Gold where the bomb may fall, red where it is out of range.
const RING_MARGIN = 1.5

const Z_AXIS = new THREE.Vector3(0, 0, 1)

const TARGET_RED = new THREE.Color(1, 0.18, 0.1)
const IN_RANGE = new THREE.Color(1, 0.86, 0.35)

export type AimRing = {
    readonly mesh: THREE.Mesh
    // Shows the ring on centre, a point on the sphere, with radius of arc; hides it with none.
    setAim(centre: THREE.Vector3 | undefined, radius: number): void
    setCharge(progress: number): void
    setInRange(inRange: boolean): void
    update(seconds: number): void
    dispose(): void
}

export function createAimRing(): AimRing {
    const geometry = new THREE.PlaneGeometry(2, 2)
    const material = new THREE.ShaderMaterial({
        uniforms: {
            colour: {value: TARGET_RED.clone()},
            opacity: {value: 1},
            edgeAt: {value: 1 / RING_MARGIN},
            progress: {value: 0},
            bands: {value: 0},
        },
        vertexShader: ringVertex,
        fragmentShader: ringFragment,
        transparent: true,
        depthWrite: false,
    })
    const mesh = new THREE.Mesh(geometry, material)
    mesh.visible = false
    mesh.renderOrder = 2

    return {
        mesh,
        setAim(centre, radius) {
            mesh.visible = centre !== undefined
            if (!centre) return
            const normal = centre.clone().normalize()
            mesh.position.copy(normal).multiplyScalar(1.003)
            mesh.quaternion.setFromUnitVectors(Z_AXIS, normal)
            mesh.scale.setScalar(radius * RING_MARGIN)
        },
        setInRange(inRange) {
            material.uniforms.colour.value.copy(inRange ? IN_RANGE : TARGET_RED)
        },
        setCharge(progress) {
            material.uniforms.progress.value = progress
        },
        update(seconds) {
            material.uniforms.opacity.value = 0.85 + 0.15 * Math.sin(seconds * 4)
        },
        dispose() {
            geometry.dispose()
            material.dispose()
        },
    }
}
