import * as THREE from "three"
import {describe, expect, it} from "vitest"
import {PickupEffects} from "./pickupEffects.ts"
import {FLAG_HZ, type FlagFrame} from "./types.ts"

function setup(count = 2) {
    const scene = new THREE.Scene()
    const effect = new PickupEffects(scene, count)
    const frame: FlagFrame = {
        time: 0, carrier: 0, hook: {x: 0, y: 0}, safeUntil: 0, streak: 0, scores: [],
        halfWidth: 1, trailCount: 0, trail: [],
        pilots: Array.from({length: count}, (_, i) => ({
            x: i * 6, y: 0, heading: 0, want: 0, spinUntil: 0, boosted: false, interceptions: 0, steals: 0, side: 0,
        })),
    }
    const draw = (tick: number) => {
        const dt = tick / FLAG_HZ - frame.time
        frame.time = tick / FLAG_HZ
        effect.update(frame, 0, dt)
    }
    return {scene, effect, frame, draw}
}

function centre(mesh: THREE.InstancedMesh, index = 0) {
    const matrix = new THREE.Matrix4()
    mesh.getMatrixAt(index, matrix)
    return new THREE.Vector3().setFromMatrixPosition(matrix)
}

describe("pickup feedback", () => {
    it("pulls from the closest shield into the carrier and follows the plane briefly", () => {
        const {effect, frame, draw} = setup()
        frame.shields = [{x: 30, y: 3}, {x: 1, y: 1}]
        draw(0)
        frame.shields = []
        const pilot = frame.pilots[0]
        pilot.pickupKind = "shield"
        pilot.pickupTick = 3
        draw(3)
        expect(centre(effect.rings)).toMatchObject({x: 1, y: 1})
        pilot.x = 2
        draw(7)
        expect(centre(effect.rings)).toMatchObject({x: 2, y: 0})
        pilot.x = 4
        draw(12)
        expect(centre(effect.rings).x).toBeLessThan(4)
        draw(24)
        expect(effect.rings.count).toBe(0)
        expect(effect.sparks.count).toBe(0)
    })

    it("shows a skipped collection, repeats a refresh and switches colour on the next bonus", () => {
        const {effect, frame, draw} = setup()
        const pilot = frame.pilots[1]
        frame.gust = {x: -50, y: 0}
        draw(55)
        frame.gust = undefined
        pilot.pickupTick = 56
        pilot.pickupKind = "gust"
        draw(61)
        expect(centre(effect.rings)).toMatchObject({x: 6, y: 0})
        const tint = effect.rings.geometry.getAttribute("tint")
        expect(tint.getY(0)).toBeGreaterThan(tint.getX(0))
        draw(79)
        expect(effect.rings.count).toBe(0)
        pilot.pickupTick = 80
        frame.volley = {x: 7, y: -1}
        draw(80)
        expect(effect.rings.count).toBe(1)
        pilot.pickupTick = 81
        pilot.pickupKind = "fire"
        frame.volley = undefined
        draw(81)
        expect(centre(effect.rings)).toMatchObject({x: 7, y: -1})
        expect(tint.getX(0)).toBeGreaterThan(tint.getY(0))
    })

    it("never replays a pickup on join, after a long gap, on rewind or when an unused token disappears", () => {
        const {effect, frame, draw} = setup()
        const pilot = frame.pilots[0]
        pilot.pickupTick = 7
        pilot.pickupKind = "fire"
        draw(8)
        expect(effect.rings.count).toBe(0)
        pilot.pickupTick = 9
        draw(90)
        expect(effect.rings.count).toBe(0)
        frame.volley = {x: 1, y: 0}
        draw(10)
        frame.volley = undefined
        draw(11)
        expect(effect.sparks.count).toBe(0)
    })

    it("uses the same two batches for twenty pilots and makes the followed pilot's pulse brighter", () => {
        const {scene, effect, frame, draw} = setup(20)
        const batches = [...scene.children]
        draw(0)
        for (const p of frame.pilots) {
            p.pickupTick = 1
            p.pickupKind = "gust"
        }
        draw(1)
        expect(effect.rings.count).toBe(20)
        const tint = effect.rings.geometry.getAttribute("tint")
        expect(tint.getW(0)).toBeGreaterThan(tint.getW(1))
        expect(effect.sparks.count).toBeLessThanOrEqual(effect.sparks.instanceMatrix.count)
        expect(effect.sparks.instanceMatrix.array.every(Number.isFinite)).toBe(true)
        expect(scene.children).toEqual(batches)
    })
})
