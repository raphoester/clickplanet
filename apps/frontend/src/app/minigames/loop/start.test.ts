import {afterEach, describe, expect, it, vi} from "vitest"
import type {LoopCommand, LoopMatch, LoopTick} from "../../../backends/minigames.ts"
import {cloneWorld, LiveBattle, Mirror, TICK, type World, worldOf} from "./live.ts"
import {provinceOfGrid} from "./province.ts"
import run from "./goRun.json"

const INTRO = 1
const FRAME = 1 / 60
const MAX_BEHIND = 3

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

    constructor(match: LoopMatch) {
        const province = provinceOfGrid(match.grid, () => 0)
        this.mirror = new Mirror(province, match)
        this.world = worldOf(province, match)
        this.world.pilots.forEach((p) => p.heading = p.want = -1)
    }

    tick(): LoopTick {
        if (this.world.time < -1e-9) {
            this.world.time = Math.min(0, this.world.time + TICK)
        } else {
            while (this.queue.length > 0) {
                const c = this.queue.shift()!
                this.world.pilots[0].want = c.want
                this.ack = c.seq
                if (this.queue.length <= MAX_BEHIND) break
            }
            const time = this.world.time
            this.mirror.step(this.world, 0, TICK)
            this.world.time = time
            this.mirror.step(this.world, 1, TICK)
        }
        const world = cloneWorld(this.world)
        return {
            game: "loop", time: world.time, ack: this.ack, watchers: 0, events: [],
            pilots: world.pilots.map((p) => ({...p, cmd: this.ack})),
        }
    }
}

function play(up: number, down: number, roundTrip: number | undefined, seconds: number) {
    const match = matchOf()
    const server = new Server(match)
    const inFlight: {at: number, deliver: () => void}[] = []
    let clock = 0
    vi.spyOn(performance, "now").mockImplementation(() => clock * 1000)
    const battle = new LiveBattle(provinceOfGrid(match.grid, () => 0), match, (c) => inFlight.push({at: clock + up, deliver: () => server.queue.push(c)}))
    if (roundTrip !== undefined) for (let k = 0; k < 3; k++) battle.heardBack(roundTrip + k * 0.2)
    let nextTick = 0
    const firstSeconds: number[] = []
    while (server.world.time < seconds) {
        clock += FRAME
        while (nextTick <= clock) {
            nextTick += TICK
            const tick = server.tick()
            inFlight.push({at: nextTick + down, deliver: () => battle.receive(tick, performance.now() / 1000)})
        }
        inFlight.sort((a, b) => a.at - b.at)
        while (inFlight.length > 0 && inFlight[0].at <= clock) inFlight.shift()!.deliver()
        battle.players[0].want = -1 + Math.sin(clock * 1.3)
        battle.step(FRAME)
        if (server.world.time <= 2) firstSeconds.push(battle.stats.corrections)
    }
    return {first: firstSeconds.at(-1) ?? 0, total: battle.stats.corrections, queue: server.queue.length}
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
        battle.receive(new Server(match).tick(), 9.5)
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
