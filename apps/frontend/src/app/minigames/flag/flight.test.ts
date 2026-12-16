import {describe, expect, it, vi} from "vitest"
import type {FlagMatch, FlagTick} from "../../../backends/minigames.ts"
import {Province} from "../loop/province.ts"
import {TAKEOVER_SEQ} from "../plane/oneTab.ts"
import {focusOf} from "./objectives.ts"
import {between, Flight} from "./flight.ts"
import {commandPilot, flightRules, movePilot} from "./motion.ts"
import {FlagBattle} from "./sim.ts"
import {FLAG_HZ, FLAG_RULES} from "./types.ts"

const province = new Province({
    angle: 0, originX: 0, originY: 0, aMin: -30, aMax: 30, bMin: -30, bMax: 30, largestOnly: true,
    sample: () => ({kind: 0, inside: true}),
})
const setup = {teams: ["fr", "it"], teamOf: [0, 1], rules: FLAG_RULES}
const dt = 1 / FLAG_HZ

function join(watching = false): FlagMatch {
    const {time, trail, ...state} = new FlagBattle(province, setup, 0, 3).frame()
    Object.assign(state.pilots[0], {x: -3.5, y: 0, want: 0, heading: 0})
    return {
        game: "flag", matchId: "chase", board: "earth-2", provinceId: 55, watching, pilot: 0, heard: 7,
        pilots: setup.teamOf.map((team) => ({team, accountId: String(team)})), teams: setup.teams,
        grid: {centre: {x: 0, y: 0, z: 1}, unit: 1, cells: [], x0: 0, y0: 0, cols: 1, rows: 1},
        time, trail, state, rules: FLAG_RULES,
    }
}

function tick(match: FlagMatch, number: number, ack = match.heard): FlagTick {
    return {game: "flag", time: number * dt, ack, watchers: 1, state: match.state}
}

describe("online Flag Chase", () => {
    it("matches the eastbound pickup and turn in the Go flight fixture", () => {
        const p = join().state.pilots[0]
        for (let t = 0; t < 6; t++) movePilot(province, p, FLAG_RULES, dt)
        expect(p.x).toBeCloseTo(-1.4, 12)
        commandPilot(p, Math.PI / 2, FLAG_RULES)
        const carrier = flightRules(FLAG_RULES, true, false)
        for (let t = 0; t < 4; t++) movePilot(province, p, carrier, dt)
        expect(p.heading).toBeCloseTo(4 * 6.5 * dt, 12)
        expect(p.y).toBeGreaterThan(0)
    })

    it("predicts the end of a turbo even when the last two inputs have not been acknowledged", () => {
        const match = join(), flight = new Flight(province, match, vi.fn())
        match.state.carrier = 0
        match.state.pilots[0].gustUntil = 2 * dt
        flight.receive(tick(match, 1))
        flight.step(0)
        flight.step(0)
        const x = -3.5 + 0.35 * (1.55 + 1)
        expect(flight.frame().pilots[0].x).toBeCloseTo(x)
        flight.receive(tick(match, 2))
        expect(flight.frame().pilots[0].x).toBeCloseTo(-3.5 + 0.35 * 2)
    })

    it("replays only unacknowledged steering, bounds prediction and resumes after another tab", () => {
        const match = join(), send = vi.fn()
        const flight = new Flight(province, match, send)
        flight.receive(tick(match, 1))
        flight.step(0)
        flight.step(Math.PI / 2)
        expect(send).toHaveBeenLastCalledWith({seq: 9, want: Math.PI / 2})
        flight.receive(tick(match, 2, 8))
        expect(flight.frame().pilots[0].heading).toBeCloseTo(5.2 * dt)
        expect(flight.frame().pilots[0].x).toBeCloseTo(-3.5 + 0.35 * Math.cos(5.2 * dt))
        expect(match.state.pilots[0].x).toBe(-3.5)
        for (let i = 0; i < 80; i++) flight.step(0)
        expect(flight.frame().pilots[0].x).toBeLessThanOrEqual(-3.5 + 60 * 0.35 + 1e-9)
        flight.receive(tick(match, 3, 780))
        expect(flight.frame().pilots[0]).toEqual(match.state.pilots[0])
        flight.step(1)
        expect(send).toHaveBeenLastCalledWith({seq: 781 + TAKEOVER_SEQ, want: 1})
    })

    it("discards predicted charges and tracks the other tab's acknowledgements until control returns", () => {
        const match = join(), send = vi.fn()
        match.state.pilots[0].gustCharges = 1
        const flight = new Flight(province, match, send)
        flight.receive(tick(match, 1))
        flight.step(1, "gust")
        expect(flight.frame().pilots[0].gustCharges).toBe(0)
        flight.land()
        expect(flight.frame().pilots[0]).toEqual(match.state.pilots[0])
        flight.receive(tick(match, 2, 880))
        flight.step(1, "gust")
        expect(send).toHaveBeenCalledTimes(1)
        flight.fly()
        flight.fly()
        flight.step(0)
        expect(send).toHaveBeenLastCalledWith({seq: 881 + TAKEOVER_SEQ, want: 0})
        expect(flight.frame().pilots[0].gustCharges).toBe(1)
    })

    it("restores the full ribbon on rejoin, ignores duplicate hooks and cuts cleanly on a steal", () => {
        const match = join(true), send = vi.fn()
        const flight = new Flight(province, match, send)
        const trail = [{x: 0, y: 0}, {x: 1, y: 0}, {x: 2, y: 0}]
        flight.resync({...match, time: dt, trail, state: {...match.state, carrier: 0, streak: 3, hook: trail[2], trailCount: 3}})
        const next = {...tick(match, 2), state: {...match.state, carrier: 0, streak: 4, hook: {x: 3, y: 0}, trailCount: 3}}
        expect(flight.receive(next)).toBe(true)
        expect(flight.receive(next)).toBe(false)
        expect(flight.receive(tick(match, 1))).toBe(false)
        const before = flight.frame()
        expect(before.trail).toEqual([...trail.slice(1), next.state.hook])
        const stolen = {...tick(match, 3), state: {...match.state, carrier: 1, streak: 1, hook: {x: 7, y: 3}, trailCount: 1}}
        flight.receive(stolen)
        expect(flight.frame().trail).toEqual([stolen.state.hook])
        expect(between(before, flight.frame(), 0.2)).toBe(flight.frame())
        flight.fly()
        flight.step(1.2)
        expect(send).not.toHaveBeenCalled()
    })

    it("preserves a second flag across rejoin, prediction and a steal on the other flag", () => {
        const match = join(), send = vi.fn()
        const origin = {x: 3, y: 0}, hook = {x: 4, y: 1}, next = {x: 4.5, y: 1}
        const extra = {carrier: 0, hook, trail: [origin, hook], trailCount: 2, streak: 2, safeUntil: 0, halfWidth: 1}
        match.state.additional = [extra]
        match.state.pilots[0].gustCharges = 2
        const flight = new Flight(province, match, send)
        const moved = tick(match, 1)
        moved.state = {...match.state, carrier: 1, trailCount: 1, additional: [
            {...extra, trail: [], hook: next, streak: 3, trailCount: 3},
        ]}
        expect(flight.receive(moved)).toBe(true)
        expect(flight.current.trail).toEqual([moved.state.hook])
        expect(flight.current.additional![0].trail).toEqual([origin, hook, next])
        expect(focusOf(flight.current, 0, [0, 1]).hook).toEqual(next)
        flight.step(0, "gust")
        expect(send).toHaveBeenCalledWith({seq: 8, want: 0, activate: "gust"})
        expect(flight.frame().pilots[0].gustCharges).toBe(1)
        expect(match.state.pilots[0].gustCharges).toBe(2)
        flight.resync(match)
        expect(flight.frame().additional![0].trail).toEqual([origin, hook])
        expect(flight.frame().pilots[0].gustCharges).toBe(2)
    })

    it("does not send steering during the countdown or after the final tick", () => {
        const match = join(), send = vi.fn()
        const flight = new Flight(province, {...match, time: -1}, send)
        flight.step(0)
        flight.receive(tick(match, FLAG_HZ * FLAG_RULES.roundSeconds))
        flight.step(1)
        expect(send).not.toHaveBeenCalled()
    })
})
