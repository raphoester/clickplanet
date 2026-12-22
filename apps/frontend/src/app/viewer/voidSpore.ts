import * as THREE from "three"
import type {WorldVoid} from "../../domain/worldVoid.ts"
import vertexShader from "./shaders/void/sporeVertex.glsl"
import fragmentShader from "./shaders/void/sporeFragment.glsl"

type Head = WorldVoid["head"]
type Projection = Record<"pixelRatio" | "pixelsPerRadian", THREE.IUniform<number>>

// The flights share geometry and a single clock. None creates a pickable
// cell, sea link or supply path between the origin and its destination.
export function createSpores(positions: Float32Array, projection: Projection) {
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
    const object = new THREE.Group()
    object.visible = false
    const source = new THREE.Vector3()
    const travel = {value: 0}, opacity = {value: 1}
    const trails: THREE.ShaderMaterial[] = []
    function clear() {
        object.clear()
        for (const material of trails) material.dispose()
        trails.length = 0
    }
    function add(tile: number) {
        if (!tile || tile * 3 > positions.length) return
        const tangent = new THREE.Vector3().fromArray(positions, (tile - 1) * 3).normalize()
        const angle = source.angleTo(tangent)
        if (!angle) return
        tangent.addScaledVector(source, -source.dot(tangent))
        // An operator may choose the antipode for an extra landing.
        if (tangent.lengthSq() < 1e-12) {
            if (Math.abs(source.x) < 0.9) tangent.set(1, 0, 0)
            else tangent.set(0, 1, 0)
            tangent.cross(source)
        }
        tangent.normalize()
        const material = new THREE.ShaderMaterial({
            uniforms: {
                pixelRatio: projection.pixelRatio, pixelsPerRadian: projection.pixelsPerRadian,
                source: {value: source}, tangentDir: {value: tangent}, angle: {value: angle}, travel, opacity,
            },
            transparent: true, depthTest: false, depthWrite: false, side: THREE.DoubleSide,
            forceSinglePass: true, vertexShader, fragmentShader,
        })
        const mesh = new THREE.Mesh(geometry, material)
        mesh.frustumCulled = false
        mesh.renderOrder = 1.75
        object.add(mesh)
        trails.push(material)
    }
    let at = 0, frozen = 0, prior: Head
    function sync(head: Head, now: number) {
        if (!head?.remainingBeats || !head.spore || !head.origin || head.origin * 3 > positions.length) {
            if (prior) clear()
            object.visible = false
            prior = undefined
            return
        }
        // The server fixes every destination at launch, including a spore
        // whose landing is subsequently blocked by a shield.
        const changed = head.opening.seq !== prior?.opening.seq || head.opening.epoch !== prior.opening.epoch
        if (changed) {
            clear()
            source.fromArray(positions, (head.origin - 1) * 3).normalize()
            add(head.spore)
            for (const tile of head.extraSpores ?? []) add(tile)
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
        object.visible = trails.length > 0 && (head.sporeInBeats ?? 0) <= 3 && head.remainingBeats >= 2
    }
    function frame(now: number, motion: boolean) {
        if (!object.visible || !prior) return
        const elapsed = prior.paused ? frozen : Math.max(0, now - at)
        const part = motion ? Math.min(1, elapsed / 1.5) : 0
        const left = prior.sporeInBeats ?? 0
        const t = motion ? Math.min(1, (3 - left + part) / 3) : 1
        travel.value = t * t * (3 - 2 * t)
        opacity.value = left ? 1 : Math.max(0, (prior.remainingBeats - part - 1) / 5)
    }
    return {object, sync, frame, dispose() {
        object.removeFromParent()
        clear()
        geometry.dispose()
    }}
}
