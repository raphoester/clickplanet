import {describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {createSpores} from "./voidSpore.ts"

describe("opening flights", () => {
    it("fades a relief pulse without forecasting a spore or keeping a permanent bridge", () => {
        const positions = new Float32Array([1,0,0, 0,1,0])
        const spores = createSpores(positions, {pixelRatio: {value: 1}, pixelsPerRadian: {value: 500}})
        spores.reinforce(1, 2, 8, 10)
        const trail = spores.object.children[0] as THREE.Mesh<THREE.BufferGeometry, THREE.ShaderMaterial>
        const {forecast, convoy, travel, opacity} = trail.material.uniforms
        const release = vi.spyOn(trail.material, "dispose")
        expect(forecast.value).toBe(false)
        expect(convoy.value).toBe(0)
        expect(spores.departure.value.w).toBe(0)
        spores.frame(10.5, true)
        expect(travel.value).toBeCloseTo(0.5)
        spores.frame(11.25, true)
        expect(travel.value).toBe(1)
        expect(opacity.value).toBeCloseTo(0.5)
        spores.frame(11.5, true)
        expect(spores.object.visible).toBe(false)
        expect(release).toHaveBeenCalledOnce()
        spores.reinforce(1, 2, 9, 12)
        spores.frame(12, false)
        expect(spores.object.children).toHaveLength(0)
        spores.dispose()
    })

    it("traces the route while the parent charges, flies one new spore, freezes on hold and clears an intercepted flight", () => {
        const positions = new Float32Array([1,0,0, 0,1,0, -1,0,0, 0,-1,0, 0,0,1])
        const spores = createSpores(positions, {pixelRatio: {value: 1}, pixelsPerRadian: {value: 500}})
        const version = {epoch: 6, seq: 2}
        const head = {version, opening: version, origin: 1, area: 500, hearts: 3, paused: false,
            remainingBeats: 0, spore: 2, extraSpores: [3]}
        const migration = {fromTile: 4, toTile: 5, remainingBeats: 6, flightBeats: 6, held: false}
        spores.sync({...head, migration: {...migration, remainingBeats: 18}}, 0)
        spores.frame(0, true)
        expect(spores.departure.value.toArray()).toEqual([0, -1, 0, 1/3])
        expect(spores.object.visible).toBe(true)
        const planned = spores.object.children[0] as THREE.Mesh<THREE.BufferGeometry, THREE.ShaderMaterial>
        expect(planned.material.uniforms.forecast.value).toBe(true)
        expect(planned.material.uniforms.convoy.value).toBe(0)
        expect(planned.material.uniforms.travel.value).toBe(0)
        spores.frame(1, false)
        expect(planned.material.uniforms.travel.value).toBe(0)
        expect(spores.departure.value.w).toBe(1)
        const group = {minimumTiles: 37, waitBeats: 0, suspended: false, chargingTile: 4, movingHearts: 10}
        spores.sync({...head, migration, seedWindow: group}, 18)
        expect(planned.material.uniforms.convoy.value).toBe(10)
        spores.sync({...head, migration, seedWindow: {...group, movingHearts: 5}}, 18)
        expect(planned.material.uniforms.convoy.value).toBe(5)
        spores.frame(18.75, true)
        expect(spores.object.visible).toBe(true)
        expect(spores.object.children).toHaveLength(1)
        const mesh = spores.object.children[0] as THREE.Mesh<THREE.BufferGeometry, THREE.ShaderMaterial>
        const {travel, tangentDir} = mesh.material.uniforms
        expect(tangentDir.value.toArray()).toEqual([0, 0, 1])
        const progress = travel.value
        expect(progress).toBeGreaterThan(0)
        spores.sync({...head, migration: {...migration, held: true}}, 18.75)
        spores.frame(300, true)
        expect(travel.value).toBe(progress)
        spores.sync({...head, migration: {...migration, remainingBeats: 3}}, 301)
        spores.frame(301, true)
        expect(travel.value).toBe(0.5)
        spores.frame(301, false)
        expect(travel.value).toBe(1)
        spores.sync(head, 302)
        expect(spores.object.children).toHaveLength(0)
        expect(spores.departure.value.w).toBe(0)
        spores.dispose()
    })

    it("shares one clock and geometry across four routes and releases them on entry to combat", () => {
        const positions = new Float32Array([1,0,0, 0,1,0, -1,0,0, 0,-1,0, 0,0,1])
        const spores = createSpores(positions, {pixelRatio: {value: 1}, pixelsPerRadian: {value: 500}})
        const version = {epoch: 6, seq: 2}
        const head = {version, opening: version, origin: 1, area: 7, hearts: 1, paused: false,
            remainingBeats: 9, spore: 2, extraSpores: [3, 4, 5], sporeInBeats: 3}
        spores.sync(head, 0)
        const meshes = spores.object.children as THREE.Mesh<THREE.BufferGeometry, THREE.ShaderMaterial>[]
        expect(meshes).toHaveLength(4)
        expect(spores.object.visible).toBe(true)
        const uniforms = meshes[0].material.uniforms
        const releases = meshes.map(mesh => vi.spyOn(mesh.material, "dispose"))
        for (const mesh of meshes) {
            expect(mesh.geometry).toBe(meshes[0].geometry)
            const route = mesh.material.uniforms
            expect(route.travel).toBe(uniforms.travel)
            expect(route.tangentDir.value.length()).toBeCloseTo(1)
            expect(route.source.value.dot(route.tangentDir.value)).toBeCloseTo(0)
        }
        spores.frame(0.75, true)
        const before = uniforms.travel.value
        expect(before).toBeGreaterThan(0)
        spores.sync({...head, paused: true}, 0.75)
        spores.frame(45, true)
        expect(uniforms.travel.value).toBe(before)
        spores.sync(head, 45)
        spores.frame(45.25, true)
        expect(uniforms.travel.value).toBeGreaterThan(before)
        spores.frame(45.25, false)
        expect(uniforms.travel.value).toBe(1)
        spores.sync({...head, remainingBeats: 0}, 55)
        expect(spores.object.visible).toBe(false)
        expect(meshes).toHaveLength(0)
        for (const release of releases) expect(release).toHaveBeenCalledOnce()
        spores.dispose()
    })
})
