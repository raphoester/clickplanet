import {describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {createSpores} from "./voidSpore.ts"

describe("opening flights", () => {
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
