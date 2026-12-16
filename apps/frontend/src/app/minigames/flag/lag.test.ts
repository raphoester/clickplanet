import {expect, it} from "vitest"
import type {FlagCommand, FlagMatch, FlagTick} from "../../../backends/minigames.ts"
import {Province} from "../loop/province.ts"
import {Flight} from "./flight.ts"
import {FlagBattle} from "./sim.ts"
import {FLAG_HZ, FLAG_RULES, type FlagFrame, type Point} from "./types.ts"

const province = new Province({
    angle: 0, originX: 0, originY: 0, aMin: -30, aMax: 30, bMin: -30, bMax: 30, largestOnly: true,
    sample: () => ({kind: 0, inside: true}),
})
const setup = {teams: ["fr", "it"], teamOf: [0, 0, 1, 1], rules: FLAG_RULES}
const distance = (a: Point, b: Point) => Math.hypot(a.x - b.x, a.y - b.y)

function measure(rtt: number, stalledRival = false) {
    let seed = 123
    const random = () => (seed = Math.imul(seed, 1664525) + 1013904223 >>> 0) / 2 ** 32
    const transit = () => Math.max(0, rtt / 2 + 60 * random() - 30)
    const battle = new FlagBattle(province, setup, 0, 3)
    let server = battle.frame()
    const {time, trail, ...state} = server
    const match: FlagMatch = {
        game: "flag", matchId: "chase", board: "earth-2", provinceId: 55, watching: false, pilot: 0, heard: 0,
        pilots: setup.teamOf.map((team, i) => ({team, accountId: String(i)})), teams: setup.teams,
        grid: {centre: {x: 0, y: 0, z: 1}, unit: 1, cells: [], x0: 0, y0: 0, cols: 1, rows: 1},
        time, trail, state, rules: FLAG_RULES,
    }
    const ticks: {at: number, tick: FlagTick}[] = []
    const inputs: {at: number, command: FlagCommand, view: FlagFrame}[] = []
    const flight = new Flight(province, match, command => inputs.push({at: Infinity, command, view}))
    let outside = 0
    let view = flight.current, ack = 0, still = 0, moving = 0
    const own: number[] = [], rivals: number[] = [], contact: number[] = [], travel: number[] = []
    const rivalPath = [server.pilots[2]]
    const holdStart = FLAG_HZ / 2, holdTicks = 0.3 * FLAG_HZ
    const fps = 2 * FLAG_HZ
    const enemies = [2, 3]
    for (let frame = 1; frame <= (stalledRival ? 1.5 : 60) * fps; frame++) {
        const now = 1000 * frame / fps
        const step = frame % 2 === 0
        if (step) {
            const input = inputs[0]?.at <= now ? inputs.shift() : undefined
            battle.step(input?.command.want)
            server = battle.frame()
            if (stalledRival) {
                rivalPath.push(server.pilots[2])
                const tick = frame / 2
                const sinceHold = tick - holdStart
                const debt = Math.max(0, Math.min(sinceHold, 2 * holdTicks - sinceHold))
                server.pilots[2] = rivalPath[tick - debt]
            }
            if (input) {
                ack = input.command.seq
                for (const i of enemies) contact.push(distance(input.view.pilots[i], server.pilots[i]))
            }
            const at = now + transit() + (random() < 0.01 ? 100 : 0)
            const stall = at % 10000 - 5000
            ticks.push({at: stall >= 0 && stall < 300 ? at + 300 - stall : at,
                tick: {game: "flag", time: server.time, ack, watchers: 0, state: server}})
        }
        while (ticks.length && ticks[0].at <= now) flight.receive(ticks.shift()!.tick, now / 1000)
        if (step) flight.step(state.pilots[0].heading + Math.max(0, now / 1000 - 1.6) * 1.25)
        if (frame % 4 === 0) {
            const arrival = now + transit()
            for (const input of inputs.slice(-2)) input.at = arrival
        }
        const next = flight.draw(frame % 2 / 2, 1 / fps, now / 1000)
        if (stalledRival && frame >= holdStart * 2) {
            const p = view.pilots[2], q = next.pilots[2]
            const heading = rivalPath[0].heading
            travel.push(((q.x - p.x) * Math.cos(heading) + (q.y - p.y) * Math.sin(heading)) * fps / FLAG_RULES.speed)
        }
        for (const i of [0, ...enemies]) {
            const p = view.pilots[i]
            const q = next.pilots[i]
            if (province.tileAt(q.x, q.y) < 0) outside++
            const moved = distance(p, q)
            const factor = (p.gustUntil ?? 0) > view.time ? 1.55 : p.boosted ? FLAG_RULES.boost : 1
            const jumps = i ? rivals : own
            jumps.push(Math.max(0, moved - FLAG_RULES.speed * factor / fps))
            if (i && server.pilots[i].spinUntil <= server.time) {
                moving++
                if (moved < 0.01) still++
            }
        }
        view = next
    }
    const percentiles = (values: number[]) => {
        values.sort((a, b) => a - b)
        const at = (p: number) => values[Math.floor(values.length * p)]
        return {max: values.at(-1)!, p95: at(0.95), median: at(0.5)}
    }
    return {outside, own: percentiles(own), rivals: percentiles(rivals), still: still / moving, contact: percentiles(contact), travel}
}

it.each([40, 150, 250])("smooths a rival's 300 ms hold and double steps at %i ms", rtt => {
    const {travel} = measure(rtt, true)
    expect(Math.min(...travel)).toBeGreaterThan(0.2)
    expect(Math.max(...travel)).toBeLessThan(1.75)
})

it.each([[40, 0.5, 1.2], [150, 1.1, 2.5], [250, 2, 3.5]])("draws Flag Chase through a %i ms round trip", (rtt, median, p95) => {
    const {own, rivals, still, contact, outside} = measure(rtt)
    expect(outside).toBe(0)
    expect(own.max).toBeLessThan(0.8)
    expect(own.p95).toBeLessThan(0.03)
    expect(rivals.max).toBeLessThan(0.8)
    expect(rivals.p95).toBeLessThan(0.21)
    expect(still).toBeLessThan(0.025)
    expect(contact.median).toBeLessThan(median)
    expect(contact.p95).toBeLessThan(p95)
})
