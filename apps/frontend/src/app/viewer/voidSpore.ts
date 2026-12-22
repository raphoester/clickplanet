import * as THREE from "three"
import type {WorldVoid} from "../../domain/worldVoid.ts"
import vertexShader from "./shaders/void/sporeVertex.glsl"
import fragmentShader from "./shaders/void/sporeFragment.glsl"

type Head = WorldVoid["head"]
type Projection = Record<"pixelRatio" | "pixelsPerRadian", THREE.IUniform<number>>

// A transient trail above the great circle. No map cell, picking geometry,
// sea link or supply path exists between these two positions.
export function createSpore(positions: Float32Array, projection: Projection) {
    const geometry = new THREE.BufferGeometry()
    const vertices: number[] = [], indices: number[] = []
    const segments = 256
    for (let lane = -2; lane <= 2; lane++) {
        for (let i = 0; i <= segments; i++) {
            const k = vertices.length / 3
            vertices.push(i / segments, -1, lane, i / segments, 1, lane)
            if (i) indices.push(k - 2, k - 1, k, k, k - 1, k + 1)
        }
    }
    geometry.setAttribute("position", new THREE.Float32BufferAttribute(vertices, 3))
    geometry.setIndex(indices)
    const source = new THREE.Vector3(), tangent = new THREE.Vector3()
    const angle = {value: 0}, travel = {value: 0}, opacity = {value: 1}
    const material = new THREE.ShaderMaterial({
        uniforms: {
            pixelRatio: projection.pixelRatio, pixelsPerRadian: projection.pixelsPerRadian,
            source: {value: source}, tangentDir: {value: tangent}, angle, travel, opacity,
        },
        transparent: true, depthTest: false, depthWrite: false, side: THREE.DoubleSide,
        forceSinglePass: true, vertexShader, fragmentShader,
    })
    const mesh = new THREE.Mesh(geometry, material)
    mesh.frustumCulled = false
    mesh.renderOrder = 1.75
    mesh.visible = false
    let at = 0, frozen = 0, prior: Head
    function sync(head: Head, now: number) {
        if (!head?.remainingBeats || !head.spore || !head.origin ||
            Math.max(head.spore, head.origin) * 3 > positions.length) {
            mesh.visible = false
            prior = undefined
            return
        }
        const changed = head.spore !== prior?.spore || head.origin !== prior.origin ||
            head.opening.seq !== prior.opening.seq || head.opening.epoch !== prior.opening.epoch
        if (changed) {
            source.fromArray(positions, (head.origin - 1) * 3).normalize()
            tangent.fromArray(positions, (head.spore - 1) * 3).normalize()
            angle.value = source.angleTo(tangent)
            tangent.addScaledVector(source, -source.dot(tangent)).normalize()
        }
        if (changed || head.remainingBeats !== prior?.remainingBeats) {
            at = now
            frozen = 0
        } else if (head.paused && !prior?.paused) {
            frozen = Math.max(0, now - at)
        } else if (!head.paused && prior?.paused) {
            at = now - frozen
        }
        prior = head
        mesh.visible = angle.value > 0 && (head.sporeInBeats ?? 0) <= 3 && head.remainingBeats >= 2
    }
    function frame(now: number, motion: boolean) {
        if (!mesh.visible || !prior) return
        const elapsed = prior.paused ? frozen : Math.max(0, now - at)
        const part = motion ? Math.min(1, elapsed / 1.5) : 0
        const left = prior.sporeInBeats ?? 0
        const t = motion ? Math.min(1, (3 - left + part) / 3) : 1
        travel.value = t * t * (3 - 2 * t)
        opacity.value = left ? 1 : Math.max(0, (prior.remainingBeats - part - 1) / 5)
    }
    return {mesh, sync, frame, dispose() {
        mesh.removeFromParent()
        geometry.dispose()
        material.dispose()
    }}
}
