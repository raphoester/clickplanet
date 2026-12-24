import {describe, expect, it} from "vitest"
import * as THREE from "three"
import type {VoidCell} from "../../backends/backend.ts"
import {createAid, vein} from "./voidAid.ts"

const tile = (id: number, source: number): VoidCell => ({
    tileId: id, born: 4, hp: id === source ? 71 : 3, open: false, energyCapacity: id === source ? 144 : 0,
    core: id === source ? id : 0, level: id === source ? 4 : 0, source, gestation: 0, contracting: false, dying: 0,
})
const neighbours = (id: number) => [id - 1, id + 1]
const positions = new Float32Array([1, 0, 0, 0.6, 0.8, 0, -0.6, 0.8, 0, -1, 0, 0])
const projection = {pixelRatio: {value: 1}, pixelsPerRadian: {value: 1}, time: {value: 1}, motion: {value: 0}}
const receiver = {...tile(4, 4), aidFrom: 1}

describe("visible heart transfers", () => {
    it("runs a vein through real supplied tiles and completed sea crossings only", () => {
        const cells = new Map([[1, tile(1, 1)], [2, tile(2, 1)], [3, tile(3, 0)], [4, receiver]])
        const link = {fromTile: 4, toTile: 2, remaining: 1}
        const world = {cells, routes: [link]}
        expect(vein(world, neighbours, 1, 4)).toEqual([])
        link.remaining = 0
        expect(vein(world, neighbours, 1, 4)).toEqual([1, 2, 4])
        cells.delete(2)
        expect(vein(world, neighbours, 1, 4)).toEqual([])
    })

    it("tracks the selected donor through a hit, a cut, isolation and death", () => {
        const cells = new Map([[1, tile(1, 1)], [2, tile(2, 1)], [3, tile(3, 4)], [4, receiver]])
        const flow = createAid({cells, routes: []}, positions, 0.1, neighbours, projection)
        flow.sync(0)
        expect(flow.object.visible).toBe(false)
        flow.sync(4)
        expect(flow.object.visible).toBe(true)
        expect(flow.donor.value.x).toBe(1)
        const line = flow.object.geometry
        const remote = flow.object.material.uniforms.remote
        expect(remote.value).toBe(false)
        cells.set(4, {...receiver, hp: 72})
        flow.sync(4, [])
        expect(flow.object.geometry).toBe(line)
        cells.delete(2)
        flow.sync(4, [2])
        expect(flow.object.visible).toBe(false)
        cells.set(4, {...receiver, remoteAid: true})
        flow.sync(4, [])
        expect(flow.object.visible).toBe(true)
        expect(remote.value).toBe(true)
        const points = flow.object.geometry.getAttribute("position")
        for (let i = 0; i < points.count; i++) {
            expect(new THREE.Vector3().fromBufferAttribute(points, i).length()).toBeCloseTo(1)
        }
        expect(points.getX(points.count - 1)).toBeCloseTo(-1)
        flow.sync(0)
        expect(flow.object.visible).toBe(false)
        expect(flow.donor.value.length()).toBe(0)
        flow.sync(4)
        cells.delete(1)
        flow.sync(4, [1])
        expect(flow.object.visible).toBe(false)
        flow.dispose()
    })
})
