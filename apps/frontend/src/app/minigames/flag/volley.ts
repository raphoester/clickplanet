import * as THREE from "three"
import {INK} from "../plane/draw.ts"
import {polygon, ring} from "../plane/shapes.ts"
import {ALTITUDE, painted} from "./aircraft.ts"
import {SHIELD_RADIUS, type FlagFrame} from "./types.ts"

const ORANGE = 0xff762f
const HOT = 0xffeda1

function badge() {
    const hex = (r: number) => new THREE.CircleGeometry(r, 6, Math.PI / 2)
    const flare = (side: number) => polygon([
        [0, 0], [-0.18, 1.15], [-0.18, 1.32], [0, 1.5], [0.18, 1.32], [0.18, 1.15],
    ]).scale(1, side ? 0.78 : 1, 1).rotateZ(-side * 0.45).translate(side * 0.25, -0.65, 0.1)
    return painted([
        [hex(1.63), INK],
        [hex(1.49).translate(0, 0, 0.02), 0xc53512],
        [hex(1.4).translate(0, 0.09, 0.04), ORANGE],
        [hex(1.26).translate(0, 0.11, 0.06), HOT],
        [hex(1.18).translate(0, 0.07, 0.08), 0x41172c],
        [flare(-1), ORANGE], [flare(0), 0xffffff], [flare(1), ORANGE],
    ])
}

// Draw a tapered comet behind the authoritative point, with a bright core at its head.
function comet() {
    const streak = (tail: number, r: number) => polygon([
        [-tail, 0], [-r, -r], [0, -r], [r, -0.45 * r], [r, 0.45 * r], [0, r], [-r, r],
    ])
    return painted([
        [streak(2.24, 0.33), INK],
        [streak(2.05, 0.26).translate(0, 0, 0.025), ORANGE],
        [streak(1.27, 0.14).translate(0.03, 0, 0.05), HOT],
        [streak(0.48, 0.09).translate(0.04, 0, 0.075), 0xffffff],
    ])
}

export class VolleyEffects {
    private readonly paint = new THREE.MeshBasicMaterial({vertexColors: true})
    readonly token = new THREE.Mesh(badge(), this.paint)
    readonly beacon = new THREE.Mesh(painted([
        [ring(SHIELD_RADIUS - 0.24, SHIELD_RADIUS + 0.04, 8), INK],
        [ring(SHIELD_RADIUS - 0.18, SHIELD_RADIUS - 0.02, 8).translate(0, 0, 0.02), ORANGE],
    ]), this.paint)
    readonly wings: THREE.InstancedMesh
    readonly streaks: THREE.InstancedMesh
    private readonly matrix = new THREE.Matrix4()
    private readonly scale = new THREE.Vector3()

    constructor(scene: THREE.Scene, count: number) {
        const trail = comet()
        this.wings = new THREE.InstancedMesh(trail, this.paint, count * 2)
        this.streaks = new THREE.InstancedMesh(trail, this.paint, count * 2)
        for (const mesh of [this.wings, this.streaks]) {
            mesh.frustumCulled = false
            mesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage)
            mesh.count = 0
        }
        this.token.visible = this.beacon.visible = false
        scene.add(this.token, this.beacon, this.wings, this.streaks)
    }

    update({time, volley, carrier, pilots, shots}: FlagFrame) {
        const {token, beacon, wings, streaks, matrix, scale} = this
        token.visible = beacon.visible = !!volley
        if (volley) {
            const bob = Math.sin(time * 5.5)
            beacon.position.set(volley.x, volley.y, 0.06)
            token.position.set(volley.x, volley.y, ALTITUDE + 0.16 * bob)
            token.rotation.set(0.61, 0, 0.08 * bob)
            token.scale.setScalar(1 + 0.05 * bob)
        }
        wings.count = streaks.count = 0
        pilots.forEach((p, i) => {
            if (i === carrier || !p.fireUntil || p.fireUntil <= time) return
            const pulse = 0.66 + Math.sin(time * 15) * 0.12
            const size = pulse * THREE.MathUtils.smoothstep(p.fireUntil - time, 0, 0.36)
            for (const side of [-1, 1]) {
                const x = p.x - side * Math.sin(p.heading) * 1.68
                const y = p.y + side * Math.cos(p.heading) * 1.68
                wings.setMatrixAt(wings.count++, matrix.makeRotationZ(p.heading).scale(scale.setScalar(size)).setPosition(x, y, ALTITUDE))
            }
        })
        shots?.forEach(s => {
            if (s.owner === carrier || s.until <= time || streaks.count >= streaks.instanceMatrix.count) return
            streaks.setMatrixAt(streaks.count++, matrix.makeRotationZ(s.heading).setPosition(s.x, s.y, ALTITUDE + 0.27))
        })
        if (wings.count) wings.instanceMatrix.needsUpdate = true
        if (streaks.count) streaks.instanceMatrix.needsUpdate = true
    }
}
