import * as THREE from "three"
import {incomingAid, type WorldVoid} from "../../domain/worldVoid.ts"
import vertexShader from "./shaders/void/aidVertex.glsl"
import fragmentShader from "./shaders/void/aidFragment.glsl"

type Surface = Pick<WorldVoid, "cells" | "routes"> & Partial<Pick<WorldVoid, "head">>
type Projection = Record<"pixelRatio" | "pixelsPerRadian" | "time" | "motion", THREE.IUniform<number>>
type Neighbours = (id: number) => number[]

// Trace a vein through live tissue, including completed bridges only.
// A stale route during a cut must never draw across the newly opened gap.
export function vein({cells, routes}: Surface, neighbours: Neighbours, from: number, to: number) {
    if (!cells.get(from)?.source || !cells.get(to)?.source) return []
    const sea = new Map<number, number[]>()
    function link(a: number, b: number) {
        const ends = sea.get(a)
        if (ends) ends.push(b)
        else sea.set(a, [b])
    }
    for (const {fromTile, toTile, remaining} of routes) {
        if (remaining) continue
        link(fromTile, toTile)
        link(toTile, fromTile)
    }
    const queue = [from], parent = new Map([[from, 0]])
    for (let i = 0; i < queue.length; i++) {
        const id = queue[i]
        const shore = sea.get(id)
        const adjacent = neighbours(id)
        for (const next of shore ? adjacent.concat(shore) : adjacent) {
            if (parent.has(next) || !cells.get(next)?.source) continue
            parent.set(next, id)
            if (next === to) {
                const path = [to]
                for (let p = id; p; p = parent.get(p)!) path.push(p)
                return path.reverse()
            }
            queue.push(next)
        }
    }
    return []
}

// Follow the shortest arc. Even a transfer to the antipode has a
// well-defined tangent, so the tentacle can never pass through the globe.
function arc(from: THREE.Vector3, to: THREE.Vector3, steps: number) {
    const axis = from.clone().cross(to)
    if (axis.lengthSq() < 1e-12) {
        axis.set(Math.abs(from.x) < 0.9 ? 1 : 0, Math.abs(from.x) < 0.9 ? 0 : 1, 0).cross(from)
    }
    axis.normalize()
    const angle = from.angleTo(to)
    return Array.from({length: steps + 1}, (_, i) => from.clone().applyAxisAngle(axis, angle * i / steps))
}

function strip(points: THREE.Vector3[]) {
    const pos: number[] = [], direction: number[] = [], uv: number[] = [], indices: number[] = []
    const tangent = new THREE.Vector3()
    for (let i = 0; i < points.length; i++) {
        const p = points[i]
        tangent.subVectors(points[i + 1] ?? p, points[i - 1] ?? p).normalize()
        for (const side of [-1, 1]) {
            pos.push(p.x, p.y, p.z)
            direction.push(tangent.x, tangent.y, tangent.z)
            uv.push(i / (points.length - 1), side)
        }
        const k = 2 * i
        if (i) indices.push(k - 2, k - 1, k, k, k - 1, k + 1)
    }
    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3))
    geometry.setAttribute("along", new THREE.Float32BufferAttribute(direction, 3))
    geometry.setAttribute("uv", new THREE.Float32BufferAttribute(uv, 2))
    geometry.setIndex(indices)
    return geometry
}

// Only the selected receiver shows a paid transfer. Keep the path while
// the same pair is active, even if the amount changes on every beat.
export function createAid(world: Surface, positions: Float32Array, spacing: number, neighbours: Neighbours, shared: Projection) {
    const donor = {value: new THREE.Vector3()}
    const remote = {value: false}
    const arcLength = {value: 0}
    const material = new THREE.ShaderMaterial({
        uniforms: {...shared, remote, arcLength, spacing: {value: spacing}},
        transparent: true, depthTest: false, depthWrite: false, side: THREE.DoubleSide,
        forceSinglePass: true, vertexShader, fragmentShader,
    })
    const object = new THREE.Mesh(new THREE.BufferGeometry(), material)
    object.frustumCulled = false
    object.renderOrder = 1.7
    object.visible = false
    const xyz = (id: number) => new THREE.Vector3().fromArray(positions, (id - 1) * 3).normalize()
    let from = 0, to = 0, path: number[] = []
    let routes = world.routes
    function sync(selected: number, freed?: readonly number[]) {
        const aid = selected && !world.head?.paused && !world.head?.remainingBeats && incomingAid(world.cells, selected)
        if (aid && object.visible && aid.from === from && selected === to && remote.value === aid.remote &&
            (aid.remote || (freed && routes === world.routes && !freed.some(id => path.includes(id))))) return
        object.visible = false
        donor.value.set(0, 0, 0)
        if (!aid || aid.from * 3 > positions.length || selected * 3 > positions.length) {
            path = []
            return
        }
        from = aid.from
        to = selected
        routes = world.routes
        remote.value = aid.remote
        path = aid.remote ? [from, to] : vein(world, neighbours, from, to)
        if (path.length < 2) return
        const centres = path.map(xyz)
        // Round the corners of the hex path without skipping over a cut.
        const rounded = centres.map((p, i) => i && i + 1 < path.length
            ? p.clone().multiplyScalar(2).add(centres[i-1]).add(centres[i+1]).normalize() : p)
        const points = aid.remote ? arc(centres[0], centres[1], 384) :
            new THREE.CatmullRomCurve3(rounded).getPoints((path.length - 1) * 3).map(p => p.normalize())
        arcLength.value = points[0].angleTo(points[points.length - 1])
        donor.value.copy(points[0])
        object.geometry.dispose()
        object.geometry = strip(points)
        object.visible = true
    }
    return {
        object, donor, sync,
        dispose() {
            object.geometry.dispose()
            material.dispose()
        },
    }
}
