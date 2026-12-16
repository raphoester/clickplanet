import * as THREE from "three"
import {INK} from "../plane/draw.ts"
import {merge, polygon, ring} from "../plane/shapes.ts"
import {ALTITUDE, painted} from "./aircraft.ts"
import {SHIELD_RADIUS, type FlagFrame} from "./types.ts"

const ORANGE = 0xff762f
const HOT = 0xffeda1

function badge() {
    const hex = (r: number) => new THREE.CircleGeometry(r, 6, Math.PI / 2)
    // The wing flashes extend past the rim so they stay distinct on a phone.
    const jet = (side: [number, number][]) => polygon([
        ...side, ...side.slice().reverse().map(([x, y]): [number, number] => [-x, y]),
    ])
    const pod = (x: number) => {
        const flash = (size: number, z: number) => polygon([
            [0, 1.15], [0.26, 0.41], [0.96, 0.62], [0.55, 0], [1, -0.5], [0.3, -0.38],
            [0, -0.86], [-0.3, -0.38], [-1, -0.5], [-0.55, 0], [-0.96, 0.62], [-0.26, 0.41],
        ]).scale(size, size, 1).translate(x, 1.02, z)
        return painted([
            [new THREE.PlaneGeometry(0.53, 1.13).translate(x, 0.28, 0.1), INK],
            [new THREE.PlaneGeometry(0.27, 0.91).translate(x, 0.29, 0.12), HOT],
            [flash(0.61, 0.14), INK],
            [flash(0.4, 0.16), 0xffffe0],
        ])
    }
    const plate = painted([
        [hex(1.63), INK],
        [hex(1.49).translate(0, 0, 0.02), 0xc53512],
        [hex(1.4).translate(0, 0.09, 0.04), ORANGE],
        [jet([[0.12, 0.73], [0.32, 0.39], [0.37, 0.03], [1.32, -0.16], [1.32, -0.65],
            [0.29, -0.52], [0.23, -0.79], [0.62, -1.02], [0.62, -1.35], [0.1, -1.26],
        ]).translate(0, 0, 0.06), INK],
        [jet([[0.035, 0.57], [0.2, 0.31], [0.24, -0.08], [1.17, -0.28], [1.17, -0.49],
            [0.17, -0.37], [0.1, -0.87], [0.46, -1.09], [0.46, -1.18], [0.06, -1.1],
        ]).translate(0, 0, 0.08), 0xffffff],
        [new THREE.CircleGeometry(0.145, 12).scale(1, 1.7, 1).translate(0, 0.03, 0.1), INK],
        [new THREE.CircleGeometry(0.09, 12).scale(1, 1.6, 1).translate(0, 0.075, 0.12), 0x47f2ff],
    ])
    return merge([plate, pod(-0.82), pod(0.82)])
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
