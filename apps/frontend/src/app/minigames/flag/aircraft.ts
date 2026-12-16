import * as THREE from "three"
import {mergeVertices} from "three/addons/utils/BufferGeometryUtils.js"
import {CREAM, GOLD, INK} from "../plane/draw.ts"
import {box, cone, cylinder, dome, merge, polygon, ring} from "../plane/shapes.ts"
import {carriedBy} from "./objectives.ts"
import {objectiveCount, RECOVERY, type FlagFrame, type FlagSetup} from "./types.ts"


export const ALTITUDE = 1.85
const TAU = Math.PI * 2

export function painted(parts: [THREE.BufferGeometry, THREE.ColorRepresentation][]): THREE.BufferGeometry {
    return merge(parts.map(([geometry, paint]) => {
        const g = geometry.index ? geometry.toNonIndexed() : geometry
        g.deleteAttribute("uv")
        const colour = new THREE.Color(paint)
        const colours = new Float32Array(g.getAttribute("position").count * 3)
        for (let k = 0; k < colours.length; k += 3) colour.toArray(colours, k)
        return g.setAttribute("color", new THREE.BufferAttribute(colours, 3))
    }))
}

function airframe() {
    const forward = (g: THREE.BufferGeometry) => g.rotateZ(-Math.PI / 2)
    const paint = merge([
        forward(cylinder(0.208, 0.083, 1.56, 10)).translate(-0.09, 0, 0),
        box(0.62, 2.5, 0.11).translate(0.065, 0, -0.035),
        box(0.31, 0.98, 0.09).translate(-0.77, 0, 0.05),
        box(0.29, 0.082, 0.36).translate(-0.78, 0, 0.24),
    ])
    const detail = painted([
        [forward(cylinder(0.22, 0.22, 0.19, 10)).translate(0.73, 0, 0), 0x26314f],
        [forward(cone(0.13, 0.235, 10)).translate(0.98, 0, 0), CREAM],
        [dome(0.191, 10, 4).rotateX(Math.PI / 2).scale(1.73, 1, 1.15).translate(0.16, 0, 0.141), 0x182548],
        [dome(0.16, 10, 4).rotateX(Math.PI / 2).scale(1.68, 1, 1.18).translate(0.175, 0, 0.187), 0x59bded],
        [box(0.158, 0.044, 0.016).rotateX(0.35).translate(0.144, -0.058, 0.362), 0xe9fdff],
        [box(0.625, 0.066, 0.119).translate(0.065, -1.067, -0.035), CREAM],
        [box(0.625, 0.066, 0.119).translate(0.065, 1.067, -0.035), CREAM],
        [box(0.295, 0.09, 0.08).translate(-0.78, 0, 0.39), CREAM],
    ])
    const bare = new THREE.BufferGeometry()
    const shell = merge([paint.toNonIndexed().deleteAttribute("uv"), detail])
    bare.setAttribute("position", shell.getAttribute("position"))
    const hull = mergeVertices(bare, 1e-4)
    hull.computeVertexNormals()
    const outline = new THREE.MeshBasicMaterial({side: THREE.BackSide, color: INK})
    outline.onBeforeCompile = (shader) => {
        shader.vertexShader = shader.vertexShader.replace("#include <begin_vertex>", "vec3 transformed = position + normal * 0.065;")
    }
    return {paint, detail, hull, outline}
}

function insignia(rects: THREE.Vector4[], atlas: THREE.Texture) {
    const wings = merge([-0.64, 0.64].map((y) => new THREE.PlaneGeometry(0.7, 0.48).rotateZ(-Math.PI / 2).translate(0.065, y, 0.024)))
    const frames = new THREE.InstancedBufferAttribute(new Float32Array(rects.length * 4), 4)
    rects.forEach((rect, i) => frames.setXYZW(i, rect.x, rect.y, rect.z, rect.w))
    wings.setAttribute("frame", frames)
    const material = new THREE.ShaderMaterial({
        uniforms: {atlas: {value: atlas}},
        vertexShader: `
            attribute vec4 frame;
            varying vec2 flag;
            void main() {
                flag = frame.xy + frame.zw * uv;
                gl_Position = projectionMatrix * modelViewMatrix * instanceMatrix * vec4(position, 1.);
            }`,
        fragmentShader: `
            varying vec2 flag;
            uniform sampler2D atlas;
            void main() {
                gl_FragColor = texture2D(atlas, flag);
                #include <colorspace_fragment>
            }`,
    })
    return {wings, material}
}

function playerMarker() {
    const arrow = (size: number) => polygon([[1.38, -0.34 * size], [1.38 + 0.46 * size, 0], [1.38, 0.34 * size]])
    return new THREE.Mesh(painted([
        [ring(1.38, 1.585, 72), INK],
        [arrow(1.24), INK],
        [ring(1.44, 1.525, 72).translate(0, 0, 0.01), 0xffffff],
        [arrow(0.9).translate(0.047, 0, 0.01), 0xffffff],
    ]), new THREE.MeshBasicMaterial({vertexColors: true}))
}

// Leave the heading arrow and the hook clear. The two sides of the nose are armoured.
function shield() {
    const arc = (inner: number, outer: number, from: number, to: number) => merge([-to, from].map(start =>
        new THREE.RingGeometry(inner, outer, 16, 1, start, to - from)))
    return new THREE.Mesh(painted([
        [arc(1.47, 1.77, 0.18, 1.16), INK],
        [arc(1.54, 1.71, 0.22, 1.12).translate(0, 0, 0.02), GOLD],
        [arc(1.65, 1.71, 0.24, 0.85).translate(0, 0, 0.04), CREAM],
    ]), new THREE.MeshBasicMaterial({vertexColors: true}))
}

export function star() {
    return polygon(Array.from({length: 10}, (_, i) => {
        const a = i * Math.PI / 5
        const r = i % 2 ? 0.5 : 1
        return [-Math.sin(a) * r, Math.cos(a) * r]
    }))
}

export class Aircraft {
    private readonly body: THREE.InstancedMesh[]
    private readonly decals: THREE.InstancedMesh
    private readonly ghosts: THREE.InstancedMesh
    private readonly paint: THREE.InstancedMesh
    private readonly colours: THREE.Color[]
    private readonly prop: THREE.InstancedMesh
    private readonly shadow: THREE.InstancedMesh
    private readonly stars: THREE.InstancedMesh
    private readonly marker = playerMarker()
    private readonly hulls: THREE.Mesh[]
    private readonly boost: Boost
    private readonly attitude: {heading?: number, bank: number, prop: number}[]
    private readonly rotation = new THREE.Euler()
    private readonly matrix = new THREE.Matrix4()
    private readonly local = new THREE.Matrix4()
    private readonly scale = new THREE.Vector3()

    constructor(scene: THREE.Scene, setup: FlagSetup, colours: string[], frames: THREE.Vector4[], atlas: THREE.Texture) {
        const count = setup.teamOf.length
        this.attitude = setup.teamOf.map((_, i) => ({bank: 0, prop: i}))
        const batch = (g: THREE.BufferGeometry, material: THREE.Material, size = count) => {
            const mesh = new THREE.InstancedMesh(g, material, size)
            mesh.frustumCulled = false
            mesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage)
            scene.add(mesh)
            return mesh
        }
        const {paint, detail, hull, outline} = airframe()
        const {wings, material} = insignia(setup.teamOf.map((team) => frames[team]), atlas)
        const lit = new THREE.MeshLambertMaterial({vertexColors: true, flatShading: true})
        this.colours = setup.teamOf.map(team => new THREE.Color(colours[team]))
        this.paint = batch(paint, new THREE.MeshLambertMaterial({flatShading: true}))
        this.body = [this.paint, batch(detail, lit), batch(hull, outline)]
        this.decals = batch(wings, material)
        this.ghosts = batch(hull, new THREE.MeshLambertMaterial({transparent: true, opacity: 0.46, flatShading: true}))
        // Allocate both up front so the first recovery never changes the shader variant.
        for (const mesh of [this.paint, this.ghosts]) {
            mesh.instanceColor = new THREE.InstancedBufferAttribute(new Float32Array(count * 3), 3).setUsage(THREE.DynamicDrawUsage)
        }
        this.prop = batch(painted([
            [box(0.04, 0.97, 0.08), INK],
            [box(0.041, 0.105, 0.081).translate(0, 0.442, 0), GOLD],
            [box(0.041, 0.105, 0.081).translate(0, -0.442, 0), GOLD],
        ]), lit)
        this.shadow = batch(polygon([
            [-0.92, 0.5], [-0.62, 0.5], [-0.62, 0.1], [-0.24, 0.15], [-0.24, 1.25], [0.37, 1.25],
            [0.37, 0.2], [0.84, 0.21], [1.08, 0], [0.84, -0.21], [0.37, -0.2], [0.37, -1.25],
            [-0.24, -1.25], [-0.24, -0.15], [-0.62, -0.1], [-0.62, -0.5], [-0.92, -0.5],
        ]), new THREE.MeshBasicMaterial({color: INK, transparent: true, opacity: 0.32, depthWrite: false}))
        this.stars = batch(painted([[star(), INK], [star().scale(0.74, 0.74, 1).translate(0, 0, 0.02), GOLD]]),
            new THREE.MeshBasicMaterial({vertexColors: true}), count * 3)
        this.boost = new Boost(scene, count)
        const armour = shield()
        this.hulls = Array.from({length: objectiveCount(setup)}, () => armour.clone())
        scene.add(this.marker, ...this.hulls)
    }

    update(frame: FlagFrame, follow: number, dt: number) {
        const {time} = frame
        const {matrix, local, scale} = this
        let solid = 0
        this.stars.count = this.ghosts.count = 0
        let held = 0
        this.hulls.forEach(mesh => { mesh.visible = false })
        frame.pilots.forEach((p, i) => {
            const look = this.attitude[i]
            const spin = p.spinUntil > Math.max(0, time)
            const recovering = !spin && p.spinUntil > 0 && p.spinUntil + RECOVERY > time + 1e-9
            const gust = (p.gustUntil ?? 0) > Math.max(0, time)
            const boosted = (p.boosted || gust) && !spin
            const h = p.heading
            const delta = h - (look.heading ?? h)
            const turn = Math.atan2(Math.sin(delta), Math.cos(delta)) / Math.max(dt, 0.001)
            look.heading = h
            look.bank += (THREE.MathUtils.clamp(turn * 0.14, -0.65, 0.65) - look.bank) * (1 - Math.exp(-10 * dt))
            look.prop += dt * (boosted ? 58 : 36)
            const z = ALTITUDE + Math.sin(time * 3.6 + i) * 0.055
            const size = i === follow ? 1.08 : 1
            this.rotation.set(spin ? Math.sin(time * 16) * 0.8 : -look.bank, boosted ? -0.08 : 0, h, "ZYX")
            matrix.makeRotationFromEuler(this.rotation).scale(scale.setScalar(size)).setPosition(p.x, p.y, z)
            // Keep the flag decals legible, with a single translucent hull during
            // recovery. Decals index the atlas by pilot, so they keep their slots.
            this.decals.setMatrixAt(i, matrix)
            if (recovering) {
                this.ghosts.setColorAt(this.ghosts.count, this.colours[i])
                this.ghosts.setMatrixAt(this.ghosts.count++, matrix)
            } else {
                this.paint.setColorAt(solid, this.colours[i])
                for (const mesh of this.body) mesh.setMatrixAt(solid, matrix)
                this.prop.setMatrixAt(solid, local.makeRotationX(look.prop).setPosition(0.852, 0, 0).premultiply(matrix))
                this.shadow.setMatrixAt(solid, local.makeRotationZ(h).scale(scale.set(size, size * Math.cos(look.bank), 1))
                    .setPosition(p.x + 0.3, p.y + 0.27, 0.02))
                solid++
            }
            this.boost.track(i, matrix, time, boosted, gust)
            if (carriedBy(frame, i)) {
                const hull = this.hulls[held++]
                hull.visible = true
                hull.position.set(p.x, p.y, z - 0.1)
                hull.rotation.z = h
            }
            if (i === follow) {
                this.marker.position.set(p.x, p.y, z - 0.16)
                this.marker.rotation.z = h
            }
            if (spin) {
                for (let j = 0; j < 3; j++) {
                    const a = time * 8 + j * TAU / 3
                    local.makeRotationZ(a).scale(scale.setScalar(0.43)).setPosition(p.x + Math.cos(a), p.y + Math.sin(a), z + 0.85)
                    this.stars.setMatrixAt(this.stars.count++, local)
                }
            }
        })
        for (const mesh of this.body) {
            mesh.count = solid
            mesh.instanceMatrix.needsUpdate = true
        }
        this.prop.count = this.shadow.count = solid
        if (solid) this.paint.instanceColor!.needsUpdate = true
        if (this.ghosts.count) this.ghosts.instanceColor!.needsUpdate = true
        this.ghosts.instanceMatrix.needsUpdate = true
        this.decals.instanceMatrix.needsUpdate = true
        this.prop.instanceMatrix.needsUpdate = true
        this.stars.instanceMatrix.needsUpdate = true
        this.shadow.instanceMatrix.needsUpdate = true
        this.boost.finish()
    }
}

const WAKE_SAMPLES = 18
const WAKE_SECONDS = 0.24
type Wake = {at: number, matrix: THREE.Matrix4, gust: boolean}

// Two tapered strips from the banked wings. Keep a little history so they bend through the turn.
class Boost {
    private readonly paths: Wake[][]
    private readonly geometry = new THREE.BufferGeometry()
    private readonly position: THREE.BufferAttribute
    private readonly colour: THREE.BufferAttribute
    private readonly tip = new THREE.Vector3()
    private vertices = 0

    constructor(scene: THREE.Scene, count: number) {
        this.paths = Array.from({length: count}, () => [])
        const capacity = count * WAKE_SAMPLES * 2 * 6
        this.position = new THREE.BufferAttribute(new Float32Array(capacity * 3), 3).setUsage(THREE.DynamicDrawUsage)
        this.colour = new THREE.BufferAttribute(new Float32Array(capacity * 4), 4).setUsage(THREE.DynamicDrawUsage)
        this.geometry.setAttribute("position", this.position)
        this.geometry.setAttribute("color", this.colour)
        const mesh = new THREE.Mesh(this.geometry, new THREE.MeshBasicMaterial({
            vertexColors: true, transparent: true, depthWrite: false, side: THREE.DoubleSide,
        }))
        mesh.material.forceSinglePass = true
        mesh.frustumCulled = false
        scene.add(mesh)
    }

    track(i: number, matrix: THREE.Matrix4, now: number, on: boolean, gust: boolean) {
        const path = this.paths[i]
        if (path.length && now < path[path.length - 1].at) path.length = 0
        let expired: Wake | undefined
        while (path.length && now - path[0].at > WAKE_SECONDS) expired = path.shift()
        if (on && (!path.length || now > path[path.length - 1].at)) {
            if (path.length >= WAKE_SAMPLES) expired = path.shift()
            const sample = expired ?? {at: now, matrix: new THREE.Matrix4(), gust}
            sample.at = now
            sample.gust = gust
            sample.matrix.copy(matrix)
            path.push(sample)
        }
        for (const side of [-1, 1]) {
            for (let k = 1; k < path.length; k++) {
                const prev = path[k - 1], next = path[k]
                if (next.at - prev.at > 0.07) continue
                this.edge(prev, side, -1, now)
                this.edge(next, side, -1, now)
                this.edge(next, side, 1, now)
                this.edge(next, side, 1, now)
                this.edge(prev, side, 1, now)
                this.edge(prev, side, -1, now)
            }
        }
    }

    private edge(sample: Wake, side: number, edge: number, now: number) {
        const k = 1 - (now - sample.at) / WAKE_SECONDS
        const width = sample.gust ? 0.17 : 0.105
        const v = this.tip.set(-0.22, side * 0.95 + edge * k * width, -0.05).applyMatrix4(sample.matrix)
        this.position.setXYZ(this.vertices, v.x, v.y, v.z)
        if (sample.gust) this.colour.setXYZW(this.vertices++, k ** 7, 0.95, 1, k)
        else this.colour.setXYZW(this.vertices++, 1, 0.33 + 0.67 * k, k ** 5, k)
    }

    finish() {
        this.geometry.setDrawRange(0, this.vertices)
        if (!this.vertices) return
        for (const attr of [this.position, this.colour]) {
            attr.clearUpdateRanges()
            attr.addUpdateRange(0, this.vertices * attr.itemSize)
            attr.needsUpdate = true
        }
        this.vertices = 0
    }
}
