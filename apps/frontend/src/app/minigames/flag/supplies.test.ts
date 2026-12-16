import {describe, expect, it, vi} from "vitest"
import {Province} from "../loop/province.ts"
import {spend} from "./charges.ts"
import {AutoFire} from "./autoFire.ts"
import {Gusts, Supplies} from "./drops.ts"
import {between} from "./playback.ts"
import {FlagBattle} from "./sim.ts"
import {BONUS_CAPACITY, FLAG_HZ, FLAG_RULES, type FlagFrame, type FlagPilot} from "./types.ts"

const province = new Province({
    angle: 0, originX: 0, originY: 0, aMin: -45, aMax: 45, bMin: -45, bMax: 45, largestOnly: true,
    sample: () => ({kind: 0, inside: true}),
})
const setup = {teams: ["fr", "it", "es"], teamOf: [0, 0, 1, 1, 2, 2], rules: FLAG_RULES}
const order = [0, 1, 2, 3, 4, 5]

function eastbound(): FlagFrame {
    const f = new FlagBattle(province, setup, -1, 8).frame()
    f.carrier = 0
    f.time = 1
    f.pilots = [4, 0, 8, 24, 25, 28].map((x): FlagPilot => ({
        x, y: 0, heading: 0, want: 0, side: 0, boosted: false, interceptions: 0, steals: 0, spinUntil: 0,
    }))
    return f
}

describe("Flag Chase side pickups", () => {
    it("places opposite pickups, changes the offer across waves and keeps it through a steal", () => {
        const drops = new Supplies(province, () => 0.5)
        const f = eastbound()
        drops.update(f, 30, order)
        drops.update(f, 48, order)
        expect(f.shields).toHaveLength(2)
        expect(f.shields![0].y * f.shields![1].y).toBeLessThan(0)
        expect(f.volley).toBeUndefined()
        drops.update(f, 156, order)
        expect(f.shields).toHaveLength(1)
        const bonus = f.volley!
        expect(bonus).toBeDefined()
        f.carrier = 2
        drops.update(f, 157, order)
        expect(f.volley).toEqual(bonus)
        Object.assign(f.pilots[2], bonus)
        f.time = 158 / FLAG_HZ
        drops.update(f, 158, order)
        expect(f.pilots[2].fireUntil).toBeUndefined()
        expect(f.pilots[2]).toMatchObject({pickupTick: 158, pickupKind: "fire", fireCharges: 1})
        expect(f.volley).toBeUndefined()
        Object.assign(f.pilots[2], f.shields![0])
        drops.update(f, 159, order)
        expect(f.pilots[2]).toMatchObject({pickupTick: 159, pickupKind: "shield", shieldCharges: 1, fireCharges: 1})
        expect(f.pilots[2].fireUntil).toBeUndefined()
        expect(f.shields).toHaveLength(0)
    })

    it("lets a chaser store lightning and another shot without changing active effects", () => {
        const f = eastbound(), p = f.pilots[1]
        p.shieldUntil = p.fireUntil = 5
        f.gust = {x: 0, y: 0}
        new Gusts(province, () => 0).update(f, 30, order)
        expect(f.gust).toBeUndefined()
        expect(p).toMatchObject({pickupTick: 30, pickupKind: "gust", gustCharges: 1})
        f.volley = {x: 0, y: 0}
        new Supplies(province, () => 0).update(f, 31, order)
        expect(p.fireUntil).toBe(5)
        expect(p.fireCharges).toBe(1)
        expect(p.shieldUntil).toBe(5)
        expect(f.volley).toBeUndefined()
    })

    it.each(["gust", "shield", "fire"] as const)("stores %s even for a carrier and skips full inventories", kind => {
        const f = eastbound(), p = f.pilots[0]
        const drops = new Supplies(province, () => 0)
        const gusts = new Gusts(province, () => 0)
        const collect = (tick: number) => {
            const point = {x: p.x, y: p.y}
            if (kind === "gust") {
                f.gust = point
                gusts.update(f, tick, order)
            } else {
                if (kind === "fire") f.volley = point
                else f.shields = [point]
                drops.update(f, tick, order)
            }
        }
        const cap = BONUS_CAPACITY[kind]
        for (let n = 0; n < cap; n++) collect(30 + n)
        expect(p[`${kind}Charges`]).toBe(cap)
        expect(p[`${kind}Until`]).toBeUndefined()
        f.pilots[1].x = p.x + 0.1
        collect(38)
        expect(p.pickupTick).toBe(29 + cap)
        expect(f.pilots[1][`${kind}Charges`]).toBe(1)
        p.spinUntil = 2
        spend(p, kind, 1)
        expect(p[`${kind}Charges`]).toBe(cap)
        spend(p, kind, 2)
        const until = p[`${kind}Until`]!
        expect(until).toBeCloseTo(2 + {gust: 1.2, shield: 6, fire: 5}[kind])
        spend(p, kind, until - 1 / FLAG_HZ)
        expect(p[`${kind}Charges`]).toBe(cap - 1)
        spend(p, kind, until)
        expect(p[`${kind}Charges`]).toBe(cap - 2)
    })

    it("lets the carrier fire but never target its own team", () => {
        const f = eastbound()
        f.pilots[0].fireUntil = 4
        f.pilots[1].x = 6
        const fire = new AutoFire(setup)
        fire.launch(f, 30)
        expect(f.shots?.[0].owner).toBe(0)
        const knock = vi.fn()
        fire.advance(f, 31, knock)
        fire.advance(f, 32, knock)
        expect(knock).toHaveBeenCalledWith(2, 1, 0)
    })

    it("fires forward, never at the carrier, and smoothly animates a shot without moving the previous frame", () => {
        const f = eastbound(), fire = new AutoFire(setup)
        f.pilots[1].fireUntil = 6
        f.pilots[2].x = -8
        fire.launch(f, 30)
        expect(f.shots).toBeUndefined()
        f.pilots[2].x = 8
        fire.launch(f, 31)
        const previous = {...f}
        const knock = vi.fn((i: number) => { f.pilots[i].spinUntil = 2 })
        fire.advance(f, 32, knock)
        expect(previous.shots![0].x).toBeCloseTo(1.2)
        expect(between(province, previous, f, 0.5).shots![0].x).toBeCloseTo(1.2 + 41 / FLAG_HZ / 2)
        for (let tick = 33; tick < 39; tick++) fire.advance(f, tick, knock)
        expect(knock).toHaveBeenCalledOnce()
        expect(knock).toHaveBeenCalledWith(2, 1, 0)
        expect(f.pilots[1].interceptions).toBe(1)
        expect(f.scores[0].interceptions).toBe(1)
    })

    it("does not hit a new carrier or a recovering pilot, even with a shot in flight", () => {
        const f = eastbound(), fire = new AutoFire(setup)
        const knock = vi.fn()
        f.pilots[1].fireUntil = 6
        fire.launch(f, 30)
        f.carrier = 2
        Object.assign(f.pilots[4], {x: 5, spinUntil: 0.8})
        for (let tick = 31; tick <= 40; tick++) {
            f.time = tick / FLAG_HZ
            fire.advance(f, tick, knock)
        }
        expect(knock).not.toHaveBeenCalled()
        expect(f.shots).toHaveLength(0)
        f.time = 6
        fire.launch(f, 180)
        expect(f.shots).toHaveLength(0)
    })

    it("keeps all sixteen pilots eligible for supplies, with single-use shields and an immune carrier", () => {
        const teams = ["fr", "it", "br", "es"]
        const teamOf = teams.flatMap((_, i) => Array<number>(4).fill(i))
        const b = new FlagBattle(province, {teams, teamOf, rules: FLAG_RULES}, -1, 22)
        let prev = b.frame(), hits = 0, shots = 0, broken = 0
        for (let i = 0; i < 60 * FLAG_HZ; i++) {
            b.step()
            const f = b.frame()
            if (f.carrier >= 0) {
                const carrier = f.pilots[f.carrier]
                if (carrier.spinUntil > f.time) throw Error("carrier effect")
            }
            f.pilots.forEach((p, j) => {
                if ((prev.pilots[j].shieldUntil ?? 0) > f.time && !p.shieldUntil && j !== f.carrier) broken++
                if ((p.fireUntil ?? 0) > f.time && !(prev.pilots[j].fireUntil! > prev.time)) hits++
            })
            if (f.shots?.length) shots++
            prev = f
        }
        expect(Math.min(hits, shots, broken)).toBeGreaterThan(0)
    })
})
