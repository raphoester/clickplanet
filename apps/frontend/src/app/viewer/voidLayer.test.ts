import {describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {heartGrowth, retractionSeconds, tendrils} from "./voidTendrils.ts"
import {createVoidLayer, strands} from "./voidLayer.ts"
import type {VoidCell} from "../../backends/backend.ts"

vi.mock("./voidAnatomy.ts", () => ({heartDigits: () => ({}), heartAtlas: () => ({})}))

const link = {fromTile: 1, toTile: 2, remaining: 0}
const positions = new Float32Array([1, 0, 0, 0, 1, 0, 0, 0, 1])
type Layers = [THREE.Mesh, THREE.Points, THREE.Mesh<THREE.InstancedBufferGeometry>, THREE.Group]

describe("the Void layer", () => {
    it("traces one remote reinforcement only on a fresh move with motion enabled", () => {
        const from = {tileId: 1, core: 1, level: 2, hp: 77, source: 1, born: 1,
            energyCapacity: 144, open: false, contracting: false, dying: 0, gestation: 0}
        const to = {...from, tileId: 3, core: 3, source: 3, born: 2, movedFrom: 1}
        const version = {epoch: 6, seq: 2}
        const head = {version, opening: version, origin: 1, area: 500, hearts: 3, paused: false, remainingBeats: 0}
        for (const mode of ["relief", "convoy", "reduced", "paused"]) {
            const cells = new Map<number, VoidCell>([[1, from]])
            const seedWindow = mode === "convoy"
                ? {minimumTiles: 37, waitBeats: 0, suspended: false, chargingTile: 1, movingHearts: 10} : undefined
            const world = {cells, routes: [], head: {...head, seedWindow, paused: mode === "paused"}}
            const layer = createVoidLayer(world, positions, 0.1, {
                pointSize: {value: 40}, pixelsPerRadian: {value: 1}, pixelRatio: {value: 1},
                motion: {value: mode === "reduced" ? 0 : 1},
            }, () => [], () => 10)
            layer.sync()
            const [, , , trails] = layer.object.children as Layers
            cells.delete(1)
            cells.set(3, to)
            const patch = {cells: [to], freed: [1]}
            layer.sync(patch)
            expect(trails.visible).toBe(mode === "relief")
            layer.sync(patch)
            expect(trails.children).toHaveLength(mode === "relief" ? 1 : 0)
            layer.sync()
            expect(trails.visible).toBe(false)
            layer.sync(patch)
            expect(trails.children).toHaveLength(0)
            layer.dispose()
        }
    })

    it("moves only the organ along live tissue, with no second capture or replay on reload", () => {
        const start = {tileId: 1, core: 1, level: 2, hp: 77, source: 1, born: 1,
            energyCapacity: 144, open: false, contracting: false, dying: 0, gestation: 0}
        const middle = {...start, tileId: 2, core: 0, level: 0, energyCapacity: 0, hp: 3}
        const end = {...middle, tileId: 3}
        const cells = new Map([[1, start], [2, middle], [3, end]])
        const motion = {value: 1}
        let now = 5
        const layer = createVoidLayer({cells, routes: []}, positions, 0.1, {
            pointSize: {value: 40}, pixelsPerRadian: {value: 1}, pixelRatio: {value: 1}, motion,
        }, id => id === 2 ? [1, 3] : [2], () => now)
        const renderer = {getRenderTarget: () => null, getClearAlpha: () => 1,
            getClearColor: vi.fn(), getDrawingBufferSize: (s: THREE.Vector2) => s.set(100, 100),
            setRenderTarget: vi.fn(), setClearColor: vi.fn(), render: vi.fn(), clear: vi.fn()} as unknown as THREE.WebGLRenderer
        const camera = new THREE.OrthographicCamera()
        layer.sync()
        const [, marks, hearts] = layer.object.children as Layers
        const destination = {...start, tileId: 3, core: 3, source: 3, movedFrom: 1, born: 9}
        cells.set(1, {...middle, tileId: 1, source: 3, born: 9})
        cells.set(2, {...middle, source: 3})
        cells.set(3, destination)
        layer.sync({cells: [...cells.values()], freed: []})
        expect(layer.supplied(1)).toBe(0)
        expect(layer.supplied(3)).toBe(3)
        expect(hearts.geometry.instanceCount).toBe(1)
        const centre = hearts.geometry.getAttribute("centre")
        layer.render(renderer, camera, false)
        expect(centre.getX(0)).toBeCloseTo(1)
        expect(marks.geometry.getAttribute("growth").getW(0)).toBeLessThan(0)
        now += 0.575
        layer.render(renderer, camera, false)
        expect(centre.getY(0)).toBeCloseTo(1)
        motion.value = 0
        layer.render(renderer, camera, false)
        expect(centre.getZ(0)).toBeCloseTo(1)
        motion.value = 1
        layer.sync({cells: [destination], freed: []})
        layer.render(renderer, camera, false)
        expect(centre.getZ(0)).toBeCloseTo(1)
        layer.sync()
        layer.render(renderer, camera, false)
        expect(centre.getZ(0)).toBeCloseTo(1)
        layer.dispose()
    })

    it("uploads the correct anatomy after two map reads between rendered frames", () => {
        const cells = new Map<number, VoidCell>()
        const one = {value: 1}
        const layer = createVoidLayer({cells, routes: []}, positions, 0.1, {
            pointSize: one, pixelsPerRadian: one, pixelRatio: one, motion: one,
        }, () => [], () => 10)
        const read = (...order: number[]) => {
            cells.clear()
            for (const tileId of order) cells.set(tileId, {
                tileId, level: [5, 1, 3][tileId - 1], core: tileId, source: tileId, born: 1, hp: 18,
                energyCapacity: 36, open: false, contracting: false, dying: 0, gestation: 0,
            })
            layer.sync()
        }
        read(1, 2)
        const [, , organs] = layer.object.children as Layers
        const maturity = organs.geometry.getAttribute("maturity") as THREE.InstancedBufferAttribute
        const uploaded = maturity.array.slice()
        maturity.onUploadCallback()
        // A refresh can reorder packed slots while the globe is off screen.
        // The second read adds a third slot before Three sees the first.
        read(2, 1)
        read(2, 1, 3)
        for (const {start, count} of maturity.updateRanges) {
            uploaded.set(maturity.array.subarray(start, start + count), start)
        }
        expect(Array.from(uploaded.slice(0, 3), n => Math.floor(n) + 1)).toEqual([1, 5, 3])
        layer.dispose()
    })

    it("keeps the capacity bands distinct and grows adult roots up to a nursery's worth of tissue", () => {
        expect(heartGrowth(36, 1)).toBeLessThan(heartGrowth(36, 19))
        expect(heartGrowth(36, 182)).toBeLessThan(heartGrowth(144, 1))
        expect(heartGrowth(144, 1)).toBe(heartGrowth(144, 37))
        expect(heartGrowth(144, 37)).toBeLessThan(heartGrowth(144, 91))
        expect(heartGrowth(144, 91)).toBeLessThan(heartGrowth(144, 182))
        expect(heartGrowth(144, 182)).toBe(heartGrowth(144, 1000))
    })

    it("keeps all five earned silhouettes distinct regardless of age, energy capacity or local cuts", () => {
        for (let level = 1; level <= 5; level++) {
            for (const capacity of [36, 144]) for (const tiles of [0, 1, 37, 91, 182, 500]) {
                expect(Math.floor(heartGrowth(capacity, tiles, level))).toBe(level - 1)
            }
        }
        expect(heartGrowth(36, 36, 1)).toBeLessThan(heartGrowth(144, 37, 1))
        expect(heartGrowth(36, 37, 1)).toBe(heartGrowth(144, 37, 1))
        expect(heartGrowth(144, 182, 0)).toBe(heartGrowth(144, 182))
    })

    it("follows a change of supplier without a heart patch, including cuts, regrowth and packed slots", () => {
        const heart = (tileId: number): VoidCell => ({
            tileId, core: tileId, source: tileId, born: 1, hp: 18, energyCapacity: 36,
            open: false, contracting: false, dying: 0, gestation: 0,
        })
        const lobe = {...heart(1), tileId: 2, hp: 3, energyCapacity: 0}
        const cells = new Map([[1, heart(1)], [2, lobe], [3, heart(3)]])
        const one = {value: 1}
        const layer = createVoidLayer({cells, routes: []}, positions, 0.1, {
            pointSize: one, pixelsPerRadian: one, pixelRatio: one, motion: {value: 0},
        }, id => id === 2 ? [1, 3] : [2], () => 10)
        layer.sync()
        const [, marks, hearts] = layer.object.children as Layers
        const geometry = hearts.geometry
        const mass = geometry.getAttribute("maturity") as THREE.InstancedBufferAttribute
        const update = (cell: VoidCell) => {
            cells.set(cell.tileId, cell)
            layer.sync({cells: [cell], freed: []})
        }
        expect(geometry.instanceCount).toBe(2)
        expect(geometry.index?.count).toBe(6)
        expect(marks.geometry.hasAttribute("maturity")).toBe(false)
        expect(marks.renderOrder).toBeGreaterThan(hearts.renderOrder)
        expect(mass.getX(0)).toBeCloseTo(heartGrowth(36, 2))
        expect(mass.getX(1)).toBeCloseTo(heartGrowth(36, 1))
        const tissue = geometry.getAttribute("tissue") as THREE.InstancedBufferAttribute
        const initial = tissue.version
        const membrane = marks.geometry.getAttribute("tissue") as THREE.BufferAttribute
        const selected = (marks.material as THREE.ShaderMaterial).uniforms.inspected
        const membraneVersion = membrane.version
        layer.inspect(1)
        expect(selected.value).toBe(1)
        expect(layer.supplied(1)).toBe(2)
        expect(membrane.getZ(1)).toBe(-1)
        expect(membrane.version).toBe(membraneVersion)
        expect(marks.geometry.hasAttribute("localSource")).toBe(false)
        const moved = {...lobe, source: 3, core: 3}
        update(moved)
        update(moved)
        expect(selected.value).toBe(1)
        expect(membrane.getZ(1)).toBe(-3)
        expect(layer.supplied(1)).toBe(1)
        expect(layer.supplied(3)).toBe(2)
        expect(tissue.version).toBe(initial)
        expect(mass.getX(0)).toBeCloseTo(heartGrowth(36, 1))
        expect(mass.getX(1)).toBeCloseTo(heartGrowth(36, 2))
        update({...moved, source: 0, core: 0, dying: 12})
        expect(membrane.getZ(1)).toBe(12)
        layer.inspect()
        expect(selected.value).toBe(0)
        expect(mass.getX(1)).toBeCloseTo(heartGrowth(36, 1))
        update({...moved, born: 2})
        const adult = {...heart(3), hp: 15, energyCapacity: 144}
        update(adult)
        const version = mass.version
        update({...adult, hp: 1})
        expect(mass.version).toBe(version)
        cells.delete(1)
        cells.delete(2)
        layer.sync({cells: [], freed: [1, 2]})
        expect(geometry.instanceCount).toBe(1)
        expect(geometry.getAttribute("centre").getZ(0)).toBe(1)
        expect(mass.getX(0)).toBe(heartGrowth(144, 1))
        update({...adult, level: 4, hp: 1})
        expect(mass.getX(0)).toBeCloseTo(heartGrowth(144, 1, 4))
        const promoted = mass.version
        update({...adult, level: 4, hp: 1, levelProgress: 50})
        expect(mass.version).toBe(promoted)
        update({...adult, level: 5, hp: 1})
        expect(mass.getX(0)).toBeCloseTo(heartGrowth(144, 1, 5))
        expect(hearts.geometry).toBe(geometry)
        layer.dispose()
    })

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
        expect(arms.supplied(1)).toBe(1)
        expect(arms.growth(1)?.start).toBeLessThan(0)
        // The leading tip arrives first on the wire, on the same beat as its base.
        cells.set(3, cell(3))
        cells.set(2, cell(2))
        arms.sync(cells, 3, {cells: [cell(3), cell(2)], freed: []})
        expect(arms.supplied(1)).toBe(3)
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
        expect(arms.supplied(1)).toBe(2)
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
        const [, body] = layer.object.children as Layers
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

    it("keeps a reserved nursery distinct from a paying bud in the hit-mark pass", () => {
        const site: VoidCell = {tileId: 3, core: 0, hp: 3, energyCapacity: 0, source: 2, born: 1,
            open: false, contracting: false, dying: 0, gestation: 0, nursery: true}
        const cells = new Map([[3, site]])
        const one = {value: 1}
        const layer = createVoidLayer({cells, routes: []}, positions, 0.1, {
            pointSize: one, pixelsPerRadian: one, pixelRatio: one, motion: {value: 0},
        }, () => [], () => 6)
        layer.sync()
        const [, marks] = layer.object.children as Layers
        const appearance = marks.geometry.getAttribute("tissue")
        expect(appearance.getY(0)).toBeGreaterThan(1)
        const bud = {...site, nursery: false, gestation: 40}
        cells.set(3, bud)
        layer.sync({cells: [bud], freed: []})
        expect(appearance.getY(0)).toBeCloseTo(0.4)
        const cut = {...bud, open: true, hp: 2, gestation: 0}
        cells.set(3, cut)
        layer.sync({cells: [cut], freed: []})
        expect(appearance.getY(0)).toBe(0)
        expect(appearance.getX(0)).toBe(2)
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
        const [, marks, hearts] = layer.object.children as Layers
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
        expect(hearts.geometry.instanceCount).toBe(0)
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
        const [, body, hearts] = layer.object.children as Layers
        const freed = [...cells.keys()]
        cells.clear()
        layer.sync({cells: [], freed})
        expect(layer.empty).toBe(false)
        for (const i of [0, 1, 2]) expect(body.geometry.getAttribute("tissue").getX(i)).toBe(0)
        expect(hearts.geometry.getAttribute("tissue").getX(0)).toBe(0)
        time += retractionSeconds
        layer.sync({cells: [], freed: []})
        expect(layer.empty).toBe(true)
        expect(hearts.geometry.instanceCount).toBe(0)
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
        const [, body, hearts] = layer.object.children as Layers
        expect(hearts.geometry.instanceCount).toBe(1)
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
        expect(hearts.geometry.instanceCount).toBe(1)
        expect(health.getX(0)).toBe(0)
        cells.set(2, cell(2))
        layer.sync({freed: [], cells: [cell(2)]})
        expect(wound.getX(1)).toBeLessThan(0)
        time += 1
        layer.sync({freed: [], cells: []})
        expect(hearts.geometry.instanceCount).toBe(1)
        expect(health.getX(0)).toBe(3)
        cells.delete(2)
        layer.sync({freed: [2], cells: []})
        time += 1
        layer.sync({freed: [], cells: []})
        expect(hearts.geometry.instanceCount).toBe(0)
        layer.dispose()
    })
})
