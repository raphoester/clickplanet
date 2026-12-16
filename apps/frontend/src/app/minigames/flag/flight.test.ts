import {describe, expect, it, vi} from "vitest"
import type {FlagMatch, FlagTick} from "../../../backends/minigames.ts"
import {Province} from "../loop/province.ts"
import {TAKEOVER_SEQ} from "../plane/oneTab.ts"
import {netStats} from "../netStats.ts"
import {focusOf} from "./objectives.ts"
import {Flight} from "./flight.ts"
import {between} from "./playback.ts"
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
    it("throws once with the spin, then rests at the hit position through a burst", () => {
        const match = join(), flight = new Flight(province, match, vi.fn())
        netStats.begin(match.matchId, true)
        try {
            flight.draw(0, dt)
            const hit = tick(match, 1)
            const pilot = {...hit.state.pilots[0], x: -1.4, spinUntil: dt + FLAG_RULES.spin}
            hit.state = {...hit.state, pilots: [pilot, hit.state.pilots[1]]}
            flight.receive(hit)
            flight.receive(hit)
            flight.receive({...hit, time: 2 * dt})
            for (let frame = 1; frame <= 12; frame++) {
                if (frame % 2 === 0) flight.receive({...hit, time: (2 + frame / 2) * dt})
                const p = flight.draw(0, dt / 2).pilots[0]
                expect(p.spinUntil).toBe(pilot.spinUntil)
                expect(p.x).toBeCloseTo(-3.5 + Math.min(frame, 6) * 0.35, 10)
            }
            flight.receive({...hit, time: 9 * dt, state: {...hit.state, pilots: [{...pilot, spinUntil: 1}, hit.state.pilots[1]]}})
            expect(netStats.finish()).toMatchObject({knocks: 2, corrections: 0})
        } finally {
            netStats.finish()
        }
    })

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

    it("uses the same match time for both steps after the server holds a gust", () => {
        const match = join()
        match.state.pilots[0].gustUntil = 2 * dt
        const flight = new Flight(province, match, vi.fn())
        flight.step(0)
        flight.step(0)
        const before = flight.frame().pilots[0]
        flight.receive(tick(match, 1))
        expect(flight.frame().pilots[0].x).toBeCloseTo(before.x)
        const caught = tick(match, 2, 9)
        caught.state = {...match.state, pilots: [before, match.state.pilots[1]]}
        flight.receive(caught)
        flight.step(0)
        expect(flight.frame().pilots[0].x).toBeCloseTo(before.x + 0.35)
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
        expect(flight.frame().pilots[0].x).toBeCloseTo(-3.5 + 60 * 0.35)
        flight.receive(tick(match, 3, 780))
        expect(flight.frame().pilots[0]).toEqual(match.state.pilots[0])
        flight.step(1)
        expect(send).toHaveBeenLastCalledWith({seq: 781 + TAKEOVER_SEQ, want: 1})
    })

    it("flies the last turn past nine commands and limits rivals to a quarter second", () => {
        const match = join(), flight = new Flight(province, match, vi.fn())
        Object.assign(match.state.pilots[1], {x: 2, y: 0, heading: 0, want: 0})
        for (let i = 0; i < 10; i++) flight.step(0)
        flight.step(Math.PI / 2)
        const frame = flight.draw(0, dt)
        expect(frame.pilots[0].heading).toBeCloseTo(FLAG_RULES.turnRate * dt)
        expect(frame.pilots[1].x).toBeCloseTo(2 + FLAG_RULES.speed * 0.25)
    })

    it("moves both pilots, the shot and the end of the ribbon on every 120 Hz frame", () => {
        const match = join()
        Object.assign(match.state.pilots[1], {x: 2, y: 0, heading: 0, want: 0})
        match.state.carrier = 1
        match.state.hook = {x: 0.45, y: 0}
        match.trail.push(match.state.hook)
        match.state.shots = [{owner: 0, x: 0, y: 0, heading: 0, until: 0.32}]
        const flight = new Flight(province, match, vi.fn())
        const original = structuredClone(flight.current)
        for (let frame = 0; frame < 20; frame++) {
            if (frame && frame % 4 === 0) flight.step(0)
            const view = flight.draw(frame % 4 / 4, 1 / 120)
            const distance = FLAG_RULES.speed * frame / 120
            expect(view.pilots[0].x).toBeCloseTo(-3.5 + distance)
            expect(view.pilots[1].x).toBeCloseTo(2 + distance)
            expect(view.hook.x).toBeCloseTo(0.45 + distance)
            expect(view.trail.at(-1)).toEqual(view.hook)
            expect(view.shots![0].x).toBeCloseTo(41 * frame / 120)
        }
        expect(flight.current).toEqual(original)
    })

    it("eases the loss of a predicted boost when the replay fills during a stall", () => {
        const match = join()
        match.state.pilots[0].gustCharges = 1
        const flight = new Flight(province, match, vi.fn())
        flight.step(0, "gust")
        for (let i = 1; i < 60; i++) flight.step(0)
        const before = flight.draw(0, dt)
        flight.step(0)
        expect(flight.frame().pilots[0].x).toBeCloseTo(-3.5 + 60 * 0.35)
        expect(flight.draw(0, 0).pilots[0].x).toBeCloseTo(before.pilots[0].x)
    })

    it("keeps a rival's spin and shots on the capped clock through a missing burst", () => {
        const match = join()
        match.state.pilots[1].spinUntil = 0.6
        match.state.shots = [{owner: 1, x: 0, y: 0, heading: 0, until: 0.32}]
        const flight = new Flight(province, match, vi.fn())
        for (let i = 0; i < 21; i++) flight.step(0)
        const view = flight.draw(0, dt)
        expect(view.pilots[1].spinUntil - view.time).toBeCloseTo(0.35)
        expect(view.shots![0].until - view.time).toBeCloseTo(0.07)
        expect(view.shots![0].x).toBeCloseTo(41 * 0.25)
        expect(flight.current.pilots[1].spinUntil).toBe(0.6)
        expect(flight.current.shots![0].until).toBe(0.32)
    })

    it("gains and loses speed as pending commands cross an existing ribbon", () => {
        const match = join()
        match.state.carrier = 1
        match.state.halfWidth = 0.95
        match.state.safeUntil = 1.5
        match.state.streak = 2
        match.state.hook = {x: -2.3, y: 0.15}
        match.trail = [{x: -2.3, y: -0.2}, match.state.hook]
        Object.assign(match.state.pilots[1], {x: -2.3, y: 1.7, heading: Math.PI / 2, want: Math.PI / 2})
        const flight = new Flight(province, match, vi.fn())
        for (let k = 0; k < 6; k++) flight.step(0)
        expect(flight.frame().pilots[0].x).toBeCloseTo(-3.5 + 0.35 * (2 + 4 * FLAG_RULES.boost))
        expect(flight.current.pilots[0].boosted).toBe(false)
    })

    it("rides the new hook but misses the tail trimmed on the same tick", () => {
        for (const tail of [false, true]) {
            const match = join()
            const streak = tail ? 10 : 1
            match.trail = Array.from({length: tail ? 9 : 1}, (_, i) => ({x: -3.15, y: tail ? 0.9 + 0.35 * i : -1.15}))
            const hook = match.trail.at(-1)!
            Object.assign(match.state, {carrier: 1, safeUntil: 1.5, streak, hook, halfWidth: 0.95, trailCount: match.trail.length})
            Object.assign(match.state.pilots[1], {x: hook.x, y: hook.y + 1.55, heading: Math.PI / 2, want: Math.PI / 2})
            const flight = new Flight(province, match, vi.fn())
            const original = structuredClone(flight.current)
            flight.step(0)
            flight.step(0)
            expect(flight.frame().pilots[0].x).toBeCloseTo(-3.15 + 0.35 * (tail ? 1 : FLAG_RULES.boost))
            expect(flight.current).toEqual(original)
        }
    })

    it("forecasts a tighter turn at a free hook without awarding a steal or ignoring a shield", () => {
        for (const shieldUntil of [0, 1]) {
            const match = join()
            const hook = {x: -3.5, y: 0}
            match.trail = [hook]
            Object.assign(match.state, {carrier: 1, streak: 1, safeUntil: 0, hook, halfWidth: 0.95})
            Object.assign(match.state.pilots[1], {x: -1.95, y: 0, heading: 0, want: 0, shieldUntil})
            const flight = new Flight(province, match, vi.fn())
            flight.step(0)
            flight.step(Math.PI / 2)
            const frame = flight.frame()
            expect(frame.pilots[0].heading).toBeCloseTo(FLAG_RULES.turnRate * dt * (shieldUntil ? 1 : 1.25))
            expect(frame.carrier).toBe(1)
            expect(frame.pilots[0].steals).toBe(0)
        }
    })

    it("keeps the drawn pilot and hook inside the wall while a correction settles", () => {
        const match = join()
        Object.assign(match.state.pilots[0], {x: 30.45, y: 0, heading: 0, want: 0})
        match.state.carrier = 0
        match.state.hook = {x: 28.9, y: 0}
        match.trail.push(match.state.hook)
        const flight = new Flight(province, match, vi.fn())
        flight.draw(0, dt)
        const pilots = match.state.pilots.map((p, i) => i ? p : {...p, x: 30.1})
        flight.receive({...tick(match, 1), state: {...match.state, pilots, trailCount: 1, hook: {x: 28.55, y: 0}}})
        for (let k = 0; k < 15; k++) {
            if (k % 2) flight.step(0)
            const frame = flight.draw(k % 2 ? 0 : 0.5, dt / 2)
            const p = frame.pilots[0]
            expect(province.tileAt(p.x, p.y)).toBeGreaterThanOrEqual(0)
            expect(province.tileAt(frame.hook.x, frame.hook.y)).toBeGreaterThanOrEqual(0)
            expect(frame.trail.at(-1)).toEqual(frame.hook)
        }
        expect(flight.current.pilots[0].x).toBe(30.1)
    })

    it("keeps the replay exact while easing corrections across a burst, including a carried flag", () => {
        const match = join()
        match.state.carrier = 0
        match.state.hook = {x: -5.05, y: 0}
        const flight = new Flight(province, match, vi.fn())
        flight.step(0)
        flight.step(0)
        const before = flight.draw(0, dt)
        const pilots = match.state.pilots.map(p => ({...p, y: p.y + 1}))
        flight.receive(tick(match, 1, 8))
        flight.receive({...tick(match, 2, 9), state: {...match.state, pilots, trailCount: 1, hook: {x: -5.05, y: 1}}})
        const view = flight.draw(0, 0)
        expect(flight.frame().pilots[0].y).toBe(1)
        expect(view.pilots).toMatchObject(before.pilots.map(({x, y}) => ({x, y})))
        expect(view.hook.x).toBeCloseTo(view.pilots[0].x - 1.55)
        expect(view.hook.y).toBeCloseTo(view.pilots[0].y)
        expect(view.trail.at(-1)).toEqual(view.hook)
        expect(flight.current.trail).toEqual([{x: -5.05, y: 1}])
        expect(flight.draw(0, 0.1).pilots[0].y).toBeCloseTo(1 - Math.exp(-1))
    })

    it("keeps a spectator's pilot inside a concave turn between two valid ticks", () => {
        const a = new Flight(province, join(true), vi.fn()).current
        const b = structuredClone(a)
        const y = province.maxY + 0.32
        Object.assign(a.pilots[0], {x: 0.36, y})
        Object.assign(b.pilots[0], {x: 0.64, y})
        expect(province.tileAt(0.36, y)).toBeGreaterThanOrEqual(0)
        expect(province.tileAt(0.64, y)).toBeGreaterThanOrEqual(0)
        expect(province.tileAt(0.5, y)).toBe(-1)
        const p = between(province, a, b, 0.5).pilots[0]
        expect(province.tileAt(p.x, p.y)).toBeGreaterThanOrEqual(0)
    })

    it("buffers spectators, interpolates a handoff and eases forward after a stalled stream", () => {
        const match = join(true), flight = new Flight(province, match, vi.fn())
        let time = 0
        for (let frame = 1; frame <= 180; frame++) {
            const now = frame / 60
            if (frame % 2 === 0 && (frame <= 90 || frame >= 108)) {
                for (let k = frame === 108 ? 46 : frame / 2; k <= frame / 2; k++) {
                    const pilots = match.state.pilots.map(p => ({...p, x: p.x + k * 0.35}))
                    const state = {...match.state, pilots, carrier: k >= 24 ? 0 : -1}
                    flight.receive({...tick(match, k), state}, now)
                }
            }
            const view = flight.draw(0, 1 / 60, now)
            expect(view.time).toBeGreaterThanOrEqual(time)
            expect(view.time - time).toBeLessThanOrEqual(1.11 / 60)
            expect(view.pilots[0].x).toBeCloseTo(-3.5 + view.time * FLAG_RULES.speed)
            expect(view.carrier).toBe(view.time >= 24 * dt ? 0 : -1)
            if (frame === 84) expect(now - view.time).toBeCloseTo(0.05)
            time = view.time
        }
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
        expect(between(province, before, flight.frame(), 0.2).carrier).toBe(0)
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
