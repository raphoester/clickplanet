import {describe, expect, it} from "vitest"
import {Dogfight, type Events} from "./dogfight.ts"
import type {Province} from "./province.ts"
import {tuningOf} from "./tuning.ts"

const rules = {speed: 12, turnRate: 4.4, bombRadius: 4, bombs: 4, reload: 1.5, roundSeconds: 120, loopRecharge: 5, knockout: 6}

function duel(): Dogfight {
    const province = {minX: -1000, maxX: 1000, minY: -1000, maxY: 1000} as Province
    const quiet = new Proxy({}, {get: () => () => undefined}) as Events
    const dogfight = new Dogfight(province, ["fr", "de"], [1, 2], tuningOf(rules), quiet, {owner: new Uint8Array(0), forts: [], pads: []})
    Object.assign(dogfight.player, {alive: true, x: 0, y: 0, heading: 0, want: 0})
    return dogfight
}

describe("Dogfight", () => {
    it("turns at the turn rate on a steer 170° away and never loops", () => {
        const dogfight = duel()
        const me = dogfight.player
        const want = 170 * Math.PI / 180
        expect(dogfight.loopReady(me)).toBe(true)

        dogfight.command(me, {seq: 1, steers: [want], loop: false, bombs: 0, view: 0})
        dogfight.advance(me, 0.1)

        expect(dogfight.looping(me)).toBe(false)
        expect(me.heading).toBeCloseTo(rules.turnRate * 0.1, 6)
        for (let k = 0; k < 120; k++) dogfight.advance(me, 1 / 120)
        expect(dogfight.looping(me)).toBe(false)
        expect(me.heading).toBeCloseTo(want, 6)
    })

    it("loops on the Loop command", () => {
        const dogfight = duel()
        const me = dogfight.player

        dogfight.command(me, {seq: 1, steers: [], loop: true, bombs: 0, view: 0})

        expect(dogfight.looping(me)).toBe(true)
        expect(Math.abs(me.loopTo)).toBeCloseTo(Math.PI, 6)
    })
})
