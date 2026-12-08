import {describe, expect, it} from "vitest"
import {HeldClears, type TileLook, type Truth} from "./heldClears.ts"

const FRANCE = 1
const SPAIN = 2

function truthOf(version: number, owners: number[], shields: [number, number][] = []): Truth {
    return {owners: Uint8Array.from(owners), shields: new Map(shields), version}
}

function shownBy(truth: Truth, infected: number[] = []): (tile: number) => TileLook {
    return (tile) => ({owner: truth.owners[tile - 1], shields: truth.shields.get(tile) ?? 0, infected: infected.includes(tile)})
}

describe("HeldClears", () => {
    const before = truthOf(4, [FRANCE, FRANCE, SPAIN, SPAIN], [[4, 3]])
    const bomb = {version: 5, cleared: [1, 2, 3], struck: [{tile: 4, shields: 2}]}
    const after = truthOf(5, [0, 0, 0, SPAIN], [[4, 2]])

    it("shows the tiles a bomb changed as they were until the explosion lands", () => {
        const held = new HeldClears()
        held.hold(10.8, bomb, shownBy(before, [2]))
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
        const held = new HeldClears()
        held.hold(10.8, bomb, shownBy(before))
        held.see(after)

        expect(held.land(10.8)).toEqual([4])
        expect(held.looks().size).toBe(0)
        expect(held.land(11)).toBeUndefined()
    })

    it("gives a tile changed after the bomb to its change at once", () => {
        const held = new HeldClears()
        held.hold(10.8, bomb, shownBy(before))
        held.see(truthOf(6, [SPAIN, 0, 0, SPAIN], [[4, 1]]))

        expect([...held.looks().keys()]).toEqual([2, 3])
    })

    it("shows a change from before the bomb that is painted after the bomb came", () => {
        const held = new HeldClears()
        held.hold(10.8, bomb, shownBy(before))
        held.see(truthOf(4.5, [SPAIN, FRANCE, SPAIN, SPAIN], [[4, 3]]))
        held.see(after)

        expect(held.looks().get(1)).toEqual({owner: SPAIN, shields: 0, infected: false})
    })

    it("keeps a struck tile held while it keeps the shields the bomb left it", () => {
        const held = new HeldClears()
        held.hold(10.8, {version: 5, cleared: [], struck: [{tile: 4, shields: 0}]}, shownBy(before))
        held.see(truthOf(5, [FRANCE, FRANCE, SPAIN, SPAIN]))
        expect(held.looks().get(4)).toEqual({owner: SPAIN, shields: 3, infected: false})

        held.see(truthOf(6, [FRANCE, FRANCE, SPAIN, FRANCE]))
        expect(held.looks().has(4)).toBe(false)
    })
})
