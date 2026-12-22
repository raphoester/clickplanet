import {describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {retractionSeconds, tendrils} from "./voidTendrils.ts"
import {createVoidLayer, strands} from "./voidLayer.ts"
import type {VoidCell} from "../../backends/backend.ts"

vi.mock("./voidAnatomy.ts", () => ({heartDigits: () => ({}), heartAnatomy: () => ({paint: () => ({})})}))

const link = {fromTile: 1, toTile: 2, remaining: 0}
const positions = new Float32Array([1, 0, 0, 0, 1, 0, 0, 0, 1])

describe("the Void layer", () => {
    it("uses the curved surface and reaches the opposite bank only at landfall", () => {
        const stage = (remaining: number) => strands([{...link, remaining}], positions, 0.1).xyz
        expect(stage(5)).toEqual([])
        expect(stage(4).length).toBeLessThan(stage(2).length)
        expect(stage(1).length).toBeLessThan(stage(0).length)
        const xyz = stage(0)
        expect(xyz.slice(0, 3)).toEqual([1, 0, 0])
        expect(xyz[xyz.length - 2]).toBeCloseTo(1)
        for (let i = 0; i < xyz.length; i += 3) {
            expect(Math.hypot(xyz[i], xyz[i + 1], xyz[i + 2])).toBeCloseTo(1, 6)
        }
    })

    it("grows outwards in a single beat and retracts when cut, without rebuilding on damage", () => {
        const cell = (tileId: number): VoidCell => ({
            tileId, core: tileId === 1 ? 1 : 0, source: 1, born: tileId === 1 ? 1 : 2,
            hp: 3, energyCapacity: tileId === 1 ? 36 : 0, open: true, contracting: false, dying: 0, gestation: 0,
        })
        const scene = new THREE.Scene()
        const material = new THREE.ShaderMaterial()
        const arms = tendrils(scene, material, positions, 0.1, id => id === 2 ? [1, 3] : [2])
        const cells = new Map([[1, cell(1)]])
        arms.sync(cells, 1)
        expect(arms.growth(1)?.start).toBeLessThan(0)
        // The leading tip arrives first on the wire, on the same beat as its base.
        cells.set(3, cell(3))
        cells.set(2, cell(2))
        arms.sync(cells, 3, {cells: [cell(3), cell(2)], freed: []})
        expect(arms.growth(2)?.from.toArray()).toEqual([1, 0, 0])
        expect(arms.growth(3)?.from.toArray()).toEqual([0, 1, 0])
        expect(arms.growth(3)!.start).toBeGreaterThan(arms.growth(2)!.start)
        const drawn = [...scene.children]
        const hurt = {...cell(2), hp: 2}
        cells.set(2, hurt)
        arms.sync(cells, 4, {cells: [hurt], freed: []})
        expect(scene.children.length).toBe(drawn.length)
        drawn.forEach((mesh, index) => expect(scene.children[index]).toBe(mesh))
        cells.delete(2)
        arms.sync(cells, 5, {cells: [], freed: [2]})
        expect(arms.growth(2)).toBeUndefined()
        arms.expire(5.2)
        const during = scene.children.length
        expect(arms.cut(2)?.anchor.toArray()).toEqual([1, 0, 0])
        arms.expire(5 + retractionSeconds)
        expect(arms.cut(2)).toBeUndefined()
        expect(scene.children.length).toBe(during - 1)
        arms.dispose()
        expect(scene.children).toHaveLength(0)
        material.dispose()
    })

    it("pulls only toward survivors of a simultaneous cut, regardless of patch order", () => {
        for (const freed of [[1, 2], [2, 1]]) {
            const scene = new THREE.Scene()
            const material = new THREE.ShaderMaterial()
            const arms = tendrils(scene, material, positions, 0.1, id => id === 2 ? [1, 3] : [2])
            const cells = new Map([1, 2, 3].map(tileId => [tileId, {tileId, source: 3, born: 1} as VoidCell]))
            arms.sync(cells, 1)
            for (const id of freed) cells.delete(id)
            arms.sync(cells, 2, {freed, cells: []})
            expect(arms.cut(1)?.anchor.toArray()).toEqual([1, 0, 0]) // no surviving neighbour
            expect(arms.cut(2)?.anchor.toArray()).toEqual([0, 0, 1])
            arms.sync(cells, 2.2, {freed, cells: []})
            expect(arms.cut(1)?.start).toBe(2) // a duplicate never restarts the motion
            arms.dispose()
            expect(scene.children).toHaveLength(0)
            material.dispose()
        }
    })

    it("reverses an interrupted growth at its original age and attachment", () => {
        const one = {value: 1}
        let time = 4
        const base = {tileId: 3, source: 3, born: 1, hp: 3, energyCapacity: 0, open: true} as VoidCell
        const bud = {...base, tileId: 2, born: 2}
        const cells = new Map([[3, base]])
        const layer = createVoidLayer({cells, routes: []}, positions, 0.1, {
            pointSize: one, pixelsPerRadian: one, pixelRatio: one, motion: one,
        }, id => [id === 3 ? 2 : 3], () => time)
        layer.sync()
        cells.set(2, bud)
        layer.sync({cells: [bud], freed: []})
        const [, body] = layer.object.children as THREE.Points[]
        const growth = body.geometry.getAttribute("growth")
        const birth = growth.getW(1)
        expect(birth).toBeGreaterThanOrEqual(time)
        time = birth + 0.46
        cells.delete(2)
        layer.sync({cells: [], freed: [2]})
        expect(body.geometry.getAttribute("wound").getX(1)).toBe(birth)
        expect(growth.getW(1)).toBeCloseTo(time)
        expect(growth.getZ(1)).toBe(1)
        expect(body.geometry.getAttribute("tissue").getX(1)).toBe(0)
        layer.dispose()
    })

    it("recoils on buried Enclose damage and drops all remains when motion is disabled", () => {
        const heart: VoidCell = {tileId: 3, core: 3, hp: 3, energyCapacity: 144, source: 3, born: 1, open: false, contracting: false, dying: 0, gestation: 0}
        const cells = new Map([[3, heart], [2, {...heart, tileId: 2, energyCapacity: 0}]])
        const motion = {value: 1}
        const one = {value: 1}
        const layer = createVoidLayer({cells, routes: []}, positions, 0.1, {
            pointSize: one, pixelsPerRadian: one, pixelRatio: one, motion,
        }, id => [id === 3 ? 2 : 3], () => 6)
        layer.sync()
        const [, marks, hearts] = layer.object.children as THREE.Points[]
        const tissue = hearts.geometry.getAttribute("tissue")
        expect(tissue.getX(0)).toBe(-3)
        expect(tissue.getY(0)).toBeCloseTo(-3 / 144)
        const charged = {...heart, hp: 15, contracting: true}
        cells.set(3, charged)
        layer.sync({cells: [charged], freed: []})
        expect(tissue.getZ(0)).toBe(-1)
        expect(tissue.getX(0)).toBe(-15)
        expect(hearts.geometry.getAttribute("wound").getX(0)).toBeLessThan(0)
        const drained = {...heart, hp: 2}
        cells.set(3, drained)
        layer.sync({cells: [drained], freed: []})
        expect(tissue.getX(0)).toBe(-2)
        expect(tissue.getZ(0)).toBe(0)
        expect(tissue.getY(0)).toBeCloseTo(-2 / 144)
        expect(hearts.geometry.getAttribute("wound").getX(0)).toBe(6)
        const enclosed = {...cells.get(2)!, hp: 2}
        cells.set(2, enclosed)
        layer.sync({cells: [enclosed], freed: []})
        expect(marks.geometry.getAttribute("tissue").getX(1)).toBe(-2)
        expect(marks.geometry.getAttribute("wound").getX(1)).toBe(6)
        cells.delete(2)
        layer.sync({cells: [], freed: [2]})
        expect(marks.geometry.drawRange.count).toBe(2)
        motion.value = 0
        cells.clear()
        layer.sync({cells: [], freed: [3]})
        expect(layer.empty).toBe(true)
        expect(hearts.geometry.drawRange.count).toBe(0)
        layer.dispose()
    })

    it("finishes a pocket together when a bonus removes the last cells", () => {
        const one = {value: 1}
        let time = 3
        const cells = new Map([1, 2, 3].map(tileId => [tileId, {
            tileId, core: 2, source: 2, hp: 1, energyCapacity: tileId === 2 ? 36 : 0, born: 1, open: tileId !== 2, contracting: false, dying: 0, gestation: 0,
        }]))
        const layer = createVoidLayer({cells, routes: []}, positions, 0.1, {
            pointSize: one, pixelsPerRadian: one, pixelRatio: one, motion: one,
        }, id => [1, 2, 3].filter(n => n !== id), () => time)
        layer.sync()
        const [, body, hearts] = layer.object.children as THREE.Points[]
        const freed = [...cells.keys()]
        cells.clear()
        layer.sync({cells: [], freed})
        expect(layer.empty).toBe(false)
        for (const i of [0, 1, 2]) expect(body.geometry.getAttribute("tissue").getX(i)).toBe(0)
        expect(hearts.geometry.getAttribute("tissue").getX(0)).toBe(0)
        time += retractionSeconds
        layer.sync({cells: [], freed: []})
        expect(layer.empty).toBe(true)
        expect(hearts.geometry.drawRange.count).toBe(0)
        layer.dispose()
    })

    it("does not keep drawing the other side of the planet", () => {
        const one = {value: 1}
        const cell: VoidCell = {tileId: 3, source: 3, born: 0, core: 3, energyCapacity: 36, hp: 8, gestation: 0, contracting: false, dying: 0, open: true}
        const layer = createVoidLayer({cells: new Map([[3, cell]]), routes: []}, positions, 0.01, {
            pointSize: one, pixelsPerRadian: one, pixelRatio: one, motion: one,
        }, () => [])
        layer.sync()
        const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
        for (const z of [2, -2]) {
            camera.position.z = z
            camera.lookAt(0, 0, 0)
            camera.updateMatrixWorld()
            expect(layer.lookingAt(camera)).toBe(z > 0)
        }
        layer.dispose()
    })

    it("moves the last point when a hit frees a slot, then updates the right tissue and organ", () => {
        const cell = (tileId: number) => ({tileId, core: 2, hp: 3, energyCapacity: tileId === 2 ? 144 : 0, open: true, contracting: false, dying: 0, gestation: 0} as VoidCell)
        const cells = new Map([1, 2, 3].map(id => [id, cell(id)]))
        const one = {value: 1}
        let time = 4.5
        const layer = createVoidLayer({cells, routes: [link]}, positions, 0.1, {
            pointSize: one, pixelsPerRadian: one, pixelRatio: one, motion: one,
        }, id => [1, 2, 3].filter(n => n !== id), () => time)
        layer.sync()
        const [, body, hearts] = layer.object.children as THREE.Points[]
        expect(hearts.geometry.drawRange.count).toBe(1)
        const data = body.geometry.getAttribute("tissue") as THREE.BufferAttribute
        expect(data.updateRanges).toEqual([{start: 0, count: 12}])
        data.onUploadCallback()
        expect(data.updateRanges).toEqual([])
        cells.delete(1)
        cells.set(3, {...cell(3), hp: 1})
        layer.sync({freed: [1], cells: [cell(3)]})
        expect(body.geometry.drawRange.count).toBe(3)
        expect(data.getX(0)).toBe(0) // visual residue, no armour marker
        expect(body.geometry.getAttribute("growth").getW(0)).toBe(time)
        expect(data.updateRanges).toEqual([{start: 8, count: 4}, {start: 0, count: 4}])
        data.onUploadCallback()
        time += retractionSeconds
        layer.sync({freed: [], cells: []})
        expect(body.geometry.drawRange.count).toBe(2)
        expect(data.updateRanges).toEqual([{start: 0, count: 4}])
        expect(body.geometry.getAttribute("position").getZ(0)).toBe(1)
        expect(body.geometry.getAttribute("tissue").getX(0)).toBe(1)
        const wound = body.geometry.getAttribute("wound")
        expect(wound.getX(0)).toBe(4.5)
        expect(wound.getX(1)).toBeLessThan(0)
        const health = hearts.geometry.getAttribute("tissue")
        for (const energy of [144, 100, 99, 10, 9, 1]) {
            const heart = {...cell(2), hp: energy}
            cells.set(2, heart)
            layer.sync({freed: [], cells: [heart]})
            expect(health.getX(0)).toBe(energy)
            expect(health.getY(0)).toBeCloseTo(-energy / 144)
            expect(data.getX(1)).toBe(energy)
        }
        expect(hearts.geometry.getAttribute("wound").getX(0)).toBeCloseTo(time)
        cells.delete(2)
        layer.sync({freed: [2], cells: []})
        expect(hearts.geometry.drawRange.count).toBe(1)
        expect(health.getX(0)).toBe(0)
        cells.set(2, cell(2))
        layer.sync({freed: [], cells: [cell(2)]})
        expect(wound.getX(1)).toBeLessThan(0)
        time += 1
        layer.sync({freed: [], cells: []})
        expect(hearts.geometry.drawRange.count).toBe(1)
        expect(health.getX(0)).toBe(3)
        cells.delete(2)
        layer.sync({freed: [2], cells: []})
        time += 1
        layer.sync({freed: [], cells: []})
        expect(hearts.geometry.drawRange.count).toBe(0)
        layer.dispose()
    })
})
