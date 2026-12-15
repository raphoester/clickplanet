import * as THREE from "three"
import {describe, expect, it} from "vitest"
import {Aircraft} from "./aircraft.ts"
import {Ribbon, RibbonPath} from "./ribbon.ts"
import {ChaseCamera} from "./stage.ts"
import {FLAG_RULES, type FlagFrame, type FlagSetup} from "./types.ts"


function flight(count = 1): FlagFrame {
    return {
        pilots: Array.from({length: count}, (_, i) => ({
            x: i, y: 0, heading: 0, want: 0, spinUntil: 0, boosted: false, interceptions: 0, steals: 0, side: 0,
        })),
        time: -1, carrier: -1, hook: {x: 4, y: 0}, safeUntil: 0, streak: 0,
        scores: [], halfWidth: 1.4, trailCount: 0, trail: [],
    }
}

describe("the flag in flight", () => {
    it("anchors the newest row at the interpolated hook and measures the fabric from it in tiles", () => {
        const path = new RibbonPath()
        const points = [0, 0, 0.125, 0.5, 1].map((x) => ({x, y: 1}))
        const distance = path.update(points, {x: 0.75, y: 1}, 1.4)
        expect(distance).toBeCloseTo(0.75)
        expect(path.rows).toBe(4)
        const stride = path.geometry.drawRange.count / ((path.rows - 1) * 6) + 1
        const first = stride * (path.rows - 1)
        const last = first + stride - 1
        expect(path.position.getX(first)).toBeCloseTo(0.75)
        expect(path.position.getY(first)).toBeCloseTo(2.4)
        expect(path.position.getY(last)).toBeCloseTo(-0.4)
        expect(path.position.getZ(first)).toBeCloseTo(0)
        expect(path.position.getZ(stride)).toBeCloseTo(0.625)
        expect(points[4].x).toBe(1)
    })

    it("keeps every vertex within the boost width around a sharp bend and an exact reversal", () => {
        const path = new RibbonPath()
        const points = [[0, 0], [1, 0], [1, 0.15], [1, 0], [1.01, -0.5]].map(([x, y]) => ({x, y}))
        path.update(points, points[4], 1.6)
        const stride = path.geometry.drawRange.count / ((points.length - 1) * 6) + 1
        for (let k = 0; k < stride * points.length; k++) {
            const p = points[Math.floor(k / stride)]
            expect(Math.hypot(path.position.getX(k) - p.x, path.position.getY(k) - p.y)).toBeLessThanOrEqual(1.60001)
        }
        path.update(points.slice(0, 2), points[0], 1)
        expect(path.geometry.drawRange.count).toBe(0)
    })

    it("reuses its aircraft and cloth batches from countdown through a full-length steal", () => {
        const scene = new THREE.Scene()
        const frame = flight(20)
        const setup: FlagSetup = {teams: ["fr", "it"], teamOf: frame.pilots.map((_, i) => i % 2), rules: FLAG_RULES}
        const atlas = new THREE.Texture()
        atlas.image = {width: 1300, height: 1229}
        const regions = setup.teams.map((_, i) => new THREE.Vector4(i * 0.1, 0, 0.08, 0.05))
        const colours = ["blue", "green"]
        const aircraft = new Aircraft(scene, setup, colours, regions, atlas)
        const ribbon = new Ribbon(scene, setup, colours, regions, atlas)
        const objects = [...scene.children]
        const draw = () => {
            aircraft.update(frame, 0, 1 / 60)
            ribbon.update(frame, 1 / 60)
            scene.updateMatrixWorld()
        }
        draw()
        frame.carrier = 0
        frame.time = 119
        frame.trail = Array.from({length: 1300}, (_, i) => ({x: i * 0.35, y: Math.sin(i / 6)}))
        frame.hook = frame.trail[1299]
        frame.pilots.forEach((p) => p.boosted = true)
        draw()
        frame.time += 1 / 60
        frame.pilots[1].spinUntil = 120
        draw()
        frame.carrier = 3
        frame.trail = [frame.hook]
        draw()
        expect(scene.children).toEqual(objects)
        expect(scene.children.some((mesh) => mesh instanceof THREE.InstancedMesh && mesh.count > 60)).toBe(true)
        for (const mesh of scene.children) {
            if (mesh instanceof THREE.InstancedMesh) expect(mesh.instanceMatrix.array.every(Number.isFinite)).toBe(true)
        }
    })
})

describe("the chase camera", () => {
    it("frames both ends of a long race to the pickup during the countdown", () => {
        const frame = flight()
        frame.time = -3
        frame.hook.x = 37
        const view = new ChaseCamera()
        view.resize(390, 844)
        view.move(frame, 0, 0)
        expect(view.project(0, 0).x).toBeGreaterThan(50)
        expect(view.project(37, 0).x).toBeLessThan(340)
        expect(view.project(37, 0).x - view.project(0, 0).x).toBeGreaterThan(180)
    })

    it.each([[390, 844], [1440, 900]])("keeps north up, leads east, and projects in host pixels at %i by %i", (width, height) => {
        const frame = flight()
        frame.time = 0
        const view = new ChaseCamera()
        view.resize(width, height)
        view.move(frame, 0, 1 / 60)
        const plane = view.project(0, 0)
        expect(plane.x).toBeLessThan(width / 2)
        expect(plane.x).toBeGreaterThan(width / 4)
        expect(plane.y).toBeCloseTo(height / 2)
        expect(view.project(0, 1).y).toBeLessThan(plane.y)
        expect(view.project(1, 0).x).toBeGreaterThan(plane.x)
        expect(view.project(0, -250).y).toBeGreaterThan(height)
        frame.pilots[0].heading = Math.PI
        view.move(frame, 0, 1 / 60)
        expect(view.project(0, 0).x).toBeLessThan(width / 2)
    })
})
