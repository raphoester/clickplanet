import {describe, expect, it} from "vitest"
import {HeldChanges, type HeldTile, type TileLook, type Truth, visibleTiles} from "./heldChanges.ts"

const FRANCE = 1
const SPAIN = 2

function truthOf(version: number, owners: number[], shields: [number, number][] = []): Truth {
    return {owners: Uint8Array.from(owners), shields: new Map(shields), version}
}

function shownBy(truth: Truth, infected: number[] = []): (tile: number) => TileLook {
    return (tile) => ({owner: truth.owners[tile - 1], shields: truth.shields.get(tile) ?? 0, infected: infected.includes(tile)})
}

describe("HeldChanges", () => {
    const before = truthOf(4, [FRANCE, FRANCE, SPAIN, SPAIN], [[4, 3]])
    // A bomb at version 5: it blanks three tiles and strikes a shielded one, all when it lands.
    const bomb: HeldTile[] = [
        {tile: 1, at: 10.8, owner: 0, shields: 0}, {tile: 2, at: 10.8, owner: 0, shields: 0},
        {tile: 3, at: 10.8, owner: 0, shields: 0}, {tile: 4, at: 10.8, shields: 2},
    ]
    const after = truthOf(5, [0, 0, 0, SPAIN], [[4, 2]])

    it("shows the tiles a bomb changed as they were until the explosion lands", () => {
        const held = new HeldChanges()
        held.hold(5, bomb, shownBy(before, [2]))
        held.see(after)

        expect(held.looks()).toEqual(new Map([
            [1, {owner: FRANCE, shields: 0, infected: false}],
            [2, {owner: FRANCE, shields: 0, infected: true}],
            [3, {owner: SPAIN, shields: 0, infected: false}],
            [4, {owner: SPAIN, shields: 3, infected: false}],
        ]))
        expect(held.land(10.79)).toBeUndefined()
    })

    it("lets them go when it lands, and names the struck tiles", () => {
        const held = new HeldChanges()
        held.hold(5, bomb, shownBy(before))
        held.see(after)

        expect(held.land(10.8)).toEqual([4])
        expect(held.looks().size).toBe(0)
        expect(held.land(11)).toBeUndefined()
    })

    it("gives a tile changed after the bomb to its change at once", () => {
        const held = new HeldChanges()
        held.hold(5, bomb, shownBy(before))
        held.see(truthOf(6, [SPAIN, 0, 0, SPAIN], [[4, 1]]))

        expect([...held.looks().keys()]).toEqual([2, 3])
    })

    it("shows a change from before the bomb that is painted after the bomb came", () => {
        const held = new HeldChanges()
        held.hold(5, bomb, shownBy(before))
        held.see(truthOf(4.5, [SPAIN, FRANCE, SPAIN, SPAIN], [[4, 3]]))
        held.see(after)

        expect(held.looks().get(1)).toEqual({owner: SPAIN, shields: 0, infected: false})
    })

    it("keeps a struck tile held while it keeps the shields the bomb left it", () => {
        const held = new HeldChanges()
        held.hold(5, [{tile: 4, at: 10.8, shields: 0}], shownBy(before))
        held.see(truthOf(5, [FRANCE, FRANCE, SPAIN, SPAIN]))
        expect(held.looks().get(4)).toEqual({owner: SPAIN, shields: 3, infected: false})

        held.see(truthOf(6, [FRANCE, FRANCE, SPAIN, FRANCE]))
        expect(held.looks().has(4)).toBe(false)
    })

    it("shows each tile of a claim when its own time comes", () => {
        const held = new HeldChanges()
        held.hold(5, [{tile: 1, at: 10.2, owner: SPAIN, shields: 0}, {tile: 2, at: 10.4, owner: SPAIN, shields: 0}, {tile: 4, at: 10.3, shields: 2}], shownBy(before))
        held.see(truthOf(5, [SPAIN, SPAIN, SPAIN, SPAIN], [[4, 2]]))
        expect([...held.looks().keys()]).toEqual([1, 2, 4])

        expect(held.land(10.2)).toEqual([])
        expect([...held.looks().keys()]).toEqual([2, 4])
        expect(held.land(10.3)).toEqual([4])
        expect(held.land(10.35)).toBeUndefined()
        expect(held.land(10.4)).toEqual([])
        expect(held.looks().size).toBe(0)
    })

    it("lets go of every tile when it is cleared", () => {
        const held = new HeldChanges()
        held.hold(5, bomb, shownBy(before))
        held.clear()

        expect(held.looks().size).toBe(0)
        expect(held.land(11)).toBeUndefined()
    })

    it("gives a taken tile that changed hands again to its change at once", () => {
        const held = new HeldChanges()
        held.hold(5, [{tile: 1, at: 10.2, owner: SPAIN, shields: 0}, {tile: 2, at: 10.4, owner: SPAIN, shields: 0}], shownBy(before))
        held.see(truthOf(6, [SPAIN, FRANCE, SPAIN, SPAIN]))

        expect([...held.looks().keys()]).toEqual([1])
    })
})

describe("visibleTiles", () => {
    const truth = truthOf(5, [FRANCE, SPAIN], [[2, 1]])
    const infected = new Set([1])

    it("shares all three layers while no effect holds a tile", () => {
        const tiles = visibleTiles(truth, infected, new Map(), new Map())
        expect(tiles.owners).toBe(truth.owners)
        expect(tiles.shields).toBe(truth.shields)
        expect(tiles.infected).toBe(infected)
    })

    it("draws held claims over blasts without changing the state the server sent", () => {
        const blast = new Map([[2, {owner: FRANCE, shields: 3, infected: true}]])
        const claim = new Map([[2, {owner: 0, shields: 0, infected: false}]])
        const tiles = visibleTiles(truth, infected, blast, claim)
        expect([...tiles.owners]).toEqual([FRANCE, 0])
        expect(tiles.shields.size).toBe(0)
        expect([...tiles.infected]).toEqual([1])
        expect(truth.owners[1]).toBe(SPAIN)
        expect(truth.shields.get(2)).toBe(1)
        expect([...infected]).toEqual([1])
    })
})
