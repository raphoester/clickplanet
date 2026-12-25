import * as THREE from "three"
import type {VoidCell, VoidLink, VoidPatch} from "../../backends/backend.ts"
import type {WorldVoid} from "../../domain/worldVoid.ts"
import {heartAtlas, heartDigits} from "./voidAnatomy.ts"
import {heartGrowth, retractionSeconds, tendrils} from "./voidTendrils.ts"
import {createAid, vein} from "./voidAid.ts"
import {createSpores} from "./voidSpore.ts"
import branchVertex from "./shaders/void/branchVertex.glsl"
import branchFragment from "./shaders/void/branchFragment.glsl"
import reliefVertex from "./shaders/void/reliefVertex.glsl"
import reliefFragment from "./shaders/void/reliefFragment.glsl"
import vertexShader from "./shaders/void/vertex.glsl"
import fragmentShader from "./shaders/void/fragment.glsl"

type Shared = Record<"pointSize" | "pixelRatio" | "motion" | "pixelsPerRadian", THREE.IUniform<number>>

function cloudOf(material: THREE.ShaderMaterial, order: number, hearts = false) {
    const geometry = new THREE.BufferGeometry()
    const cloud = hearts ? new THREE.Mesh(geometry, material) : new THREE.Points(geometry, material)
    // The positions move as tissue grows. The shader culls the far side.
    cloud.frustumCulled = false
    cloud.renderOrder = order
    cloud.geometry.setDrawRange(0, 0)
    return cloud
}

// Packed slots keep a hit local, including removal from the middle of a
// colony. No allocation proportional to the planet or a preset area cap.
function surface(material: THREE.ShaderMaterial, positions: Float32Array, order: number, supplied?: (id: number) => number) {
    const cloud = cloudOf(material, order, !!supplied)
    const slots = new Map<number, number>()
    const ids: number[] = []
    let xyz: THREE.BufferAttribute
    let data: THREE.BufferAttribute
    let growth: THREE.BufferAttribute
    let wound: THREE.BufferAttribute
    let maturity: THREE.BufferAttribute | undefined
    function updateCount() {
        const geometry = cloud.geometry
        if (geometry instanceof THREE.InstancedBufferGeometry) geometry.instanceCount = ids.length
        else geometry.setDrawRange(0, ids.length)
    }
    const grow = (atLeast = 0) => {
        const size = Math.max(16, ids.length * 2, atLeast)
        const next = supplied ? new THREE.InstancedBufferGeometry() : new THREE.BufferGeometry()
        const Attribute = supplied ? THREE.InstancedBufferAttribute : THREE.BufferAttribute
        const attribute = (old: THREE.BufferAttribute | undefined, width: number) => {
            const array = new Float32Array(size * width)
            if (old) array.set(old.array)
            const attr = new Attribute(array, width).setUsage(THREE.DynamicDrawUsage)
            // Three clears partial ranges on updates, but the first upload
            // creates a whole buffer and would leave those ranges behind.
            return attr.onUpload(() => attr.clearUpdateRanges())
        }
        xyz = attribute(xyz, 3)
        data = attribute(data, 4)
        if (supplied) {
            // Only organs can outgrow the GPU's point-size limit on a
            // high-DPI phone. Give them one shared screen-facing quad.
            next.setAttribute("position", new THREE.Float32BufferAttribute([-1, -1, 0, 1, -1, 0, 1, 1, 0, -1, 1, 0], 3))
            next.setIndex([0, 1, 2, 0, 2, 3])
            next.setAttribute("centre", xyz)
            maturity = attribute(maturity, 1)
            next.setAttribute("maturity", maturity)
        } else {
            next.setAttribute("position", xyz)
        }
        next.setAttribute("tissue", data)
        growth = attribute(growth, 4)
        next.setAttribute("growth", growth)
        wound = attribute(wound, 1)
        next.setAttribute("wound", wound)
        cloud.geometry.dispose()
        cloud.geometry = next
    }
    const touch = (attribute: THREE.BufferAttribute, i: number) => {
        // A map read fills consecutive slots. Keep one range for the run
        // instead of making the renderer sort an entry per occupied tile.
        const last = attribute.updateRanges.at(-1)
        const width = attribute.itemSize
        const start = i * width
        if (last && last.start <= start && start <= last.start + last.count) {
            last.count = Math.max(last.count, start + width - last.start)
        } else {
            attribute.addUpdateRange(start, width)
        }
        attribute.needsUpdate = true
    }
    // A remote cut can resize an organ without changing its own cell.
    // Leave its energy, wound and animation clocks untouched in that case.
    function resizeHeart(cell: VoidCell, at = slots.get(cell.tileId), fresh = false) {
        if (!maturity || !supplied || at === undefined) return
        const mass = Math.fround(heartGrowth(cell.energyCapacity, supplied(cell.tileId), cell.level))
        // A rebuild can replace pending upload ranges before the globe
        // renders. A reused CPU slot then says nothing about the GPU slot.
        if (!fresh && maturity.getX(at) === mass) return
        maturity.setX(at, mass)
        touch(maturity, at)
    }
    return {
        cloud,
        resizeHeart,
        has: (id: number) => slots.has(id),
        position(id: number, point: THREE.Vector3) {
            const at = slots.get(id)
            if (at === undefined) return
            xyz.setXYZ(at, point.x, point.y, point.z)
            touch(xyz, at)
        },
        clear(size = 0) {
            if (size > (xyz?.count ?? 0)) grow(size)
            xyz?.clearUpdateRanges()
            data?.clearUpdateRanges()
            growth?.clearUpdateRanges()
            wound?.clearUpdateRanges()
            maturity?.clearUpdateRanges()
            ids.length = 0
            slots.clear()
            updateCount()
        },
        // A zero hit count is reserved for a visual remnant. The world
        // has already released the tile, so it has no marker or hit box.
        pull(id: number, anchor: THREE.Vector3, start: number) {
            const at = slots.get(id)
            if (at === undefined || data.getX(at) === 0) return
            data.setX(at, 0)
            // A remnant can't be wounded. Keep its birth here so a cut
            // during growth reverses from the size it actually reached.
            wound.setX(at, growth.getW(at))
            touch(wound, at)
            growth.setXYZW(at, anchor.x, anchor.y, anchor.z, start)
            touch(data, at)
            touch(growth, at)
        },
        put(id: number, now: number, cell?: VoidCell, sprout?: {from: THREE.Vector3, start: number}) {
            let at = slots.get(id)
            if (!cell) {
                if (at === undefined) return
                slots.delete(id)
                const last = ids.pop()!
                if (last !== id) {
                    slots.set(last, at)
                    ids[at] = last
                    for (const attr of [xyz, data, growth, wound, maturity]) {
                        if (!attr) continue
                        attr.copyAt(at, attr, ids.length)
                        touch(attr, at)
                    }
                }
                updateCount()
                return
            }
            const hits = cell.hp
            const birth = sprout ? Math.fround(sprout.start) : -10
            const fresh = at === undefined || data.getX(at) === 0 || growth.getW(at) !== birth
            if (at === undefined) {
                if (!xyz || xyz.count === ids.length) grow()
                at = ids.length
                ids.push(id)
                slots.set(id, at)
                const start = (id - 1) * 3
                xyz.setXYZ(at, positions[start], positions[start + 1], positions[start + 2])
                touch(xyz, at)
                updateCount()
            }
            if (fresh) {
                growth.setXYZW(at, sprout?.from.x ?? 0, sprout?.from.y ?? 0, sprout?.from.z ?? 0, birth)
                touch(growth, at)
            }
            // Recoil on tissue damage and drops in the heart's energy.
            // Reusing a packed slot must not inherit its previous wound.
            const previous = data.getX(at)
            if (fresh || (cell.open && previous > hits) || previous < -hits) {
                wound.setX(at, fresh ? -10 : now)
                touch(wound, at)
            }
            // Negative values identify a heart and carry its fullness into
            // the pulse. Retraction keeps this value after the hit count clears.
            // A reserved site is distinct from a paid bud (0 < stage <= 1).
            const stage = cell.core === id ? -hits / (cell.energyCapacity || hits)
                : cell.nursery ? 2 : cell.gestation / 100
            if (maturity) resizeHeart(cell, at, fresh)
            // A living tile with a supplier cannot be necrotic. Reuse its
            // unused countdown for the supplier ID in the membrane pass.
            // In the separate organ buffer a negative value means contraction.
            const state = supplied ? (cell.contracting ? -1 : 0) : cell.dying || -cell.source
            data.setXYZW(at, cell.open ? hits : -hits, stage, state, id * 1.618 % (2 * Math.PI))
            touch(data, at)
        },
    }
}

// A filament is a picture between two shores. The sea has no tile id
// and is never handed to the picker or added to the land graph.
export function strands(links: readonly VoidLink[], positions: Float32Array, spacing: number) {
    const xyz: number[] = []
    const data: number[] = []
    for (const {fromTile, toTile, remaining} of links) {
        // Preparation stays on shore. The final four beats travel to land.
        if (remaining > 4) continue
        const a = new THREE.Vector3().fromArray(positions, (fromTile - 1) * 3)
        const b = new THREE.Vector3().fromArray(positions, (toTile - 1) * 3)
        const across = a.clone().cross(b).normalize()
        const steps = Math.max(4, Math.ceil(5 * a.angleTo(b) / spacing))
        const fraction = Math.min(1, (5 - remaining) / 5)
        const point = new THREE.Vector3()
        for (let i = 0; i <= steps * fraction; i++) {
            const t = i / steps
            const curl = Math.sin(t * Math.PI) * Math.sin(t * 11 + fromTile) * spacing * 0.53
            point.lerpVectors(a, b, t).addScaledVector(across, curl).normalize()
            xyz.push(point.x, point.y, point.z)
            data.push(0, 0.52 + 0.25 * Math.abs(2 * t - 1), 0, t * 9)
        }
    }
    return {xyz, data}
}

// One offscreen relief pass, then one light calculation per visible pixel.
// MAX joins touching cells, cords and probes before shading, regardless
// of their insertion order. No colour seam can cover the next tile's HUD.
export function createVoidLayer(
    world: Pick<WorldVoid, "cells" | "routes"> & Partial<Pick<WorldVoid, "head">>, positions: Float32Array, spacing: number,
    shared: Shared, neighbours: (tile: number) => number[],
    seconds = () => performance.now() / 1000,
) {
    const object = new THREE.Group()
    const field = new THREE.Scene()
    const target = new THREE.WebGLRenderTarget(1, 1, {depthBuffer: false, stencilBuffer: false})
    const muscle = new THREE.CanvasTexture(heartAtlas())
    const digits = new THREE.CanvasTexture(heartDigits())
    const {pointSize, pixelRatio, pixelsPerRadian} = shared
    const ratio = {value: 1}, scale = {value: 1}, pixel = {value: new THREE.Vector2()}
    // The globe's ambient clock sleeps on an idle page. A growth patch
    // must still settle into its final shape while nobody is watching.
    const time = {value: seconds()}, motion = {value: shared.motion.value}
    const spores = createSpores(positions, shared)
    const aid = createAid(world, positions, spacing, neighbours, {time, motion, pixelRatio, pixelsPerRadian})
    const uniforms = {
        pointSize, pixelRatio, time, motion, ratio, scale, pixel, spacing: {value: spacing},
        departure: spores.departure, donor: aid.donor, inspected: {value: 0},
        organ: {value: muscle}, digits: {value: digits}, relief: {value: target.texture},
        retractionSeconds: {value: retractionSeconds},
    }
    const settings = {uniforms, transparent: true, depthTest: false, depthWrite: false}
    const join = {
        blending: THREE.CustomBlending, blendEquation: THREE.MaxEquation, blendSrc: THREE.OneFactor,
        blendDst: THREE.OneFactor, side: THREE.DoubleSide, forceSinglePass: true,
    } as const
    const material = (layer: string, relief = false) => new THREE.ShaderMaterial({
        ...settings, ...(relief ? join : {}), defines: {[layer]: 1}, vertexShader, fragmentShader,
    })

    const sea = cloudOf(material("STRAND", true), 1)
    const body = surface(material("TISSUE", true), positions, 2)
    const branch = new THREE.ShaderMaterial({...settings, ...join, vertexShader: branchVertex, fragmentShader: branchFragment})
    const arms = tendrils(field, branch, positions, spacing, neighbours)
    field.add(sea, body.cloud)

    const skin = new THREE.Mesh(new THREE.PlaneGeometry(2, 2), new THREE.ShaderMaterial({
        ...settings, vertexShader: reliefVertex, fragmentShader: reliefFragment,
    }))
    skin.frustumCulled = false
    // Paint over country and province boundaries, beneath live highlights.
    skin.renderOrder = 1.5
    // A cut can expose a lobe right under a massive heart's roots.
    // Its hit marks must stay in front and on their own tile.
    const marks = cloudOf(material("MARK"), 3)
    // The marker and mask read the same packed buffer. Only the marker
    // touches the main framebuffer, after the combined skin is drawn.
    marks.geometry.dispose()
    const organs = surface(material("ORGAN"), positions, 2, arms.supplied)
    object.add(skin, marks, organs.cloud)
    object.add(spores.object, aid.object)

    // At most one move per beat. Slide the existing muscle through
    // connected tissue without animating a capture on either end.
    const centre = new THREE.Vector3()
    let moving: {tile: number, born: number, start: number, path: THREE.CatmullRomCurve3} | undefined
    function slide(now: number) {
        if (!moving) return
        const {tile, born, start, path} = moving
        const cell = world.cells.get(tile)
        if (cell?.core !== tile || cell.born !== born || !motion.value || now - start >= 1.15) {
            organs.position(tile, centre.fromArray(positions, (tile - 1) * 3))
            moving = undefined
            return
        }
        const t = THREE.MathUtils.smoothstep(now - start, 0, 1.15)
        organs.position(tile, path.getPoint(t, centre).normalize())
    }

    let routes: readonly VoidLink[] | undefined
    const put = (id: number, now: number) => {
        const cell = world.cells.get(id)
        const cut = !cell && arms.cut(id)
        if (cut) {
            body.pull(id, cut.anchor, cut.start)
            organs.pull(id, cut.anchor, cut.start)
            return
        }
        const sprout = arms.growth(id)
        body.put(id, now, cell, sprout)
        organs.put(id, now, cell?.core === id ? cell : undefined, sprout)
    }
    const expire = (now: number) => arms.expire(now, id => {
        body.put(id, now)
        organs.put(id, now)
    })
    const size = new THREE.Vector2()
    const clear = new THREE.Color()
    const forward = new THREE.Vector3()
    const frustum = new THREE.Frustum()
    const projection = new THREE.Matrix4()
    const bounds = new THREE.Sphere()
    const lookingAt = (camera: THREE.Camera) => {
        if (spores.object.visible || aid.object.visible) return true
        if (!bounds.isEmpty()) {
            forward.setFromMatrixColumn(camera.matrixWorld, 2)
            if (forward.dot(bounds.center) < -bounds.radius) return false
            projection.multiplyMatrices(camera.projectionMatrix, camera.matrixWorldInverse)
            frustum.setFromProjectionMatrix(projection)
            return frustum.intersectsSphere(bounds)
        }
        return true
    }

    return {
        object,
        get empty() { return body.cloud.geometry.drawRange.count === 0 },
        supplied: arms.supplied,
        inspect(heart?: number) {
            uniforms.inspected.value = heart ?? 0
            aid.sync(uniforms.inspected.value)
        },
        sync(patch?: Pick<VoidPatch, "freed" | "cells">) {
            const now = seconds()
            spores.sync(world.head, now, patch ? world.cells : undefined)
            if (uniforms.inspected.value) aid.sync(uniforms.inspected.value, patch?.freed)
            if (patch) expire(now)
            const resized = arms.sync(world.cells, now, patch)
            if (patch) {
                for (const {tileId} of patch.cells) {
                    const cell = world.cells.get(tileId)
                    // A follow-up hit or a duplicate patch may carry the
                    // same travel metadata until the next server beat.
                    const arrived = cell?.core === tileId && !organs.has(tileId)
                    put(tileId, now)
                    if (!arrived || !cell?.movedFrom || !shared.motion.value) continue
                    // A remote donor leaves an empty footprint. A ten-heart
                    // convoy already had its own announced flight.
                    if (patch.freed.includes(cell.movedFrom)) {
                        if (!world.head?.paused && !world.head?.seedWindow?.movingHearts) {
                            spores.reinforce(cell.movedFrom, tileId, cell.born, now)
                        }
                        continue
                    }
                    const route = vein(world, neighbours, cell.movedFrom, tileId)
                    if (route.length < 2) continue
                    slide(Infinity)
                    const path = new THREE.CatmullRomCurve3(route.map(id =>
                        new THREE.Vector3().fromArray(positions, (id - 1) * 3)))
                    moving = {tile: tileId, born: cell.born, start: now, path}
                }
                for (const tile of patch.freed) put(tile, now)
                for (const id of resized) {
                    const heart = world.cells.get(id)
                    if (heart?.core === id) organs.resizeHeart(heart)
                }
            } else {
                moving = undefined
                body.clear(world.cells.size)
                organs.clear()
                for (const id of world.cells.keys()) put(id, now)
            }
            if (!shared.motion.value) expire(Infinity)
            marks.geometry = body.cloud.geometry
            const additions = patch?.cells ?? world.cells.values()
            // Include the tips and the off-centre reach of a heart.
            // A full read always shrinks a previously sprawling bound.
            if (!patch) bounds.makeEmpty()
            for (const {tileId} of additions) {
                forward.fromArray(positions, (tileId - 1) * 3)
                if (bounds.isEmpty() || bounds.distanceToPoint(forward) > -spacing * 2) {
                    bounds.union(new THREE.Sphere(forward, spacing * 2))
                }
            }
            if (routes === world.routes) return
            routes = world.routes
            const {xyz, data} = strands(routes, positions, spacing)
            for (let i = 0; i < xyz.length; i += 3) bounds.expandByPoint(forward.fromArray(xyz, i))
            sea.geometry.dispose()
            sea.geometry = new THREE.BufferGeometry()
            sea.geometry.setAttribute("position", new THREE.Float32BufferAttribute(xyz, 3))
            sea.geometry.setAttribute("tissue", new THREE.Float32BufferAttribute(data, 4))
        },
        lookingAt,
        render(renderer: THREE.WebGLRenderer, camera: THREE.Camera, paused: boolean) {
            time.value = seconds()
            motion.value = paused ? 0 : shared.motion.value
            slide(time.value)
            spores.frame(time.value, !!shared.motion.value)
            expire(motion.value ? time.value : Infinity)
            camera.updateMatrixWorld()
            object.visible = lookingAt(camera)
            if (!object.visible) return
            const previous = renderer.getRenderTarget()
            const alpha = renderer.getClearAlpha()
            renderer.getClearColor(clear)
            renderer.getDrawingBufferSize(size)
            // Bound the extra RGBA8 buffer even on a high-DPI desktop.
            ratio.value = Math.min(1, 2200 / Math.max(size.x, size.y))
            const width = Math.max(1, Math.round(size.x * ratio.value))
            const height = Math.max(1, Math.round(size.y * ratio.value))
            target.setSize(width, height)
            pixel.value.set(1 / width, 1 / height)
            scale.value = pixelsPerRadian.value * spacing * ratio.value
            branch.visible = pointSize.value >= 3 * pixelRatio.value
            try {
                renderer.setRenderTarget(target)
                renderer.setClearColor(0, 0)
                renderer.clear(true, false, false)
                renderer.render(field, camera)
            } finally {
                renderer.setRenderTarget(previous)
                renderer.setClearColor(clear, alpha)
            }
        },
        dispose() {
            object.removeFromParent()
            spores.dispose()
            aid.dispose()
            arms.dispose()
            branch.dispose()
            target.dispose()
            marks.material.dispose()
            for (const layer of [body.cloud, organs.cloud, sea, skin]) {
                layer.geometry.dispose()
                layer.material.dispose()
            }
            digits.dispose()
            muscle.dispose()
        },
    }
}
