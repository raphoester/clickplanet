import * as THREE from "three"
import type {VoidCell, VoidPatch} from "../../backends/backend.ts"

type Patch = Pick<VoidPatch, "freed" | "cells">
type Branch = {links: number[], point: THREE.Vector3, center: number, credit: number, born: number, start: number, from: number}
type PatchMesh = THREE.Mesh<THREE.InstancedBufferGeometry, THREE.ShaderMaterial>
type Clump = {tiles: Set<number>, mesh?: PatchMesh}

// Each strip follows the sphere. Its vertex shader bends, tapers and
// contracts it. The relief pass joins all strips to the same wet skin.
const trunk = 0, capillary = 1, feeler = 2, grip = 3, recoil = 4
export const retractionSeconds = 0.72
type Cut = {start: number, anchor: THREE.Vector3, mesh?: PatchMesh}
const ribbon = new THREE.PlaneGeometry(1, 2, 22, 1)

// The integer selects one of five server-earned anatomies. Its fractional
// part lets the organ swell with its local supply without changing level.
// Pre-progression replays only know the two energy capacities.
const youngCapacity = 36, matureTiles = 37, nurseryTiles = 182
export function heartGrowth(capacity: number, supplied: number, level?: number) {
    const young = capacity <= youngCapacity
    const ranked = level !== undefined && level >= 1 && level <= 5
    const stage = ranked ? level - 1 : young ? 0 : 1
    // A capacity upgrade at 37 tiles must not shrink a level 1 heart.
    const start = ranked || young ? 0 : matureTiles
    const limit = ranked || !young ? nurseryTiles : matureTiles
    const fill = Math.min(1, Math.max(0, (supplied - start) / (limit - start)))
    return stage + 0.55 * fill * (2 - fill)
}

function bundle(material: THREE.ShaderMaterial, strokes: number[], bounds: THREE.Sphere, cutAt = -1): PatchMesh {
    const geometry = new THREE.InstancedBufferGeometry()
    geometry.setAttribute("position", ribbon.attributes.position.clone())
    geometry.setIndex(ribbon.index!.clone())
    const instances = new THREE.InstancedInterleavedBuffer(new Float32Array(strokes), 10)
    geometry.setAttribute("root", new THREE.InterleavedBufferAttribute(instances, 3, 0))
    geometry.setAttribute("tip", new THREE.InterleavedBufferAttribute(instances, 3, 3))
    geometry.setAttribute("traits", new THREE.InterleavedBufferAttribute(instances, 4, 6))
    geometry.instanceCount = instances.count
    // All the fibres of a cut reverse together. Share one clock per
    // bundle, retaining each strand's individual birth time in traits.w.
    geometry.setAttribute("cutAt", new THREE.InstancedBufferAttribute(new Float32Array([cutAt]), 1, false, instances.count || 1))
    geometry.boundingSphere = bounds
    return new THREE.Mesh(geometry, material)
}

function random(seed: number) {
    let n = seed
    return () => {
        n = (Math.imul(n, 1664525) + 1013904223) >>> 0
        return n / 4294967296
    }
}

// Sparse spatial groups keep a cut local even when a colony has crossed
// continents. Changes to HP, reserve and exposure need no new geometry.
export function tendrils(
    scene: THREE.Scene, material: THREE.ShaderMaterial, positions: Float32Array,
    spacing: number, neighbours: (tile: number) => number[],
) {
    const living = new Map<number, Branch>()
    // Branches follow the local supply route. A different heart can
    // pay for the tile and earn its XP, even across a whole continent.
    const supplied = new Map<number, number>()
    const elsewhere = new Map<number, number>()
    const remote = new Map<number, number>()
    const resized = new Set<number>()
    function adjust(totals: Map<number, number>, id: number, delta: number) {
        const count = (totals.get(id) ?? 0) + delta
        if (count) totals.set(id, count)
        else totals.delete(id)
    }
    function resize(center: number, credit: number, delta: number) {
        if (!credit) return
        adjust(supplied, credit, delta)
        resized.add(credit)
        if (center !== credit) {
            adjust(elsewhere, center, delta)
            adjust(remote, credit, delta)
        }
    }
    const clumps = new Map<number, Clump>()
    const dirty = new Set<number>()
    const cuts = new Map<number, Cut>()
    const xyz = (id: number) => new THREE.Vector3().fromArray(positions, (id - 1) * 3)
    const bucket = (val: number) => Math.floor((val + 1) / (spacing * 12))
    const key = ({x, y, z}: THREE.Vector3) => (bucket(x) * 4096 + bucket(y)) * 4096 + bucket(z)
    const mark = (b: Branch) => {
        dirty.add(key(b.point))
        // The major vessels are issued by the heart that fed this tile.
        if (b.center) dirty.add(key(xyz(b.center)))
        for (const id of b.links) {
            const near = living.get(id)
            if (near) dirty.add(key(near.point))
        }
    }

    const stroke = (out: number[], a: THREE.Vector3, b: THREE.Vector3, kind: number, seed: number, radius: number, at: number) =>
        out.push(a.x, a.y, a.z, b.x, b.y, b.z, kind, seed * Math.PI * 2, radius, at)

    // Choose a neighbour draped toward the supplying heart. Small
    // deviations split a bundle into branches, without straight spokes.
    function parent(b: Branch, eligible?: (id: number) => boolean) {
        const heart = b.center ? xyz(b.center) : b.point
        let best = Infinity, chosen = 0
        for (const n of b.links) {
            const near = living.get(n)
            if (!near || (eligible && !eligible(n))) continue
            const rank = near.point.distanceTo(heart) / spacing + ((n * 0.618) % 1) * 0.65
            if (rank < best) {
                best = rank
                chosen = n
            }
        }
        return chosen
    }

    // Trace an artery along the actual tissue, ending at the last
    // uninterrupted tile. A single sweep spans several intervening
    // cells, instead of drawing a separate pipe between every pair.
    function arteries(heart: Branch, out: number[]) {
        const a = heart.point
        const first = heart.links[0]
        if (!first) return
        const axis = xyz(first).sub(a).normalize()
        const rng = random(heart.center ^ 0x613ab9)
        const seen = new Set<number>()
        const spread = Math.min(1, (supplied.get(heart.center) ?? 0) / nurseryTiles)
        for (let i = 0; i < 13; i++) {
            const dir = axis.clone().applyAxisAngle(a, (i + rng() * 0.46) * Math.PI * 2 / 13)
            const cross = new THREE.Vector3().crossVectors(a, dir)
            let at = heart, tip = 0, distance = 0
            for (let step = 0; step < 8; step++) {
                let score = Infinity, chosen = 0
                for (const n of at.links) {
                    const next = living.get(n)
                    if (!next || next.center !== heart.center) continue
                    const d = next.point.clone().sub(a)
                    const forward = d.dot(dir) / spacing
                    const side = Math.abs(d.dot(cross) / spacing)
                    if (side > 0.68 || forward <= distance + 0.38 || side >= score) continue
                    chosen = n
                    score = side
                }
                if (!chosen) break
                at = living.get(chosen)!
                distance = at.point.clone().sub(a).dot(dir) / spacing
                tip = chosen
            }
            if (!tip || seen.has(tip)) continue
            seen.add(tip)
            // Thin roots at first. The secondary trunks thicken as more
            // tissue attaches, without adding strips or crossing a cut.
            const strength = i % 3 === 0 ? 0.73 + 0.4 * spread : 0.24 + 0.8 * spread
            stroke(out, a, at.point, trunk, rng(), (0.142 + rng() * 0.19) * strength, heart.start)
        }
    }

    function draw(id: number, b: Branch, out: number[], now: number, survivors?: ReadonlyMap<number, VoidCell>) {
        const a = b.point
        const feed = parent(b)
        const rng = random(Math.imul(id, 0x9e3779b1))
        const reach = (to: THREE.Vector3, cut?: Cut) => {
            // Leave a clear gap around a severed heart even with another
            // frontier probing the same flag from the opposite side.
            if (!feed && b.center === id) to.lerp(a, 0.19)
            // Keep the exact curls on the retreating side. Give them room
            // to snap back before probes reach out into the new gap.
            const birth = cut ? Math.max(b.start, cut.start - 0.32) : b.start
            for (let i = 0; i < 6; i++) {
                stroke(out, a, to, feeler, rng(), (i === 0 ? 0.11 : 0.031) + rng() * 0.063, birth)
            }
        }
        const heart = b.center === id
        if (heart && !survivors) arteries(b, out)
        for (const n of b.links) {
            const near = living.get(n)
            if (!near) {
                reach(xyz(n), cuts.get(n))
                continue
            }
            const born = Math.max(b.start, near.start)
            const primary = n === feed && !heart
            if (primary || (id < n && rng() < 0.53)) {
                // Consume the same seeds on a cut so the next probe stays
                // put, but don't leave a capillary across a new gap.
                const seed = rng(), width = primary ? 0.016 + rng() * 0.062 : 0.012 + rng() * 0.028
                if (!survivors) stroke(out, primary ? near.point : a, primary ? a : near.point, capillary, seed, width, born)
            }
        }
        // There is no tile in the sea. Find gaps in the six directions
        // and let fine probes curl over the shore without inventing land.
        if (b.links.length < 6) {
            const offsets = b.links.map(n => xyz(n).sub(a).normalize())
            const step = offsets[0]?.clone() ?? new THREE.Vector3(1, 0, 0).cross(a).normalize()
            for (let i = 0; i < 6; i++) {
                if (!offsets.some(d => d.dot(step) > 0.76)) reach(a.clone().addScaledVector(step, spacing * 0.96))
                step.applyAxisAngle(a, Math.PI / 3)
            }
        }
        const base = living.get(b.from)
        if (base && now - b.start < 0.85 && (!survivors || survivors.has(b.from))) {
            for (let i = 0; i < 7; i++) stroke(out, base.point, a, grip, rng(), 0.05 + rng() * 0.11, b.start)
        }
    }

    // Several rings can arrive on one eruption beat. Seed the front
    // from existing tissue and walk outwards, so two simultaneous births
    // cannot spring out of each other in mid-air.
    function spread(growing: Map<number, Branch>, time: number) {
        const queue: number[] = []
        for (const [id, branch] of growing) {
            branch.from = parent(branch, n => !growing.has(n))
            if (branch.from) queue.push(id)
        }
        for (const id of queue) {
            const branch = growing.get(id)!
            for (const n of branch.links) {
                const child = growing.get(n)
                if (!child || child.from) continue
                child.from = id
                child.start = Math.min(time + 0.48, branch.start + 0.31)
                queue.push(n)
            }
        }
    }

    function remove(mesh: PatchMesh) {
        scene.remove(mesh)
        mesh.geometry.dispose()
    }

    function rebuild(now: number) {
        for (const k of dirty) {
            const group = clumps.get(k)
            if (!group) continue
            if (group.mesh) remove(group.mesh)
            if (!group.tiles.size) {
                clumps.delete(k)
                continue
            }
            const strokes: number[] = []
            const bounds = new THREE.Sphere()
            for (const id of group.tiles) {
                const branch = living.get(id)!
                bounds.expandByPoint(branch.point)
                draw(id, branch, strokes, now)
            }
            bounds.radius += 9 * spacing
            group.mesh = bundle(material, strokes, bounds)
            scene.add(group.mesh)
        }
        dirty.clear()
    }

    function release(id: number, cells: ReadonlyMap<number, VoidCell>, time: number) {
        const before = living.get(id)
        if (!before || cuts.has(id)) return
        // Pick a real, surviving attachment, including on a simultaneous
        // blast. An isolated piece folds back into its own centre.
        const age = time - before.start
        const base = age < 0.92 && cells.has(before.from) ? before.from : parent(before, n => cells.has(n))
        const anchor = living.get(base)?.point ?? before.point
        const cut: Cut = {start: time, anchor}
        const strokes: number[] = []
        draw(id, before, strokes, time, cells)
        const rng = random(id)
        // New tissue already has its original gripping strands.
        if (age >= 0.85) {
            for (const n of before.links) {
                if (!cells.has(n)) continue
                const root = xyz(n)
                for (let i = 0; i < 5; i++) stroke(strokes, root, before.point, recoil, rng(), 0.055 + rng() * 0.12, time)
            }
        }
        if (strokes.length) {
            cut.mesh = bundle(material, strokes, new THREE.Sphere(before.point, spacing * 2), time)
            scene.add(cut.mesh)
        }
        cuts.set(id, cut)
        clumps.get(key(before.point))!.tiles.delete(id)
        mark(before)
    }

    function drop(id: number) {
        const cut = cuts.get(id)
        if (cut?.mesh) remove(cut.mesh)
        cuts.delete(id)
    }

    function clear() {
        for (const group of clumps.values()) if (group.mesh) remove(group.mesh)
        for (const id of cuts.keys()) drop(id)
        clumps.clear()
        living.clear()
        supplied.clear()
        elsewhere.clear()
        remote.clear()
        resized.clear()
    }

    return {
        sync(cells: ReadonlyMap<number, VoidCell>, time: number, patch?: Patch) {
            if (!patch) clear()
            if (patch) {
                resized.clear()
                // Capture all the old silhouettes before opening any gap.
                // Adjacent kills must not invent feelers between them.
                for (const id of patch.freed) if (!cells.has(id)) release(id, cells, time)
                for (const id of patch.freed) {
                    if (cells.has(id)) continue
                    const before = living.get(id)
                    if (before) resize(before.center, before.credit, -1)
                    living.delete(id)
                }
            }
            const growing = new Map<number, Branch>()
            for (const {tileId: id} of patch?.cells ?? cells.values()) {
                const cell = cells.get(id)
                if (!cell) continue
                const before = living.get(id)
                const center = cell.localSource || cell.source
                if (!before || before.center !== center || before.credit !== cell.source) {
                    if (before) resize(before.center, before.credit, -1)
                    resize(center, cell.source, 1)
                    if (before?.center) dirty.add(key(xyz(before.center)))
                    if (before?.credit && before.credit !== before.center) dirty.add(key(xyz(before.credit)))
                    if (cell.localSource) dirty.add(key(xyz(cell.source)))
                }
                if (before && before.born === cell.born) {
                    before.credit = cell.source
                    if (before.center !== center) {
                        before.center = center
                        mark(before)
                    }
                    continue
                }
                // The old cut must never erase a new generation of tissue.
                if (cuts.has(id)) drop(id)
                const branch: Branch = {
                    point: xyz(id), links: neighbours(id), center, credit: cell.source, born: cell.born,
                    start: patch ? time + 0.12 * ((id * 0.75487766) % 1) : -10, from: 0,
                }
                const k = key(branch.point)
                const group = clumps.get(k) ?? {tiles: new Set<number>()}
                group.tiles.add(id)
                clumps.set(k, group)
                living.set(id, branch)
                if (patch) growing.set(id, branch)
                mark(branch)
            }
            if (growing.size) spread(growing, time)
            rebuild(time)
            return resized
        },
        supplied: (id: number) => supplied.get(id) ?? 0,
        creditedElsewhere: (id: number) => elsewhere.get(id) ?? 0,
        creditedRemotely: (id: number) => remote.get(id) ?? 0,
        growth(id: number) {
            const b = living.get(id)
            return b && {from: living.get(b.from)?.point ?? b.point, start: b.start}
        },
        cut: (id: number) => cuts.get(id),
        expire(time: number, finished?: (id: number) => void) {
            for (const [id, cut] of cuts) {
                if (time < cut.start + retractionSeconds) continue
                drop(id)
                finished?.(id)
            }
        },
        dispose: clear,
    }
}
