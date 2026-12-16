import * as THREE from "three"
import {describe, expect, it} from "vitest"
import {Aircraft} from "./aircraft.ts"
import {Gust} from "./gust.ts"
import {Ribbon, RibbonPath} from "./ribbon.ts"
import {ShieldEffects} from "./shields.ts"
import {regions} from "@clickplanet/globe/atlas.ts"
import {ATLAS_SIZE} from "@flag-atlas/atlasAsset.ts"
import {ChaseCamera, flagFrame, Resolution} from "./stage.ts"
import {VolleyEffects} from "./volley.ts"
import {FLAG_RULES, RECOVERY, type FlagFrame, type FlagSetup} from "./types.ts"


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
    it("lowers only the drawing resolution under sustained pressure and slowly restores it", () => {
        const resolution = new Resolution()
        resolution.resize(390, 844, 3)
        expect(resolution.ratio).toBe(2)
        expect(resolution.adjust(0.15)).toBe(false)
        for (let i = 0; i < 50; i++) resolution.adjust(1 / 30)
        expect(resolution.ratio).toBe(1.75)
        for (let i = 0; i < 400; i++) resolution.adjust(1 / 60)
        expect(resolution.ratio).toBe(2)
        resolution.resize(3840, 2160, 2)
        expect(resolution.ratio ** 2 * 3840 * 2160).toBeCloseTo(1_600_000)
    })

    it.each(["bg", "de", "jp", "br"])("samples %s inside its own sprite on wings and cloth", code => {
        const sprite = regions.get(code)!
        const uv = flagFrame(sprite, ATLAS_SIZE)
        expect(uv.x * ATLAS_SIZE.width).toBeCloseTo(sprite.x + 0.5)
        expect((uv.x + uv.z) * ATLAS_SIZE.width).toBeCloseTo(sprite.x + sprite.width - 0.5)
        expect((1 - uv.y - uv.w) * ATLAS_SIZE.height).toBeCloseTo(sprite.y + 0.5)
        expect((1 - uv.y) * ATLAS_SIZE.height).toBeCloseTo(sprite.y + sprite.height - 0.5)
    })

    it("keeps the original aspect on a short and a long ribbon, and rotates only vertical bands", () => {
        const scene = new THREE.Scene()
        const teams = ["jp", "br", "bt", "fr", "de"]
        const f = flight(teams.length)
        const setup = {teams, teamOf: teams.map((_, i) => i), rules: FLAG_RULES}
        const atlas = new THREE.Texture()
        atlas.image = ATLAS_SIZE
        const rects = teams.map(code => regions.get(code)!)
        const frames = rects.map(rect => flagFrame(rect, ATLAS_SIZE))
        const ribbon = new Ribbon(scene, setup, teams.map(() => "red"), frames, atlas)
        const material = scene.children.map(o => (o as THREE.Mesh).material)
            .find(m => m instanceof THREE.ShaderMaterial && m.uniforms.span) as THREE.ShaderMaterial
        for (const [i, code] of teams.entries()) {
            f.carrier = i
            for (const length of [0.2, 200]) {
                f.trail = [{x: 4 - length, y: 0}, f.hook]
                f.halfWidth = length < 1 ? 0.95 : 1.6
                ribbon.update(f, 1 / 60)
                const {stripes, vertical, span, hem} = material.uniforms
                expect(stripes.value).toBe(code === "de" || code === "fr")
                expect(vertical.value).toBe(code === "fr")
                expect(span.value / (2 * (f.halfWidth - hem.value))).toBeCloseTo(rects[i].width / rects[i].height)
            }
        }
    })

    it("orients orange streaks along their own headings and keeps them across a steal until timeout", () => {
        const scene = new THREE.Scene(), frame = flight(16)
        const effect = new VolleyEffects(scene, frame.pilots.length)
        frame.time = 4
        frame.volley = {x: 2, y: -7}
        effect.update(frame)
        expect(effect.token.position).toMatchObject(frame.volley)
        expect(effect.beacon.position).toMatchObject(frame.volley)
        frame.volley = undefined
        frame.pilots[1].fireUntil = 9
        frame.shots = [
            {x: 3, y: 1, heading: 0, owner: 1, until: 4.32},
            {x: 5, y: 1, heading: Math.PI / 2, owner: 2, until: 4.32},
        ]
        effect.update(frame)
        expect(effect.token.visible || effect.beacon.visible).toBe(false)
        expect(effect.wings.count).toBe(2)
        expect(effect.streaks.count).toBe(2)
        frame.carrier = 1
        effect.update(frame)
        expect(effect.wings.count).toBe(2)
        expect(effect.streaks.count).toBe(2)
        const matrix = new THREE.Matrix4()
        effect.streaks.getMatrixAt(1, matrix)
        const tip = new THREE.Vector3().setFromMatrixPosition(matrix)
        expect(tip).toMatchObject({x: 5, y: 1})
        expect(new THREE.Vector3(-1, 0, 0).applyMatrix4(matrix).y).toBeCloseTo(tip.y - 1)
        frame.time = 4.32
        effect.update(frame)
        expect(effect.streaks.count).toBe(0)
    })

    it("tracks both shield drops and only shatters shields consumed on impact", () => {
        const scene = new THREE.Scene(), frame = flight(20)
        const shields = new ShieldEffects(scene, frame.pilots.length)
        const objects = [...scene.children]
        shields.update(frame)
        expect(shields.shells.count).toBe(0)
        frame.time = 4
        frame.shields = [{x: 2, y: -3}, {x: 13, y: 1}]
        shields.update(frame)
        expect(shields.tokens.count).toBe(2)
        const matrix = new THREE.Matrix4()
        shields.beacons.getMatrixAt(1, matrix)
        expect(new THREE.Vector3().setFromMatrixPosition(matrix)).toMatchObject(frame.shields[1])
        frame.shields = []
        frame.pilots.forEach(p => { p.shieldUntil = 10 })
        frame.pilots[0].shieldUntil = 4.1
        shields.update(frame)
        expect(shields.shells.count).toBe(20)
        expect(shields.tokens.count).toBe(0)
        expect(shields.shells.geometry.getAttribute("fade").getX(0)).toBeLessThan(0.5)
        frame.time += 0.1
        frame.carrier = 1
        frame.pilots[2].shieldUntil = undefined
        shields.update(frame)
        expect(shields.shells.count).toBe(18)
        expect(shields.shards.count).toBe(8)
        frame.time += 0.3
        shields.update(frame)
        expect(shields.shards.count).toBe(0)
        expect(scene.children).toEqual(objects)
    })

    it("anchors the lightning to its beacon and hides both when the drop disappears", () => {
        const scene = new THREE.Scene(), effect = new Gust(scene), frame = flight()
        frame.time = 3
        frame.carrier = 0
        frame.gust = {x: 4, y: -7}
        effect.update(frame)
        expect(effect.bolt.position).toMatchObject(frame.gust)
        expect(effect.beacon.position).toMatchObject(frame.gust)
        expect(effect.bolt.position.z).toBeGreaterThan(effect.beacon.position.z)
        frame.gust = undefined
        effect.update(frame)
        expect(effect.bolt.visible || effect.beacon.visible).toBe(false)
    })

    it("moves recovering pilots into the translucent batch and keeps the remaining team colours", () => {
        const scene = new THREE.Scene(), frame = flight(3)
        const setup = {teams: ["fr", "it"], teamOf: [0, 1, 0], rules: FLAG_RULES}
        const regions = setup.teams.map(() => new THREE.Vector4())
        const aircraft = new Aircraft(scene, setup, ["blue", "green"], regions, new THREE.Texture())
        frame.time = 1
        frame.pilots[0].spinUntil = frame.pilots[2].spinUntil = 2
        const draw = () => aircraft.update(frame, 0, 1 / 60)
        draw()
        const batch = (ghost: boolean) => scene.children.find((m): m is THREE.InstancedMesh =>
            m instanceof THREE.InstancedMesh && !!m.instanceColor && m.material.transparent === ghost)!
        const solid = batch(false), ghosts = batch(true)
        expect(solid.count).toBe(3)
        expect(ghosts.count).toBe(0)
        frame.time = 2
        draw()
        expect(ghosts.count).toBe(2)
        expect(solid.count).toBe(1)
        const colour = new THREE.Color()
        solid.getColorAt(0, colour)
        expect(colour.getHexString()).toBe(new THREE.Color("green").getHexString())
        frame.time += RECOVERY
        draw()
        expect(solid.count).toBe(3)
        expect(ghosts.count).toBe(0)
    })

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
    it.each([[390, 844], [844, 390], [1440, 900]])("keeps a distant escape pickup in view at %i by %i", (width, height) => {
        const frame = flight(16)
        frame.time = 3
        frame.carrier = 0
        for (let i = 0; i < 16; i++) {
            const view = new ChaseCamera()
            view.resize(width, height)
            const heading = i * Math.PI / 8
            frame.pilots[0].heading = heading
            for (let j = 0; j < 30; j++) view.move(frame, 0, 1 / 60)
            for (const turn of [-0.77, 0, 0.77]) {
                const point = view.project(Math.cos(heading + turn) * 16, Math.sin(heading + turn) * 16)
                expect(Math.abs(point.x / width - 0.5)).toBeLessThan(0.47)
                expect(Math.abs(point.y / height - 0.5)).toBeLessThan(0.47)
            }
        }
    })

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
