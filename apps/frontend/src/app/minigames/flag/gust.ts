import * as THREE from "three"
import {INK} from "../plane/draw.ts"
import {polygon, ring} from "../plane/shapes.ts"
import {ALTITUDE, painted} from "./aircraft.ts"
import {GUST_RADIUS, type FlagFrame} from "./types.ts"

const CYAN = 0x30f7ea

// Keep the bolt facing the camera. Its footprint on the ground is the actual grab radius.
function lightning() {
    const bolt = (x: number, y: number, tip: number) => polygon([
        [tip, tip * 1.8], [-x, -y], [0.04 - y, -y],
        [-tip, -tip * 1.8], [x, y], [y - 0.04, y],
    ])
    return painted([
        [new THREE.CircleGeometry(1.43, 36), INK],
        [new THREE.CircleGeometry(1.31, 36).translate(0, 0, 0.02), 0x087290],
        [new THREE.CircleGeometry(1.23, 36).translate(0, 0.075, 0.04), CYAN],
        [new THREE.RingGeometry(1.09, 1.2, 20, 1, 1.35, 1.1).translate(0, 0.075, 0.06), 0xffffff],
        [bolt(0.97, 0.24, 0.6).translate(0, 0, 0.08), INK],
        [bolt(0.65, 0.11, 0.4).translate(0, 0, 0.1), 0xffffff],
    ])
}

export class Gust {
    private readonly paint = new THREE.MeshBasicMaterial({vertexColors: true})
    readonly bolt = new THREE.Mesh(lightning(), this.paint)
    readonly beacon = new THREE.Mesh(painted([
        [ring(GUST_RADIUS - 0.23, GUST_RADIUS + 0.03, 48), INK],
        [ring(GUST_RADIUS - 0.17, GUST_RADIUS - 0.03, 48).translate(0, 0, 0.02), CYAN],
    ]), this.paint)

    constructor(scene: THREE.Scene) {
        this.bolt.visible = this.beacon.visible = false
        scene.add(this.bolt, this.beacon)
    }

    update({time, gust}: FlagFrame) {
        const {bolt, beacon} = this
        bolt.visible = beacon.visible = !!gust
        if (gust) {
            const pulse = Math.sin(time * 5)
            beacon.position.set(gust.x, gust.y, 0.06)
            bolt.position.set(gust.x, gust.y, ALTITUDE + 0.16 * pulse)
            bolt.rotation.set(0.59, 0, 0.075 * Math.sin(time * 3))
            bolt.scale.setScalar(1 + 0.06 * pulse)
        }
    }
}
