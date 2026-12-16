import * as THREE from "three"
import {CREAM, GOLD, INK} from "../plane/draw.ts"
import {box, cylinder, octahedron, polygon, ring} from "../plane/shapes.ts"
import {ALTITUDE, painted, star} from "./aircraft.ts"
import {bandsOf} from "./weave.ts"
import type {FlagFrame, FlagSetup, Point} from "./types.ts"


const ROWS = 1536
const SEGMENTS = 8
const STRIDE = SEGMENTS + 1
const SCRAPS = 320

// Lay out the cloth in flight order. The last row is the interpolated hook, which can still be
// between ticks. Distance runs back from it in tiles, so a flag never stretches as the tail grows.
export class RibbonPath {
    readonly geometry = new THREE.BufferGeometry()
    readonly position = new THREE.BufferAttribute(new Float32Array(ROWS * STRIDE * 3), 3).setUsage(THREE.DynamicDrawUsage)
    private readonly points = Array.from({length: ROWS}, () => new THREE.Vector2())
    private readonly incoming = new THREE.Vector2()
    private readonly outgoing = new THREE.Vector2()
    private readonly tangent = new THREE.Vector2()
    rows = 0

    constructor() {
        const across = new Float32Array(ROWS * STRIDE)
        const indices = new Uint16Array((ROWS - 1) * SEGMENTS * 6)
        for (let i = 0; i < ROWS; i++) {
            for (let j = 0; j <= SEGMENTS; j++) {
                const k = i * STRIDE + j
                across[k] = (2 * j / SEGMENTS) - 1
                if (i + 1 < ROWS && j < SEGMENTS) {
                    indices.set([k, k + 1, k + STRIDE, k + STRIDE, k + 1, k + STRIDE + 1], (i * SEGMENTS + j) * 6)
                }
            }
        }
        this.geometry.setAttribute("position", this.position)
        this.geometry.setAttribute("across", new THREE.BufferAttribute(across, 1))
        this.geometry.setIndex(new THREE.BufferAttribute(indices, 1))
        this.geometry.setDrawRange(0, 0)
    }

    update(trail: Point[], hook: Point, halfWidth: number): number {
        const {points, incoming, outgoing, tangent} = this
        this.rows = 0
        for (let i = Math.max(0, trail.length - ROWS); i < trail.length; i++) {
            const p = i === trail.length - 1 ? hook : trail[i]
            const at = points[this.rows].set(p.x, p.y)
            if (!this.rows || at.distanceToSquared(points[this.rows - 1]) > 1e-7) this.rows++
        }
        this.geometry.setDrawRange(0, Math.max(0, this.rows - 1) * SEGMENTS * 6)
        if (this.rows < 2) return 0
        let distance = 0
        for (let i = this.rows - 1; i >= 0; i--) {
            const p = points[i]
            incoming.subVectors(p, points[Math.max(0, i - 1)])
            outgoing.subVectors(points[Math.min(this.rows - 1, i + 1)], p)
            const a = incoming.length(), b = outgoing.length()
            distance += b
            incoming.normalize()
            outgoing.normalize()
            tangent.addVectors(incoming, outgoing)
            if (tangent.lengthSq() < 0.01) tangent.copy(outgoing)
            tangent.normalize()

            // Fold only the inside hem when the radius is smaller than the cloth. Never extend
            // a miter past the playable width, even on a wall bounce or an exact reversal.
            const turn = incoming.cross(outgoing)
            const bend = incoming.distanceTo(outgoing)
            const inside = a && b && bend > 0.001 ? Math.min(halfWidth, 0.9 * (a + b) / (2 * bend)) : halfWidth
            for (let j = 0; j <= SEGMENTS; j++) {
                const side = 2 * j / SEGMENTS - 1
                const w = side * (side * turn < 0 ? inside : halfWidth)
                this.position.setXYZ(i * STRIDE + j, p.x + tangent.y * w, p.y - tangent.x * w, distance)
            }
        }
        this.position.clearUpdateRanges()
        this.position.addUpdateRange(0, this.rows * STRIDE * 3)
        this.position.needsUpdate = true
        return distance
    }
}

const clothVertex = /* glsl */ `
    attribute float across;
    uniform float clock;
    varying vec2 weave;
    varying float fold, billow;
    void main() {
        float s = position.z;
        weave = vec2(s, across);
        float phase = s * 1.83 - clock * 5.3 + across * 0.83;
        float lift = smoothstep(0., 1.8, s);
        float ripple = s * 3.17 - clock * 7. + across * 2.4;
        fold = cos(phase) * lift;
        billow = cos(ripple) * lift;
        float height = 1.11 + 0.43 * exp(-0.74 * s) + lift * (
            0.145 * sin(phase) + 0.05 * sin(ripple) + 0.065 * (1. - across * across));
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position.xy, height, 1.);
    }
`

const clothFragment = /* glsl */ `
    uniform sampler2D atlas;
    uniform vec4 region;
    uniform float clock, span, run, halfWidth, hem;
    uniform bool stripes, vertical;
    varying vec2 weave;
    varying float fold, billow;
    void main() {
        float s = weave.x;
        float v = clamp(0.5 + 0.5 * weave.y * halfWidth / (halfWidth - hem), 0., 1.);
        // The hook is at s = 0. Read from the tail towards the aircraft.
        vec2 uv = vec2(1. - fract(s / span), 1. - v);
        if (stripes) uv = vertical ? vec2(v, 0.5) : vec2(0.5, 1. - v);
        vec4 texel = texture2D(atlas, region.xy + uv * region.zw);
        vec3 cloth = mix(vec3(1.), texel.rgb, texel.a);
        float shine = pow(max(0., fold * 0.7 + billow * 0.3), 4.);
        cloth = cloth * (0.88 + 0.19 * fold + 0.12 * billow) + vec3(0.135 * shine);

        // Raised piping: dark outside edge, warm bevel, a tight highlight running to the fly.
        float edge = min((1. - abs(weave.y)) * halfWidth, min(s, run - s));
        float pixel = max(0.002, fwidth(edge));
        float flash = pow(max(0., cos(s * 2.75 - clock * 6. + weave.y)), 12.);
        float ridge = smoothstep(hem * 0.4, hem * 0.82, edge);
        vec3 gold = mix(vec3(0.89, 0.3, 0.012), vec3(1., 0.76, 0.094), ridge);
        gold = mix(gold, vec3(1., 1., 0.75), flash * 0.92);
        vec3 ink = vec3(0.006, 0.004, 0.021);
        vec3 c = mix(ink, gold, smoothstep(0.046, 0.046 + pixel, edge));
        c = mix(c, cloth, smoothstep(hem, hem + pixel, edge));
        gl_FragColor = vec4(c, 1.);
        #include <colorspace_fragment>
    }
`

function pickup() {
    // A solid gold pennant with a star in its face, floating above the claim ring.
    const flag = (scale: number) => polygon([
        [-0.65, 0.78], [0.19, 0.64], [1.01, 0.79], [0.76, 0.22], [1.03, -0.29],
        [0.23, -0.41], [-0.65, -0.3],
    ]).scale(scale, scale, 1)
    const shape = painted([
        [cylinder(0.105, 0.105, 1.94, 8).translate(-0.66, -0.1, 0), INK],
        [cylinder(0.061, 0.061, 1.85, 8).translate(-0.66, -0.1, 0.076), CREAM],
        [octahedron(0.165).translate(-0.66, 0.94, 0.07), GOLD],
        [flag(1.11), INK],
        [flag(1).translate(0, -0.018, 0.025), 0xf39014],
        [flag(1).scale(1, 0.9, 1).translate(0, 0.069, 0.05), GOLD],
        [polygon([[-0.56, 0.66], [0.19, 0.55], [0.75, 0.65], [0.19, 0.46], [-0.56, 0.56]]).translate(0, 0, 0.07), CREAM],
        [star().scale(0.38, 0.38, 1).translate(0.1, 0.15, 0.09), 0xa95310],
        [star().scale(0.31, 0.31, 1).translate(0.1, 0.18, 0.1), CREAM],
    ])
    return new THREE.Mesh(shape, new THREE.MeshBasicMaterial({vertexColors: true, side: THREE.DoubleSide}))
}

function clasp() {
    return new THREE.Mesh(painted([
        [cylinder(0.427, 0.427, 0.15, 24).rotateX(Math.PI / 2), INK],
        [ring(0.215, 0.355, 32).translate(0, 0, 0.09), GOLD],
        [ring(0.3, 0.355, 32).translate(0, 0, 0.1), 0xffef9a],
        [star().scale(0.176, 0.176, 1).translate(0, 0, 0.11), CREAM],
    ]), new THREE.MeshBasicMaterial({vertexColors: true}))
}

export class Ribbon {
    private readonly path = new RibbonPath()
    private readonly cloth: THREE.ShaderMaterial
    private readonly aspects: number[]
    private readonly pennant = pickup()
    private readonly hook = clasp()
    private readonly tether = new THREE.Mesh(box(1, 0.088, 0.09), new THREE.MeshLambertMaterial({color: GOLD}))
    private readonly halo = new THREE.Mesh(ring(0.56, 0.68, 64), new THREE.MeshBasicMaterial({color: GOLD}))
    private readonly scraps: Scraps
    private previous = -1

    constructor(
        scene: THREE.Scene,
        private readonly setup: FlagSetup,
        colours: string[],
        private readonly frames: THREE.Vector4[],
        atlas: THREE.Texture,
    ) {
        this.scraps = new Scraps(scene, colours)
        const {width, height} = atlas.image as HTMLCanvasElement
        this.aspects = frames.map((r) => (r.z * width + 1) / (r.w * height + 1))
        this.cloth = new THREE.ShaderMaterial({
            uniforms: {
                clock: {value: 0}, atlas: {value: atlas}, region: {value: new THREE.Vector4()},
                halfWidth: {value: 1}, span: {value: 1}, run: {value: 0}, hem: {value: 0},
                stripes: {value: false}, vertical: {value: false},
            },
            vertexShader: clothVertex,
            fragmentShader: clothFragment,
            // At crossings the newest strip owns the surface, even in a trough of the wave.
            side: THREE.DoubleSide, depthFunc: THREE.AlwaysDepth,
        })
        const cloth = new THREE.Mesh(this.path.geometry, this.cloth)
        cloth.renderOrder = -1
        cloth.frustumCulled = false
        const shade = new THREE.Mesh(this.path.geometry, new THREE.ShaderMaterial({
            vertexShader: `
                void main() {
                    gl_Position = projectionMatrix * modelViewMatrix * vec4(position.xy + vec2(0.23, 0.19), 0.035, 1.);
                }`,
            fragmentShader: `void main() { gl_FragColor = vec4(0.04, 0.05, 0.15, 0.25); }`,
            side: THREE.DoubleSide, transparent: true, depthFunc: THREE.LessDepth, forceSinglePass: true,
        }))
        shade.frustumCulled = false
        this.halo.rotation.z = Math.PI / 2
        scene.add(cloth, shade, this.pennant, this.halo, this.hook, this.tether)
    }

    update(frame: FlagFrame, dt: number) {
        const {time, hook, carrier, halfWidth} = frame
        const held = carrier >= 0
        if (this.previous !== carrier && this.previous >= 0) this.scraps.tear(this.path, this.setup.teamOf[this.previous])
        this.previous = carrier
        this.scraps.update(dt)
        this.hook.visible = this.tether.visible = held
        this.pennant.visible = !held
        const grace = Math.max(0, frame.safeUntil - time)
        this.halo.visible = !held || grace > 0
        if (!held) {
            this.path.geometry.setDrawRange(0, 0)
            this.pennant.position.set(hook.x, hook.y, ALTITUDE + 0.14 * Math.sin(time * 4))
            this.pennant.rotation.set(0.63, 0.2 * Math.sin(time * 3), -0.12)
            this.halo.position.set(hook.x, hook.y, 0.06)
            this.halo.scale.setScalar(this.setup.rules.reach / 0.68 + 0.12 * Math.sin(time * 5))
            this.halo.geometry.setDrawRange(0, 64 * 6)
            return
        }

        const p = frame.pilots[carrier]
        this.tether.position.set((p.x + hook.x) / 2, (p.y + hook.y) / 2, ALTITUDE - 0.13)
        this.tether.rotation.z = Math.atan2(p.y - hook.y, p.x - hook.x)
        this.tether.scale.x = Math.hypot(p.x - hook.x, p.y - hook.y)
        this.hook.position.set(hook.x, hook.y, ALTITUDE - 0.1)
        this.halo.position.set(hook.x, hook.y, ALTITUDE + 0.02)
        this.halo.scale.setScalar(1)
        const remaining = grace > 0 ? Math.min(1, grace / this.setup.rules.grace) : 0
        this.halo.geometry.setDrawRange(0, Math.ceil(64 * remaining) * 6)

        const distance = this.path.update(frame.trail, hook, halfWidth)
        if (!distance) return
        const team = this.setup.teamOf[carrier]
        const uniforms = this.cloth.uniforms
        uniforms.run.value = distance
        uniforms.region.value = this.frames[team]
        uniforms.clock.value = time
        uniforms.halfWidth.value = halfWidth
        // Measure the visible fabric between the two hems. A partial repeat
        // is clipped at the tip, even on the first few ticks of possession.
        const hem = THREE.MathUtils.clamp(0.137 * halfWidth, 0.152, 0.2)
        const bands = bandsOf(this.setup.teams[team])
        uniforms.hem.value = hem
        uniforms.span.value = 2 * (halfWidth - hem) * this.aspects[team]
        uniforms.stripes.value = !!bands
        uniforms.vertical.value = bands === "vertical"
    }
}

type Scrap = {position: THREE.Vector3, velocity: THREE.Vector3, angle: number, size: number, life: number}

class Scraps {
    private readonly pieces: Scrap[] = []
    private readonly mesh = new THREE.InstancedMesh(box(1, 0.62, 0.075), new THREE.MeshLambertMaterial(), SCRAPS)
    private readonly colours: THREE.Color[]
    private readonly matrix = new THREE.Matrix4()
    private readonly rotation = new THREE.Euler()
    private readonly scale = new THREE.Vector3()

    constructor(scene: THREE.Scene, colours: string[]) {
        this.mesh.frustumCulled = false
        this.mesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage)
        this.mesh.count = 0
        this.colours = colours.map((c) => new THREE.Color(c))
        scene.add(this.mesh)
    }

    // Sample the previous mesh before it is overwritten. A burst at the clasp, then fabric
    // and pieces of the gold hem everywhere along the old path, including off camera.
    tear(path: RibbonPath, team: number) {
        if (path.rows < 2) return
        this.pieces.length = 0
        const gold = new THREE.Color(GOLD), white = new THREE.Color(CREAM)
        const n = Math.min(SCRAPS, 56 + 2 * path.rows)
        for (let i = 0; i < n; i++) {
            const row = i < 56 ? path.rows - 1 : Math.floor((i - 56) * path.rows / (n - 56))
            const j = Math.floor(Math.random() * STRIDE)
            const at = row * STRIDE + j
            const angle = Math.random() * Math.PI * 2
            const speed = (0.25 + Math.random()) * (i < 56 ? 7 : 3.2)
            this.pieces.push({
                position: new THREE.Vector3(path.position.getX(at), path.position.getY(at), 1.3),
                velocity: new THREE.Vector3(Math.cos(angle) * speed, Math.sin(angle) * speed, 1 + Math.random() * 6),
                size: 0.17 + Math.random() * 0.33, angle, life: 0.55 + Math.random() * 0.48,
            })
            this.mesh.setColorAt(i, j === 0 || j === SEGMENTS ? gold : i % 4 ? this.colours[team] : white)
        }
        if (this.mesh.instanceColor) this.mesh.instanceColor.needsUpdate = true
    }

    update(dt: number) {
        if (!this.pieces.length) return
        let live = false
        this.pieces.forEach((s, i) => {
            s.life -= dt
            s.angle += dt * 12
            s.velocity.z -= dt * 17
            s.position.addScaledVector(s.velocity, dt)
            s.position.z = Math.max(s.position.z, 0.12)
            this.rotation.set(s.angle, s.angle * 1.33, s.angle * 0.52)
            this.scale.setScalar(s.size * THREE.MathUtils.clamp(s.life / 0.28, 0, 1))
            this.mesh.setMatrixAt(i, this.matrix.makeRotationFromEuler(this.rotation).scale(this.scale).setPosition(s.position))
            if (s.life > 0) live = true
        })
        if (!live) this.pieces.length = 0
        this.mesh.count = this.pieces.length
        this.mesh.instanceMatrix.needsUpdate = true
    }
}
