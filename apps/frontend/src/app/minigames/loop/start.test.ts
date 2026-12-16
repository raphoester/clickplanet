import {afterEach, describe, expect, it, vi} from "vitest"
import type {LoopCommand, LoopMatch, LoopTick} from "../../../backends/minigames.ts"
import {cloneWorld, LiveBattle, Mirror, TICK, type World, worldOf} from "./live.ts"
import {provinceOfGrid} from "./province.ts"
import run from "./goRun.json"

const INTRO = 1
const FRAME = 1 / 60
const MAX_HELD = 15
const MAX_QUEUED = 60

function matchOf(): LoopMatch {
    const {start} = run
    return {
        game: "loop", matchId: "m", board: "earth-2", provinceId: 1, grid: start.grid, teams: ["fr", "de"],
        pilots: [{accountId: "a", team: 0}, {accountId: "b", team: 1}], pilot: 0,
        rules: {speed: start.rules.Speed, turnPerSpeed: start.rules.TurnPerSpeed, roundSeconds: start.rules.RoundSeconds, respawnSeconds: start.rules.RespawnSeconds, selfGrace: start.rules.SelfGrace},
        owners: start.owners, homes: start.homes.map((h) => ({x: h.X, y: h.Y, radius: h.Radius, tile: h.Tile})),
        trails: [[], []], time: -INTRO, heard: 0, watching: false,
    }
}

class Server {
    readonly world: World
    readonly queue: LoopCommand[] = []
    private readonly mirror: Mirror
    private ack = 0
    private run = 0
    private debt = 0
    heardAt = -Infinity

    constructor(match: LoopMatch) {
        const province = provinceOfGrid(match.grid, () => 0)
        this.mirror = new Mirror(province, match)
        this.world = worldOf(province, match)
        this.world.pilots.forEach((p) => p.heading = p.want = -1)
    }

    tick(now: number): LoopTick {
        if (this.world.time < -1e-9) {
            this.world.time = Math.min(0, this.world.time + TICK)
        } else {
            const time = this.world.time
            let held = false
            if (this.queue.length === 0) {
                held = this.run < MAX_HELD && now - this.heardAt < 1
                if (held) {
                    this.run++
                    this.debt++
                }
            } else {
                this.run = 0
                this.play()
                if (this.world.pilots[0].alive && this.queue.length > 0 && (this.debt > 0 || this.queue.length > 2)) {
                    this.mirror.step(this.world, 0, TICK)
                    this.world.time = time
                    this.play()
                    this.debt = Math.max(0, this.debt - 1)
                }
            }
            if (!held) this.mirror.step(this.world, 0, TICK)
            this.world.time = time
            this.mirror.step(this.world, 1, TICK)
        }
        const world = cloneWorld(this.world)
        return {
            game: "loop", time: world.time, ack: this.ack, watchers: 0, events: [],
            pilots: world.pilots.map((p) => ({...p, cmd: this.ack})),
        }
    }

    private play() {
        const c = this.queue.shift()!
        this.world.pilots[0].want = c.want
        this.ack = c.seq
    }
}

type Outage = {from: number, to: number}

function play(up: number, down: number, roundTrip: number | undefined, seconds: number, outage?: Outage) {
    const match = matchOf()
    const server = new Server(match)
    const inFlight: {at: number, deliver: () => void}[] = []
    let clock = 0
    vi.spyOn(performance, "now").mockImplementation(() => clock * 1000)
    const held = (at: number) => outage && at >= outage.from && at < outage.to ? outage.to + (at - outage.from) * 0.01 : at
    const battle = new LiveBattle(provinceOfGrid(match.grid, () => 0), match, (c) => inFlight.push({at: held(clock + up), deliver: () => {
        server.queue.push(c)
        if (server.queue.length > MAX_QUEUED) server.queue.splice(0, server.queue.length - MAX_QUEUED)
    }}))
    if (roundTrip !== undefined) for (let k = 0; k < 3; k++) battle.heardBack(roundTrip + k * 0.2)
    let nextTick = 0
    const firstSeconds: number[] = []
    const jumps: number[] = []
    let last = {x: battle.players[0].x, y: battle.players[0].y, alive: true}
    while (server.world.time < seconds) {
        clock += FRAME
        while (nextTick <= clock) {
            nextTick += TICK
            const tick = server.tick(clock)
            inFlight.push({at: held(nextTick + down), deliver: () => battle.receive(tick, performance.now() / 1000)})
        }
        inFlight.sort((a, b) => a.at - b.at)
        while (inFlight.length > 0 && inFlight[0].at <= clock) inFlight.shift()!.deliver()
        battle.players[0].want = -1 + Math.sin(clock * 1.3)
        battle.step(FRAME)
        if (server.world.time <= 2) firstSeconds.push(battle.stats.corrections)
        const p = battle.players[0]
        const extra = Math.hypot(p.x - last.x, p.y - last.y) - match.rules.speed * FRAME
        if (outage && clock >= outage.to && extra > 0.5 && p.alive && last.alive) jumps.push(extra)
        last = {x: p.x, y: p.y, alive: p.alive}
    }
    return {first: firstSeconds.at(-1) ?? 0, total: battle.stats.corrections, queue: server.queue.length, jumps}
}

describe("the start of a server match", () => {
    afterEach(() => {
        vi.restoreAllMocks()
    })

    it("starts its lead from the measured round trip, so the server never steps the pilot before its first command", () => {
        const late = play(0.075, 0.075, 0.15, 3)
        expect(late.first).toBeLessThanOrEqual(1)
        expect(late.total).toBeLessThanOrEqual(1)
        const far = play(0.15, 0.15, 0.3, 3)
        expect(far.first).toBeLessThanOrEqual(1)
    })

    it("never starts its lead from one slow sample", () => {
        const match = matchOf()
        vi.spyOn(performance, "now").mockReturnValue(10_000)
        const battle = new LiveBattle(provinceOfGrid(match.grid, () => 0), match, () => undefined)
        battle.heardBack(0.45)
        battle.heardBack(2)
        battle.receive(new Server(match).tick(0), 9.5)
        battle.step(FRAME)
        expect(battle.started).toBe(false)
        battle.heardBack(3)
        battle.step(FRAME)
        expect(battle.started).toBe(true)
    })

    it("grows its lead by late commands when no round trip was measured, as before", () => {
        expect(play(0.075, 0.075, undefined, 3).first).toBeGreaterThan(1)
    })
})

describe("a network outage", () => {
    afterEach(() => {
        vi.restoreAllMocks()
    })

    it("brings the own pilot back in one step, not in a storm of corrections", () => {
        for (const from of [1.5, 3, 4, 6, 8]) {
            expect(play(0.075, 0.075, 0.15, from + 9, {from, to: from + 5}).jumps.length).toBeLessThanOrEqual(3)
        }
    })
})
