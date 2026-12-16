import {afterEach, expect, it, vi} from "vitest"
import type {LoopCommand, LoopEvent, LoopMatch, LoopTick} from "../../../backends/minigames.ts"
import {LiveBattle, TICK} from "./live.ts"
import {provinceOfGrid} from "./province.ts"
import {Battle, type Player} from "./sim.ts"
import {DEFAULT_KNOBS} from "./tuning.ts"
import run from "./goRun.json"

const FRAME = 1 / 60
const grid = run.start.grid
const province = provinceOfGrid(grid, () => 0)

function random(seed: number) {
    return () => (seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) / 2 ** 32
}

class Server extends Battle {
    readonly cmd = this.players.map(() => 0)
    readonly commands: {at: number, command: LoopCommand}[] = []
    private debt = 0
    private inputs: LoopCommand[] = []

    tick(frame: number) {
        const ready = this.commands.filter((c) => c.at <= frame * FRAME).length
        const extra = this.human.alive && ready > 1 && (this.debt > 0 || ready > 3)
        this.inputs = this.commands.splice(0, extra ? 2 : Math.min(ready, 1)).map((c) => c.command)
        if (!ready) this.debt++
        if (extra && this.debt) this.debt--
        this.cmd[0] = this.inputs.at(-1)?.seq ?? this.cmd[0]
        this.step(TICK)
    }

    protected override advance(p: Player, dt: number) {
        if (p.human) {
            for (const command of this.inputs) {
                if (!p.alive) break
                p.want = command.want
                super.advance(p, dt)
            }
            return
        }
        const tick = Math.round(this.t / TICK) % 300
        const stalled = p.index === 2 && tick >= 60 && tick < 69
        const recovering = p.index === 2 && tick >= 69 && tick < 78
        if (stalled) return
        for (let k = 0; k < (recovering ? 2 : 1) && p.alive; k++) {
            this.cmd[p.index - 1]++
            super.advance(p, dt)
        }
    }
}

function setup() {
    const teams = ["fr", "de", "it"]
    const server = new Server(province, {...DEFAULT_KNOBS, level: "hard"}, teams, random(17))
    const match: LoopMatch = {
        game: "loop", matchId: "m", board: "earth-2", provinceId: 1, grid, teams,
        pilots: teams.map((accountId, team) => ({accountId, team})), pilot: 0,
        rules: {speed: server.knobs.speed, turnPerSpeed: 2.33, roundSeconds: 120, respawnSeconds: 2, selfGrace: 3},
        owners: Array.from(server.owner), homes: server.players.map((p) => ({...p.home, tile: p.tile, radius: 5.6})),
        trails: teams.map(() => []), time: -1, heard: 0, watching: false,
    }
    server.events.length = 0
    return {match, server}
}

function play(rtt: number, seconds: number) {
    const {match, server} = setup()
    const network = random(42)
    const latency = () => Math.max(0, rtt / 2 + 0.06 * (network() - 0.5))
    const ticks: {at: number, tick: LoopTick}[] = []
    let now = -1
    vi.spyOn(performance, "now").mockImplementation(() => now * 1000)
    const batch: LoopCommand[] = []
    const battle = new LiveBattle(province, match, (command) => {
        batch.push(command)
        if (command.seq % 2 === 0) return
        const at = now + latency()
        for (const c of batch.splice(0)) server.commands.push({at, command: c})
    })
    for (let k = 0; k < 3; k++) battle.heardBack(rtt)

    const previous = battle.players.map((p) => ({...p}))
    const moving = match.teams.map(() => false)
    const own: number[] = [], rivals: number[] = [], recovery: number[] = []
    let lastDelay = battle.delay, rise = 0, fall = 0, still = 0, frames = 0, outside = 0
    for (let frame = -59; frame <= seconds * 60; frame++) {
        now = frame * FRAME
        if (frame % 2 === 0) {
            const lengths = server.players.map((p) => p.trail.length)
            if (frame > 0) {
                const before = server.players.map(({x, y}) => ({x, y}))
                server.tick(frame)
                server.players.forEach((p, i) => moving[i] = p.alive && Math.hypot(p.x - before[i].x, p.y - before[i].y) > 1e-6)
            }
            const events: LoopEvent[] = []
            for (const e of server.events.splice(0)) {
                if (e.kind === "capture") {
                    const pilot = e.player - 1
                    lengths[pilot] = 0
                    events.push({...e, at: now, pilot, team: pilot})
                } else if (e.kind === "death") {
                    const pilot = e.victim - 1
                    events.push({...e, kind: "cut", at: now, pilot, by: e.killer - 1, respawnAt: server.players[pilot].respawnAt})
                } else if (e.kind === "respawn") {
                    const pilot = e.player - 1
                    const {x, y, heading} = server.players[pilot]
                    events.push({...e, at: now, pilot, x, y, heading, tiles: []})
                }
            }
            const tick: LoopTick = {
                game: "loop", time: now, watchers: 0, ack: server.cmd[0], events,
                pilots: server.players.map((p, i) => ({...p, trail: p.trail.slice(lengths[i]), side: 0, cmd: server.cmd[i]})),
            }
            const arrival = now + latency() + (frame % 200 === 84 ? 0.15 : 0)
            const burst = arrival % 10 >= 5 && arrival % 10 < 5.3
            ticks.push({at: Math.max(ticks.at(-1)?.at ?? now, burst ? Math.floor(arrival / 10) * 10 + 5.3 : arrival), tick})
        }
        while (ticks.length && ticks[0].at <= now) {
            const {at, tick} = ticks.shift()!
            battle.receive(tick, at)
        }
        battle.human.want = now * 1.65
        battle.step(FRAME)
        rise = Math.max(rise, battle.delay - lastDelay)
        fall = Math.max(fall, lastDelay - battle.delay)
        lastDelay = battle.delay
        battle.players.forEach((p, i) => {
            const before = previous[i]
            const truth = server.players[i]
            if (now > 0.5 && p.alive && before.alive) {
                const distance = Math.hypot(p.x - before.x, p.y - before.y)
                if (i === 1 && now % 10 >= 2 && now % 10 < 3) recovery.push(distance)
                const jumps = i ? rivals : own
                jumps.push(Math.max(0, distance - FRAME * server.speedOf(truth)))
                if (i && moving[i]) {
                    frames++
                    if (distance < 1e-6) still++
                }
                if (province.tileAt(p.x, p.y) < 0) outside++
            }
            previous[i] = {...p}
        })
    }
    const stats = (jumps: number[]) => {
        jumps.sort((a, b) => a - b)
        return {max: jumps.at(-1)!, p95: jumps[Math.floor(jumps.length * 0.95)]}
    }
    return {
        own: stats(own), rivals: stats(rivals), still, frames, rise, fall, outside,
        stalled: recovery.filter((d) => d < 1e-6).length, min: Math.min(...recovery), max: Math.max(...recovery),
    }
}

afterEach(() => {
    vi.restoreAllMocks()
})

it.each([40, 150, 250])("draws smoothly on a jittery %i ms round trip", (ms) => {
    const result = play(ms / 1000, 12)
    expect(result.stalled).toBe(0)
    expect(result.min).toBeGreaterThan(0.01)
    expect(result.max).toBeLessThan(0.27)
    expect(result.rise).toBeLessThanOrEqual(0.5 * FRAME + 1e-9)
    expect(result.fall).toBeLessThanOrEqual(0.05 * FRAME + 1e-9)
    for (const jumps of [result.own, result.rivals]) {
        expect(jumps.max).toBeLessThan(0.1)
        expect(jumps.p95).toBeLessThan(0.03)
    }
    expect(result.still / result.frames).toBeLessThan(0.01)
    expect(result.outside).toBe(0)
})

function straight() {
    const {match, server} = setup()
    const tile = grid.cells.findIndex((c) => [-3, -2, -1, 1, 2, 3, 4, 5].every((d) => grid.cells.includes(c + d)))
    const x = province.xs[tile], y = province.ys[tile]
    const cell = (dx: number) => province.tileAt(x + dx, y)
    match.owners.fill(0)
    match.owners[cell(2)] = 2
    let now = 0
    vi.spyOn(performance, "now").mockImplementation(() => now * 1000)
    const battle = new LiveBattle(province, match, () => undefined)
    const receive = (time: number, dx: number, trail: number[], events: LoopEvent[] = [], alive = true) => {
        const pilots = server.players.map((p) => ({...p, side: 0, cmd: 0}))
        pilots[1] = {...pilots[1], x: x + dx, y, tile: cell(dx), heading: 0, want: 0, trail, alive}
        battle.receive({game: "loop", time, pilots, events, ack: 0, watchers: 0}, now)
    }
    const step = (dt = FRAME) => {
        now += dt
        battle.step(dt)
    }
    receive(0, 0, [tile])
    return {battle, rival: battle.players[1], step, receive, cell, x, y}
}

it("runs on for a quarter second with a visible trail and never claims the land it crosses", () => {
    const {battle, rival, step, x, cell} = straight()
    for (let k = 0; k < 30; k++) step()
    expect(rival.x - x).toBeCloseTo(0.25 * battle.speedOf())
    expect(rival.tile).toBe(cell(3))
    expect(rival.trail).toEqual([cell(0), cell(1), cell(3)])
    expect(battle.trailOf[rival.tile]).toBe(rival.index)
    expect(rival.path.slice(-2)).toEqual([rival.x, rival.y])
    expect(battle.owner[cell(1)]).toBe(0)
    expect(battle.events.some((e) => e.kind === "capture" && e.player === rival.index)).toBe(false)
})

it("shows a rival's new trail tiles and capture on its drawing clock", () => {
    const {battle, rival, step, receive, cell, x, y} = straight()
    for (let k = 1; k <= 5; k++) {
        step()
        step()
        const events: LoopEvent[] = k === 5 ? [{
            kind: "capture", at: k * TICK, x: x + 1.75, y, pilot: 1, team: 1, stolen: 0, tiles: [cell(0), cell(1)],
        }] : []
        receive(k * TICK, k * 0.35, k === 2 ? [cell(1)] : [], events)
        if (k === 2) expect(battle.trailOf[cell(1)]).toBe(0)
    }
    expect(battle.owner[cell(0)]).toBe(0)
    expect(battle.trailOf[cell(1)]).toBe(rival.index)
    expect(battle.events.filter((e) => e.kind === "capture")).toHaveLength(0)
    for (let k = 0; k < 4; k++) step()
    expect(battle.owner[cell(0)]).toBe(rival.index)
    expect(battle.trailOf[cell(1)]).toBe(0)
    expect(rival.trail).toEqual([])
    expect(battle.events.filter((e) => e.kind === "capture")).toHaveLength(1)
})

it("snaps on teleport, death and respawn", () => {
    const {rival, step, receive, x} = straight()
    receive(TICK, 5, [])
    expect(rival.x).toBe(x + 5)
    receive(2 * TICK, 5, [], [], false)
    expect(rival.alive).toBe(false)
    receive(3 * TICK, -3, [])
    for (let k = 0; k < 10; k++) step()
    expect(rival.alive).toBe(true)
    expect(rival.x).toBeCloseTo(x - 3, 0)
})

it("keeps every pilot at home when the first frame timestamp predates start", () => {
    const {match} = setup()
    const battle = new LiveBattle(province, match, () => undefined)
    const positions = () => battle.players.map(({x, y}) => [x, y])
    const homes = positions()
    battle.step(-0.049)
    expect(positions()).toEqual(homes)
})

it("moves the own pilot on every 120 Hz frame between commands", () => {
    const {battle, step} = straight()
    for (let k = 0; k < 8; k++) {
        const {x, y} = battle.human
        step(1 / 120)
        expect(Math.hypot(battle.human.x - x, battle.human.y - y)).toBeCloseTo(battle.speedOf() / 120)
    }
    expect(battle.stats.commands).toBe(2)
})

it("eases an own correction larger than the correction counter's threshold", () => {
    const {match, server} = setup()
    const battle = new LiveBattle(province, match, () => undefined)
    const pilots = server.players.map((p) => ({...p, side: 0, cmd: 0}))
    const tick: LoopTick = {game: "loop", time: 0, pilots, events: [], watchers: 0, ack: 0}
    let now = 0
    vi.spyOn(performance, "now").mockImplementation(() => now * 1000)
    battle.receive(tick)
    battle.human.want = server.human.heading
    now += TICK
    battle.step(TICK)
    const {x, y} = battle.human
    battle.receive({...tick, time: now, ack: 1})
    expect(battle.stats.corrections).toBe(1)
    expect(battle.human.x).toBeCloseTo(x)
    expect(battle.human.y).toBeCloseTo(y)
    for (let k = 0; k < 4; k++) {
        now += TICK
        battle.step(TICK)
    }
    const p = battle.predictedPilot()!
    expect(Math.hypot(battle.human.x - p.x, battle.human.y - p.y)).toBeCloseTo(0.35 * Math.exp(-4 * TICK / 0.12))
})
