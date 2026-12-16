import * as THREE from "three"
import {INK} from "../plane/draw.ts"
import {polygon, ring} from "../plane/shapes.ts"
import {ALTITUDE, painted} from "./aircraft.ts"
import {FLAG_HZ, SHIELD_RADIUS, type FlagFrame} from "./types.ts"

const VIOLET = 0xb36bff
const GLINT = 0xf6e6ff
const POP = 0.28

function crest() {
    const shape = () => polygon([[0, 1.36], [-1.29, 0.91], [-1.12, -0.5], [0, -1.52], [1.12, -0.5], [1.29, 0.91]])
    return painted([
        [shape().scale(1.11, 1.11, 1), INK],
        [shape().translate(0, 0, 0.02), GLINT],
        [shape().scale(0.9, 0.9, 1).translate(0, 0, 0.04), 0x5c21aa],
        [polygon([[0, 1.22], [-1.16, 0.82], [-1, -0.45], [0, -1.37]]).translate(0, 0, 0.06), VIOLET],
        [polygon([[0, 1.22], [-1.16, 0.82], [0, -0.12]]).translate(0, 0, 0.08), 0xdbacff],
        [polygon([[0, 1.22], [1.16, 0.82], [0, -0.12]]).translate(0, 0, 0.08), 0x8e40f5],
        [polygon([[0, 0.86], [-0.24, 0.21], [-0.73, 0.07], [-0.24, -0.07],
            [0, -0.82], [0.24, -0.07], [0.73, 0.07], [0.24, 0.21]]).translate(0, 0, 0.1), 0xffffff],
    ])
}

// Keep the centre clear so the team and heading remain readable through the shell.
function barrier() {
    return new THREE.ShaderMaterial({
        transparent: true, depthWrite: false,
        uniforms: {violet: {value: new THREE.Color(VIOLET)}, glint: {value: new THREE.Color(GLINT)}},
        vertexShader: `
            attribute float fade;
            varying float strength;
            varying vec3 eye, facing;
            void main() {
                vec4 p = modelViewMatrix * instanceMatrix * vec4(position, 1.);
                eye = -p.xyz;
                facing = normalMatrix * normal;
                strength = fade;
                gl_Position = projectionMatrix * p;
            }`,
        fragmentShader: `
            uniform vec3 violet, glint;
            varying float strength;
            varying vec3 eye, facing;
            void main() {
                vec3 n = normalize(facing);
                float edge = 1. - smoothstep(.2, .55, dot(n, normalize(eye)));
                float shine = smoothstep(.76, 1., dot(n, vec3(-.6, .8, 0.)));
                gl_FragColor = vec4(mix(violet, glint, shine), (.08 + .88 * edge) * strength);
                #include <colorspace_fragment>
            }`,
    })
}

export class ShieldEffects {
    private readonly paint = new THREE.MeshBasicMaterial({vertexColors: true})
    readonly tokens = new THREE.InstancedMesh(crest(), this.paint, 2)
    readonly beacons = new THREE.InstancedMesh(painted([
        [ring(SHIELD_RADIUS - 0.24, SHIELD_RADIUS + 0.04, 12), INK],
        [ring(SHIELD_RADIUS - 0.18, SHIELD_RADIUS - 0.02, 12).translate(0, 0, 0.02), VIOLET],
    ]), this.paint, 2)
    readonly shells: THREE.InstancedMesh
    readonly shards: THREE.InstancedMesh
    private readonly fade: THREE.InstancedBufferAttribute
    private readonly pilots: {until: number, hit: number, x: number, y: number}[]
    private readonly matrix = new THREE.Matrix4()
    private readonly scale = new THREE.Vector3()

    constructor(scene: THREE.Scene, count: number) {
        this.pilots = Array.from({length: count}, () => ({until: 0, hit: -Infinity, x: 0, y: 0}))
        this.fade = new THREE.InstancedBufferAttribute(new Float32Array(count), 1).setUsage(THREE.DynamicDrawUsage)
        this.shells = new THREE.InstancedMesh(new THREE.SphereGeometry(1.93, 24, 16).setAttribute("fade", this.fade), barrier(), count)
        this.shards = new THREE.InstancedMesh(painted([
            [polygon([[-0.24, 0], [0, -0.49], [0.24, 0], [0, 0.49]]), VIOLET],
            [polygon([[-0.24, 0], [0, -0.49], [0, 0.49]]).translate(0, 0, 0.01), GLINT],
        ]), this.paint, count * 8)
        for (const mesh of [this.tokens, this.beacons, this.shells, this.shards]) {
            mesh.frustumCulled = false
            mesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage)
            mesh.count = 0
            scene.add(mesh)
        }
    }

    update({time, shields, pilots}: FlagFrame) {
        const {tokens, beacons, shells, shards, matrix, scale} = this
        tokens.count = beacons.count = Math.min(shields?.length ?? 0, 2)
        for (let i = 0; shields && i < tokens.count; i++) {
            const {x, y} = shields[i]
            const bob = Math.sin(time * 4 + i * Math.PI)
            beacons.setMatrixAt(i, matrix.makeTranslation(x, y, 0.06))
            tokens.setMatrixAt(i, matrix.makeRotationX(0.61).scale(scale.setScalar(1 + 0.055 * bob))
                .setPosition(x, y, ALTITUDE + 0.16 * bob))
        }
        shells.count = shards.count = 0
        for (let i = 0; i < pilots.length; i++) {
            const p = pilots[i]
            const last = this.pilots[i]
            const until = p.shieldUntil ?? 0
            if (until > 0 && until > time) {
                this.fade.setX(shells.count, THREE.MathUtils.smoothstep(until - time, 0, 0.55))
                shells.setMatrixAt(shells.count++, matrix.makeTranslation(p.x, p.y, ALTITUDE))
            } else if (last.until > time + 1 / FLAG_HZ && time >= 0) {
                // Expiry can appear a tick early in the interpolated frame.
                last.hit = time
                last.x = p.x
                last.y = p.y
            }
            last.until = until
            const t = (time - last.hit) / POP
            if (t < 0 || t >= 1) continue
            const radius = 1.7 + 1.75 * t
            for (let j = 0; j < 8; j++) {
                const angle = j * Math.PI / 4
                shards.setMatrixAt(shards.count++, matrix.makeRotationZ(angle + 4 * t).scale(scale.setScalar(1 - t))
                    .setPosition(last.x + radius * Math.cos(angle), last.y + radius * Math.sin(angle), ALTITUDE + 0.4))
            }
        }
        if (shells.count) this.fade.needsUpdate = true
        if (tokens.count) tokens.instanceMatrix.needsUpdate = beacons.instanceMatrix.needsUpdate = true
        if (shells.count) shells.instanceMatrix.needsUpdate = true
        if (shards.count) shards.instanceMatrix.needsUpdate = true
    }
}
