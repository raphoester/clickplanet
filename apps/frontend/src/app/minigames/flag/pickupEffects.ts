import * as THREE from "three"
import {ALTITUDE} from "./aircraft.ts"
import {FLAG_HZ, type FlagFrame, type FlagPilot, type Point} from "./types.ts"

const COLOUR = {gust: new THREE.Color(0x30f7ea), fire: new THREE.Color(0xff762f), shield: new THREE.Color(0xb36bff)}
const PULL = 0.12
const DURATION = 0.57
const SPARKS = 10

// An interpolated white core and soft coloured edges. Both batches share this shader.
function light() {
    return new THREE.ShaderMaterial({
        transparent: true, depthWrite: false,
        vertexShader: `
            attribute vec2 glint;
            attribute vec4 tint;
            varying vec4 glow;
            void main() {
                glow = vec4(mix(tint.rgb, vec3(1.), glint.x), tint.a * glint.y);
                gl_Position = projectionMatrix * modelViewMatrix * instanceMatrix * vec4(position, 1.);
            }`,
        fragmentShader: `
            varying vec4 glow;
            void main() {
                gl_FragColor = glow;
                #include <colorspace_fragment>
            }`,
    })
}

function wave() {
    const segments = 48
    const geometry = new THREE.RingGeometry(0.81, 1.13, segments, 4)
    const glint = new THREE.BufferAttribute(new Float32Array(geometry.getAttribute("position").count * 2), 2)
    const bands = [[0, 0], [0, 0.85], [0.83, 1], [0, 0.72], [0, 0]]
    for (let i = 0; i < glint.count; i++) {
        const [white, opacity] = bands[Math.floor(i / (segments + 1))]
        glint.setXY(i, white, opacity)
    }
    return geometry.setAttribute("glint", glint)
}

function spark() {
    const geometry = new THREE.CircleGeometry(1, 8)
    const position = geometry.getAttribute("position")
    const glint = new THREE.BufferAttribute(new Float32Array(position.count * 2), 2)
    glint.setXY(0, 1, 1)
    for (let i = 1; i < position.count; i++) {
        if (!(i % 2)) position.setXY(i, position.getX(i) * 0.36, position.getY(i) * 0.36)
        glint.setXY(i, 0, 0.82)
    }
    return geometry.setAttribute("glint", glint)
}

class Flashes extends THREE.InstancedMesh {
    private readonly tint: THREE.InstancedBufferAttribute

    constructor(shape: THREE.BufferGeometry, material: THREE.ShaderMaterial, capacity: number) {
        super(shape, material, capacity)
        this.tint = new THREE.InstancedBufferAttribute(new Float32Array(capacity * 4), 4).setUsage(THREE.DynamicDrawUsage)
        this.geometry.setAttribute("tint", this.tint)
        this.instanceMatrix.setUsage(THREE.DynamicDrawUsage)
        this.frustumCulled = false
        this.count = 0
    }

    emit(matrix: THREE.Matrix4, colour: THREE.Color, opacity: number) {
        this.tint.setXYZW(this.count, colour.r, colour.g, colour.b, opacity)
        this.setMatrixAt(this.count++, matrix)
    }

    finish() {
        if (!this.count) return
        this.instanceMatrix.needsUpdate = this.tint.needsUpdate = true
    }
}

type Flash = Point & {tick: number, age: number, fromX: number, fromY: number, colour: THREE.Color}

export class PickupEffects {
    readonly rings: Flashes
    readonly sparks: Flashes
    private readonly flashes: Flash[]
    private readonly matrix = new THREE.Matrix4()
    private readonly scale = new THREE.Vector3()
    private gust?: Point
    private volley?: Point
    private shields?: Point[]
    private previousTime = Infinity

    constructor(scene: THREE.Scene, count: number) {
        const material = light()
        this.rings = new Flashes(wave(), material, count)
        this.sparks = new Flashes(spark(), material, count * SPARKS)
        this.flashes = Array.from({length: count}, () => ({
            tick: 0, age: Infinity, colour: COLOUR.gust, x: 0, y: 0, fromX: 0, fromY: 0,
        }))
        scene.add(this.rings, this.sparks)
    }

    update({time, pilots, gust, volley, shields}: FlagFrame, follow: number, dt: number) {
        this.rings.count = this.sparks.count = 0
        for (let i = 0; i < pilots.length; i++) {
            const p = pilots[i], flash = this.flashes[i]
            const {pickupTick: tick = 0, pickupKind: kind} = p
            // The first snapshot on join is a baseline. A pickup can refresh
            // a bonus that's already live, so key the pulse on the collection tick.
            if (time < this.previousTime) {
                flash.tick = tick
                flash.age = Infinity
                continue
            }
            flash.age += Math.max(dt, time - this.previousTime)
            if (tick > flash.tick && kind) {
                flash.tick = tick
                if (time - tick / FLAG_HZ < DURATION) {
                    flash.age = 0
                    flash.colour = COLOUR[kind]
                    const source = this.source(p, kind)
                    flash.fromX = source?.x ?? p.x
                    flash.fromY = source?.y ?? p.y
                }
            }
            if (flash.age < DURATION) this.draw(flash, p, i === follow, dt)
        }
        this.gust = gust
        this.volley = volley
        this.shields = shields
        this.previousTime = time
        this.rings.finish()
        this.sparks.finish()
    }

    // Pull in the drop from the previous draw. If the stream skipped its
    // appearance, start at the pilot rather than a different item across the map.
    private source(p: FlagPilot, kind: keyof typeof COLOUR) {
        let drop = kind === "gust" ? this.gust : kind === "fire" ? this.volley : undefined
        if (kind === "shield" && this.shields) {
            for (const q of this.shields) {
                if (!drop || Math.hypot(p.x - q.x, p.y - q.y) < Math.hypot(p.x - drop.x, p.y - drop.y)) drop = q
            }
        }
        return drop && Math.hypot(p.x - drop.x, p.y - drop.y) < 4 ? drop : undefined
    }

    private draw(f: Flash, p: FlagPilot, local: boolean, dt: number) {
        const {matrix, scale} = this
        const pull = 1 - THREE.MathUtils.smoothstep(f.age, 0, PULL)
        const out = 1 - Math.min(1, (DURATION - f.age) / (DURATION - PULL)) ** 2
        const opacity = (local ? 1 : 0.72) * (1 - THREE.MathUtils.smoothstep(f.age, 0.17, DURATION))
        // Follow the plane through the flash, then let the wave fall behind.
        const follow = f.age < 0.24 ? 1 : 1 - Math.exp(-5 * dt)
        f.x += (p.x + (f.fromX - p.x) * pull - f.x) * follow
        f.y += (p.y + (f.fromY - p.y) * pull - f.y) * follow
        const radius = 0.65 + 1.47 * pull + (local ? 3.3 : 2.2) * out
        this.rings.emit(matrix.makeScale(radius, radius, 1).setPosition(f.x, f.y, ALTITUDE - 0.24), f.colour, opacity)
        const count = local ? SPARKS : SPARKS / 2
        for (let j = 0; j < count; j++) {
            const a = j * 2 * Math.PI / count + f.tick + 1.75 * f.age
            const d = radius + 0.46 + out * (j % 3) * 0.45
            const length = (local ? 0.55 : 0.4) * (j % 2 ? 0.74 : 1) * (1 - 0.6 * out)
            matrix.makeRotationZ(a).scale(scale.set(length, length * 0.62, 1))
                .setPosition(f.x + d * Math.cos(a), f.y + d * Math.sin(a), ALTITUDE + 0.39)
            this.sparks.emit(matrix, f.colour, opacity)
        }
    }
}
