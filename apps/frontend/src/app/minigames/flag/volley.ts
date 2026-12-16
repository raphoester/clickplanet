import * as THREE from "three"
import {INK} from "../plane/draw.ts"
import {polygon, ring} from "../plane/shapes.ts"
import {ALTITUDE, painted} from "./aircraft.ts"
import {SHIELD_RADIUS, type FlagFrame} from "./types.ts"

const ORANGE = 0xff762f
const HOT = 0xffeda1

function badge() {
    const hex = (r: number) => new THREE.CircleGeometry(r, 6, Math.PI / 2)
    // A toy ray blaster with a bubble on the side. The star spills out over the rim.
    const flash = (size: number, z: number) => polygon([
        [0, 1], [0.24, 0.34], [0.93, 0.56], [0.45, 0], [1, -0.54], [0.2, -0.37],
        [-0.04, -1], [-0.24, -0.29], [-0.82, 0], [-0.24, 0.25], [-0.63, 0.76], [-0.14, 0.5],
    ]).scale(size, size, 1).translate(1.17, 0.46, z)
    return painted([
        [hex(1.63), INK],
        [hex(1.49).translate(0, 0, 0.02), 0xc53512],
        [hex(1.4).translate(0, 0.09, 0.04), ORANGE],
        [polygon([[-1.12, 0.34], [-0.87, 0.69], [-0.52, 0.69], [-0.41, 0.9], [0, 0.9], [0.09, 0.72],
            [0.41, 0.72], [0.45, 0.83], [0.82, 0.83], [0.82, 0.05], [0.46, 0.05], [0.42, 0.15],
            [0.12, 0.15], [-0.14, -0.13], [-0.38, -1.04], [-1, -0.95], [-0.76, -0.16], [-1.12, -0.05],
        ]).translate(0, 0, 0.06), INK],
        [polygon([[-0.98, 0.29], [-0.8, 0.56], [0.36, 0.56], [0.36, 0.29], [0.06, 0.29],
            [-0.22, 0], [-0.69, -0.02], [-0.98, 0.06]]).translate(0, 0, 0.08), 0xffffff],
        [polygon([[-0.61, -0.17], [-0.29, -0.17], [-0.47, -0.88], [-0.82, -0.82]]).translate(0, 0, 0.08), HOT],
        [polygon([[0.55, 0.7], [0.7, 0.7], [0.7, 0.19], [0.55, 0.19]]).translate(0, 0, 0.08), HOT],
        [new THREE.CircleGeometry(0.21, 12).translate(-0.49, 0.26, 0.1), INK],
        [new THREE.CircleGeometry(0.12, 12).translate(-0.49, 0.26, 0.12), ORANGE],
        [flash(0.74, 0.14), INK], [flash(0.51, 0.16), 0xffffe0],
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

    update({time, volley, pilots, shots}: FlagFrame) {
        const {token, beacon, wings, streaks, matrix, scale} = this
        token.visible = beacon.visible = !!volley
        if (volley) {
            const bob = Math.sin(time * 5.5)
            beacon.position.set(volley.x, volley.y, 0.06)
            token.position.set(volley.x, volley.y, ALTITUDE + 0.16 * bob)
            token.rotation.set(0.61, 0, 0.17 + 0.06 * bob)
            token.scale.setScalar(1 + 0.05 * bob)
        }
        wings.count = streaks.count = 0
        for (const p of pilots) {
            if (!p.fireUntil || p.fireUntil <= time) continue
            const pulse = 0.66 + Math.sin(time * 15) * 0.12
            const size = pulse * THREE.MathUtils.smoothstep(p.fireUntil - time, 0, 0.36)
            for (let side = -1; side <= 1; side += 2) {
                const x = p.x - side * Math.sin(p.heading) * 1.68
                const y = p.y + side * Math.cos(p.heading) * 1.68
                wings.setMatrixAt(wings.count++, matrix.makeRotationZ(p.heading).scale(scale.setScalar(size)).setPosition(x, y, ALTITUDE))
            }
        }
        for (let i = 0; shots && i < shots.length; i++) {
            const s = shots[i]
            if (s.until <= time || streaks.count >= streaks.instanceMatrix.count) continue
            streaks.setMatrixAt(streaks.count++, matrix.makeRotationZ(s.heading).setPosition(s.x, s.y, ALTITUDE + 0.27))
        }
        if (wings.count) wings.instanceMatrix.needsUpdate = true
        if (streaks.count) streaks.instanceMatrix.needsUpdate = true
    }
}
