import * as THREE from "three"
import type {WorldVoid} from "../../domain/worldVoid.ts"
import vertexShader from "./shaders/void/sporeVertex.glsl"
import fragmentShader from "./shaders/void/sporeFragment.glsl"

type Head = WorldVoid["head"]
type Projection = Record<"pixelRatio" | "pixelsPerRadian", THREE.IUniform<number>>
const stopped = (head: Head) => head?.paused || head?.migration?.held
const countdown = (head: Head) => head?.migration?.remainingBeats ?? head?.remainingBeats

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
    // A screen-facing bud sits exactly at the chosen landing site. Reuse
    // this strip's draw call and hide the quad during opening flights.
    const tip = vertices.length / 3
    vertices.push(-1, -1, 3, 1, -1, 3, 1, 1, 3, -1, 1, 3)
    indices.push(tip, tip + 1, tip + 2, tip, tip + 2, tip + 3)
    geometry.setAttribute("position", new THREE.Float32BufferAttribute(vertices, 3))
    geometry.setIndex(indices)
    const object = new THREE.Group()
    object.visible = false
    const source = new THREE.Vector3()
    // The parent stays put, even after landing. The header starts or
    // cancels the pulse without rebuilding the colony's geometry.
    const departure = {value: new THREE.Vector4(0, 0, 0, 0)}
    const travel = {value: 0}, opacity = {value: 1}, forecast = {value: false}
    const convoy = {value: 0}
    const trails: THREE.ShaderMaterial[] = []
    let relief: {tile: number, born: number, start: number} | undefined
    function clear() {
        relief = undefined
        object.visible = false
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
                source: {value: source}, tangentDir: {value: tangent}, angle: {value: angle}, travel, opacity, forecast, convoy,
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
    // A reinforcement has already landed. Trace the real transfer once,
    // without a destination marker, a forecast or a second attack target.
    function reinforce(from: number, tile: number, born: number, now: number) {
        if (prior || relief || !from || from * 3 > positions.length) return
        source.fromArray(positions, (from - 1) * 3).normalize()
        add(tile)
        if (!trails.length) return
        relief = {tile, born, start: now}
        forecast.value = false
        convoy.value = 0
        opacity.value = 1
        travel.value = 0
        object.visible = true
    }
    function sync(head: Head, now: number, live?: WorldVoid["cells"]) {
        if (relief) {
            const cell = live?.get(relief.tile)
            if (head && !head.paused && !countdown(head) &&
                cell?.core === relief.tile && cell.born === relief.born) return
            clear()
        }
        const trip = head?.migration
        const from = trip?.fromTile ?? head?.origin
        const to = trip?.toTile ?? head?.spore
        if (!head || !countdown(head) || !to || !from || from * 3 > positions.length) {
            if (prior) clear()
            departure.value.w = 0
            object.visible = false
            prior = undefined
            return
        }
        // The server fixes every destination at launch, including a spore
        // whose landing is subsequently blocked by a shield.
        const changed = head.opening.seq !== prior?.opening.seq || head.opening.epoch !== prior.opening.epoch ||
            trip?.fromTile !== prior.migration?.fromTile || trip?.toTile !== prior.migration?.toTile
        if (changed) {
            clear()
            source.fromArray(positions, (from - 1) * 3)
            departure.value.set(source.x, source.y, source.z, 0)
            source.normalize()
            add(to)
            if (!trip) for (const tile of head.extraSpores ?? []) add(tile)
        }
        if (changed || countdown(head) !== countdown(prior)) {
            at = now
            frozen = 0
        } else if (stopped(head) && !stopped(prior)) {
            frozen = Math.max(0, now - at)
        } else if (!stopped(head) && stopped(prior)) {
            at = now - frozen
        }
        prior = head
        forecast.value = !!trip
        convoy.value = trip ? head.seedWindow?.movingHearts ?? 0 : 0
        object.visible = trails.length > 0 && (!!trip ||
            (head.sporeInBeats ?? 0) <= 3 && head.remainingBeats >= 2)
    }
    function frame(now: number, motion: boolean) {
        if (relief) {
            const age = now - relief.start
            if (!motion || age >= 1.5) return clear()
            travel.value = THREE.MathUtils.smoothstep(age, 0, 1)
            opacity.value = 1 - THREE.MathUtils.smoothstep(age, 1, 1.5)
            return
        }
        if (!prior) return
        const elapsed = stopped(prior) ? frozen : Math.max(0, now - at)
        const part = motion ? Math.min(1, elapsed / 1.5) : 0
        const trip = prior.migration
        if (trip) departure.value.w = motion ? Math.min(1, trip.flightBeats / Math.max(1, trip.remainingBeats - part)) : 1
        if (!object.visible) return
        const left = trip?.remainingBeats ?? prior.sporeInBeats ?? 0
        const duration = trip?.flightBeats ?? 3
        const t = left > duration ? 0 : motion ? Math.min(1, (duration - left + part) / duration) : 1
        travel.value = t * t * (3 - 2 * t)
        opacity.value = left ? 1 : Math.max(0, (prior.remainingBeats - part - 1) / 5)
    }
    return {object, departure, sync, reinforce, frame, dispose() {
        object.removeFromParent()
        clear()
        geometry.dispose()
    }}
}
