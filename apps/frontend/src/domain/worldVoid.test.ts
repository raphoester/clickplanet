import {describe, expect, it} from "vitest"
import type {VoidCell, VoidPatch} from "../backends/backend.ts"
import {MapClock} from "./mapClock.ts"
import {eruptionZoom, sameVoidStatus, WorldVoid} from "./worldVoid.ts"

const version = (seq: number) => ({epoch: 4, seq})
const cell = (tileId: number, hp = 3): VoidCell => ({
    tileId, hp, contracting: false, born: 3, open: true, source: 2, core: 0, energyCapacity: 0, gestation: 0, dying: 0,
})
const patch = (seq: number, data: Partial<VoidPatch> = {}): VoidPatch => ({
    version: version(seq), opening: version(3), area: 8, hearts: 1, remainingBeats: 0, origin: 2,
    paused: false, cells: [], freed: [], ...data,
})
const range = {start: 1, end: 10}

describe("world invasion on a map assembled from separate batches", () => {
    it("allows only new adjacent land for the pledged opening while the server offers room", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const opening = version(3)
        const support = {opening, cost: 4, left: 2}
        const advance = () => !v.advanceBlock(3, opening, [1, 2])
        expect(advance()).toBe(false)
        v.apply(patch(3, {support, cells: [cell(2)]}))
        const live = v.inspect()
        expect(live?.support).toEqual(support)
        expect(advance()).toBe(true)
        expect(v.advanceBlock(2, opening, [2])).toBe("covered")
        expect(v.advanceBlock(4, opening, [5, 6])).toBe("detached")
        expect(v.advanceBlock(3, version(1), [2])).toBe("wait")
        expect(v.advanceBlock(3, {...opening, epoch: 5}, [2])).toBe("wait")
        let seq = 3
        for (const change of [{paused: true}, {remainingBeats: 10}, {hearts: 0}, {support: undefined},
            {support: {...support, left: 0}}]) {
            v.apply(patch(++seq, {support, ...change}))
            expect(advance()).toBe(false)
            expect(sameVoidStatus(live, v.inspect())).toBe(false)
        }
        v.apply(patch(++seq, {support, freed: [2]}))
        expect(advance()).toBe(false)
    })

    it("reopens after the shared allowance refills, including when a denial arrives late", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const opening = version(3)
        const support = {opening, cost: 4, left: 1}
        v.apply(patch(3, {support, cells: [cell(2)]}))
        const limit = patch(4, {support: {...support, left: 0}})
        v.acceptAdvance(limit)
        expect(v.advanceBlock(3, opening, [2])).toBe("limit")
        v.apply(patch(5, {support}))
        v.acceptAdvance(limit)
        expect(v.advanceBlock(3, opening, [2])).toBeUndefined()
    })

    it("lets a second tap extend a confirmed tile before its stream echo, without reviving it after a liberation", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const opening = version(3)
        const support = {opening, cost: 4, left: 3}
        v.apply(patch(3, {support, cells: [cell(2)]}))
        const next = () => v.advanceBlock(4, opening, [3, 5])
        expect(next()).toBe("detached")
        const reply = patch(5, {support: {...support, left: 2}, cells: [cell(3)]})
        expect(v.acceptAdvance(reply)).toBe(true)
        expect(next()).toBeUndefined()
        v.apply(patch(4, {support, cells: [cell(9)]}))
        v.apply(reply)
        expect(v.head?.support?.left).toBe(2)
        expect(v.cells.size).toBe(3)
        v.apply(patch(6, {support, freed: [3]}))
        v.acceptAdvance(reply)
        expect(next()).toBe("detached")
        expect(v.head?.support?.left).toBe(3)
    })

    it("repairs only the reported edge on a refused tap, and ignores replies from another invasion", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const opening = version(3)
        const support = {opening, cost: 4, left: 2}
        v.apply(patch(3, {support, cells: [cell(2), cell(3), cell(7)]}))
        expect(v.acceptAdvance(patch(6, {support, freed: [2, 3], cells: [cell(4)]}))).toBe(true)
        expect([...v.cells.keys()]).toEqual([7, 4])
        v.apply(patch(5, {support, cells: [cell(2)]}))
        expect(v.cells.has(2)).toBe(false)
        expect(v.acceptAdvance(patch(8, {opening: version(1), cells: [cell(6)]}))).toBe(false)
        expect(v.acceptAdvance(patch(8, {opening: {...opening, epoch: 2}}))).toBe(false)
        expect([...v.cells.keys()]).toEqual([7, 4])
        v.reset()
        expect(v.acceptAdvance(patch(7, {support}))).toBe(false)
        expect(v.head).toBeUndefined()
    })

    it("refreshes a held tooltip when only its intent, incoming aid or supplied area changes", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const heart = {...cell(2, 144), core: 2, open: false, energyCapacity: 144}
        v.apply(patch(3, {cells: [heart]}))
        const press = {spot: 2, point: {x: 4, y: 1}, touch: true}
        const initial = v.inspect(press)!
        expect(sameVoidStatus(initial, v.inspect(press))).toBe(true)
        let seq = 3
        for (const field of ["budding", "seeding", "levelHeld"] as const) {
            v.apply(patch(++seq, {cells: [{...heart, [field]: true}]}))
            expect(sameVoidStatus(initial, v.inspect(press))).toBe(false)
        }
        for (const field of ["level", "nextLevelTiles", "levelProgress", "nextLevelBeats"] as const) {
            v.apply(patch(++seq, {cells: [{...heart, [field]: 3}]}))
            expect(v.inspect(press)?.[field]).toBe(3)
            expect(sameVoidStatus(initial, v.inspect(press))).toBe(false)
        }
        const receiver = {...heart, aidFrom: 3}
        v.apply(patch(++seq, {cells: [receiver, {...cell(3, 83), core: 3, level: 4}]}))
        const fed = v.inspect(press)!
        expect(fed.aid).toEqual({from: 3, remote: false})
        expect(sameVoidStatus(initial, fed)).toBe(false)
        expect(sameVoidStatus(fed, v.inspect(press))).toBe(true)
        v.apply(patch(++seq, {cells: [{...receiver, remoteAid: true}]}))
        expect(sameVoidStatus(fed, v.inspect(press))).toBe(false)
        v.apply(patch(++seq, {freed: [3]}))
        expect(v.inspect(press)?.aid).toBeUndefined()
        expect(sameVoidStatus({...initial, supplied: 75}, {...initial, supplied: 74})).toBe(false)
        expect(sameVoidStatus(initial, v.inspect())).toBe(false)
        expect(sameVoidStatus(v.inspect(), v.inspect())).toBe(true)
        expect(sameVoidStatus(initial, undefined)).toBe(false)
    })

    it("updates the inspected heart on header-only changes without refreshing the closed HUD", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const press = {spot: 1, touch: true, point: {x: 100, y: 120}}
        const seedWindow = {minimumTiles: 37, colonyTiles: 37, journeyBeats: 18, waitBeats: 0, suspended: false, chargingTile: 1}
        const migration = {fromTile: 1, toTile: 8, remainingBeats: 18, flightBeats: 6, held: false}
        v.apply(patch(4, {seedWindow, cells: [{...cell(1), core: 1, level: 5}, {...cell(2), core: 2, level: 5}]}))
        const selected = v.inspect(press)
        const closed = v.inspect()
        expect(selected).toMatchObject({seedMinimum: 37, colonyTiles: 37, journeyBeats: 18, otherSeeding: false})
        expect(sameVoidStatus(selected, {...selected!, colonyTiles: 19})).toBe(false)
        expect(v.status(2)?.otherSeeding).toBe(true)
        v.apply(patch(5, {seedWindow: {...seedWindow, chargingTile: 0}, migration}))
        expect(sameVoidStatus(selected, v.inspect(press))).toBe(false)
        expect(sameVoidStatus(closed, v.inspect())).toBe(true)
        expect(v.status(2)).toMatchObject({arrivalBeats: 18, migrating: false, otherSeeding: true})
        const flight = v.inspect(press)
        const group = {...seedWindow, movingHearts: 10, colonyTiles: 190}
        v.apply(patch(6, {seedWindow: group, migration: {...migration, remainingBeats: 17}}))
        expect(sameVoidStatus(flight, v.inspect(press))).toBe(false)
        const sponsor = v.inspect(press)
        expect(sponsor).toMatchObject({movingHearts: 10, colonyTiles: 190})
        expect(sameVoidStatus(sponsor, {...sponsor!, movingHearts: undefined})).toBe(false)
        expect(v.status(2)?.movingHearts).toBeUndefined()
        expect(v.status(2)?.colonyTiles).toBeUndefined()
        v.apply(patch(7, {seedWindow, migration: {...migration, held: true}}))
        expect(v.inspect(press)?.seedHeld).toBe(true)
        v.apply(patch(8, {seedWindow: {...seedWindow, chargingTile: 0, waitBeats: 40}}))
        expect(v.inspect(press)?.arrivalBeats).toBeUndefined()
        expect(v.inspect(press)?.seedWait).toBe(40)
        expect(v.inspect(press)?.landed).toBe(false)
        const cooldown = {...seedWindow, chargingTile: 0, waitBeats: 60}
        v.apply(patch(9, {seedWindow: {...group, ...cooldown, colonyTiles: 190, landedFrom: 1}}))
        const landed = v.inspect(press)
        expect(landed?.landed).toBe(true)
        expect(landed?.movingHearts).toBe(10)
        expect(v.status(2)?.landed).toBe(false)
        v.apply(patch(10, {seedWindow: cooldown}))
        expect(sameVoidStatus(landed, v.inspect(press))).toBe(false)
        expect(v.inspect(press)?.landed).toBe(false)
        expect(v.inspect(press)?.movingHearts).toBeUndefined()
        expect(sameVoidStatus(closed, v.inspect())).toBe(true)
    })

    it("shows a collective journey on its level-two departure heart until the landing clears", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const seedWindow = {minimumTiles: 37, colonyTiles: 190, movingHearts: 10, journeyBeats: 18, waitBeats: 0,
            suspended: false, chargingTile: 1}
        const migration = {fromTile: 1, toTile: 8, remainingBeats: 3, flightBeats: 6, held: false}
        v.apply(patch(4, {seedWindow, migration, cells: [{...cell(1), core: 1, level: 2}, {...cell(2), core: 2, level: 2}]}))
        expect(v.status(1)).toMatchObject({level: 2, movingHearts: 10, colonyTiles: 190, journeyBeats: 18,
            arrivalBeats: 3, seedMinimum: undefined})
        expect(v.status(2)?.movingHearts).toBeUndefined()
        v.apply(patch(5, {seedWindow: {...seedWindow, chargingTile: 0, landedFrom: 1}}))
        expect(v.status(1)).toMatchObject({landed: true, movingHearts: 10})
        v.apply(patch(6, {seedWindow: {...seedWindow, movingHearts: 0, chargingTile: 0}}))
        expect(v.status(1)?.movingHearts).toBeUndefined()
        expect(v.status(1)?.seedMinimum).toBeUndefined()
    })

    it("tracks a migration from a single front without stopping play or resurrecting a stale flight", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const positions = new Float32Array([1,0,0, 0,1,0, -1,0,0, -1,0.01,0])
        const migration = {fromTile: 1, toTile: 3, remainingBeats: 18, flightBeats: 6, held: false}
        v.apply(patch(4, {migration, cells: [{...cell(1), core: 1, open: false}, cell(2)]}))
        expect(v.status(1)?.migrating).toBe(false)
        expect(v.status(2)?.migrating).toBe(false)
        expect(v.visit(positions)).toEqual({tile: 1, across: 3})
        const flying = patch(5, {migration: {...migration, remainingBeats: 5}})
        v.apply(flying)
        expect(v.status(1)?.migrating).toBe(true)
        expect(v.visit(positions)).toEqual({tile: 1, across: 3})
        expect(v.target(2)).toEqual({opening: version(3), born: 3})
        expect(v.target(3)).toBeUndefined()
        v.apply(patch(6, {cells: [{...cell(1, 72), core: 1, open: false},
            {...cell(3, 108), core: 3, open: false}, cell(4)], colonies: [2, 3]}))
        v.read({range, version: version(5), worldVoid: {...flying, cells: [cell(1), cell(2)]}})
        expect(v.head?.migration).toBeUndefined()
        expect(v.target(1)).toBeUndefined()
        expect(v.status(1)).toMatchObject({hits: 72, migrating: false})
        expect(v.status(3)?.hits).toBe(108)
        expect(v.visit(positions)).toEqual({tile: 4})
        expect(v.visit(positions)).toEqual({tile: 2})
        v.apply(patch(7, {freed: [3, 4], colonies: [2]}))
        expect(v.visit(positions)).toEqual({tile: 2})
    })

    it("frames the spore and then alternates live fronts, even when a centre has been lost", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const positions = new Float32Array([1, 0, 0, 0, 1, 0, 0.99, 0.01, 0, 0.01, 0.99, 0])
        v.apply(patch(4, {origin: 1, spore: 2, remainingBeats: 9, sporeInBeats: 3, cells: [cell(1)]}))
        expect(v.visit(positions)).toEqual({tile: 1, across: 2})
        expect(v.target(1)).toBeUndefined()
        v.apply(patch(5, {origin: 1, spore: 2, counterattackBeats: 20, cells: [cell(4), cell(3)], freed: [1]}))
        expect(v.head?.counterattackBeats).toBe(20)
        expect(v.visit(positions)?.tile).toBe(3)
        expect(v.visit(positions)?.tile).toBe(4)
        expect(v.target(4)).toBeDefined()
        v.apply(patch(6, {origin: 1, spore: 2, freed: [3]}))
        expect(v.visit(positions)?.tile).toBe(4)
        v.apply(patch(7, {area: 0}))
        expect(v.visit(positions)).toBeUndefined()
    })

    it("visits five fronts in order, skipping defeated colonies and closed targets", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const positions = new Float32Array([1,0,0, 0,1,0, -1,0,0, 0,-1,0, 0,0,1])
        const sites = {origin: 1, spore: 2, extraSpores: [3, 4, 5]}
        v.apply(patch(4, {...sites, remainingBeats: 9, sporeInBeats: 3, cells: [cell(1)]}))
        for (const across of [2, 3, 4, 5]) expect(v.visit(positions)).toEqual({tile: 1, across})
        v.apply(patch(5, {...sites, cells: [5, 3, 2, 4].map(id => cell(id))}))
        for (const tile of [1, 2, 3, 4, 5]) expect(v.visit(positions)).toEqual({tile})
        v.apply(patch(6, {...sites, cells: [{...cell(3), open: false}], freed: [1, 4]}))
        for (const tile of [2, 5, 2]) expect(v.visit(positions)).toEqual({tile})
    })

    it("frames both sides of the protected wave clear of the HUD in portrait and landscape", () => {
        for (const [width, height] of [[320, 568], [390, 844], [1152, 740]]) {
            for (const spacing of [0.002, 0.004]) {
                const zoom = eruptionZoom(width, height, spacing)
                const projected = height * zoom * 18 * spacing
                expect(projected).toBeLessThan(width)
                expect(projected).toBeLessThan(height * 0.65)
                expect(projected).toBeGreaterThan(Math.min(width, height) * 0.6)
            }
        }
    })

    it("keeps live hits, removals and routes over a late range", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const routes = [{fromTile: 4, toTile: 11, remaining: 3}]
        v.apply(patch(18, {cells: [cell(1, 1)], freed: [2], routes}))
        v.read({range, version: version(16), worldVoid: patch(16, {cells: [cell(1), cell(2), cell(3)], routes: []})})
        expect(v.cells.get(1)?.hp).toBe(1)
        expect(v.cells.has(2)).toBe(false)
        expect(v.cells.has(3)).toBe(true)
        expect(v.routes).toEqual(routes)
        expect(v.target(1)).toEqual({opening: version(3), born: 3})
        v.read({range, version: version(21), worldVoid: patch(21, {cells: [cell(2)], routes: []})})
        expect([...v.cells.keys()]).toEqual([2])
        expect(v.routes).toEqual([])
        v.apply(patch(20, {cells: [cell(1)]}))
        expect(v.cells.has(1)).toBe(false)
    })

    it("accepts a slower second range without rewinding the control state", () => {
        const v = new WorldVoid(new MapClock(), 10)
        v.read({range, version: version(19), worldVoid: patch(19, {cells: [cell(1)], paused: true})})
        v.read({range: {start: 11, end: 20}, version: version(15), worldVoid: patch(15, {cells: [cell(15)]})})
        expect(v.cells.size).toBe(2)
        expect(v.target(15)).toBeUndefined()
        v.apply(patch(21, {cells: [{...cell(15), open: false}]}))
        expect(v.target(15)).toBeUndefined()
        expect(v.target(1)).toBeDefined()
    })

    it("finds a live edge after the epicentre falls and uses energy as the exact hit count", () => {
        const v = new WorldVoid(new MapClock(), 10)
        v.apply(patch(12, {origin: 3, cells: [{...cell(7), core: 7, open: false, energyCapacity: 36}, {...cell(6, 21), core: 6, energyCapacity: 144}, cell(8)]}))
        expect(v.focus()).toBe(6)
        expect(v.status(6)?.hits).toBe(21)
        expect(v.status(7)?.hits).toBe(3)
        expect(v.target(7)).toBeUndefined()
        expect(v.status(7)?.sealedHeart).toBe(true)
        expect(v.status(6)?.sealedHeart).toBe(false)
        v.apply(patch(13, {origin: 3, freed: [6]}))
        expect(v.focus()).toBe(8)
        expect(v.status(6)?.hits).toBeUndefined()
        v.apply(patch(14, {area: 0}))
        expect(v.focus()).toBeUndefined()
    })

    it("inspects only a pressed heart, including through a live exposure change", () => {
        const v = new WorldVoid(new MapClock(), 10)
        const tip = {spot: 7, touch: false, point: {x: 155, y: 190}}
        const heart = {...cell(7, 11), core: 7, open: false, energyCapacity: 36}
        v.apply(patch(18, {cells: [heart, {...cell(6), core: 7}, cell(8)]}))
        expect(v.inspect()?.pressedHeart).toBeUndefined()
        for (const spot of [6, 8, 9]) expect(v.inspect({...tip, spot})?.pressedHeart).toBeUndefined()
        expect(v.inspect(tip)).toMatchObject({pressedHeart: tip, sealedHeart: true, energyCapacity: 36, hits: 11})
        expect(v.target(7)).toBeUndefined()
        v.apply(patch(19, {cells: [{...heart, hp: 51, energyCapacity: 144, contracting: true}]}))
        expect(v.inspect(tip)).toMatchObject({pressedHeart: tip, sealedHeart: true, contracting: true, energyCapacity: 144, hits: 51})
        v.apply(patch(20, {cells: [{...heart, open: true, hp: 10, energyCapacity: 144}]}))
        expect(v.inspect(tip)).toMatchObject({pressedHeart: tip, sealedHeart: false, contracting: false, energyCapacity: 144, hits: 10})
        expect(v.target(7)).toBeDefined()
        v.apply(patch(21, {freed: [7]}))
        expect(v.inspect(tip)?.pressedHeart).toBeUndefined()
    })

    it("discards stopped overlays and old epochs even on cached answers", () => {
        const clock = new MapClock()
        const v = new WorldVoid(clock, 10)
        v.apply(patch(10, {cells: [cell(1)]}))
        v.read({range, version: version(5)})
        expect(v.head?.area).toBe(8)
        v.apply(patch(11, {area: 0}))
        v.read({range, version: version(10), worldVoid: patch(10, {cells: [cell(1)]})})
        expect(v.head).toBeUndefined()
        expect(v.cells.size).toBe(0)
        v.apply(patch(15, {opening: version(15), cells: [cell(2)], remainingBeats: 9}))
        expect(v.target(2)).toBeUndefined()
        clock.opened({epoch: 5, seq: 0})
        v.reset()
        expect(v.apply(patch(16, {cells: [cell(2)]}))).toBe(false)
        expect(v.cells.size).toBe(0)
    })
})
