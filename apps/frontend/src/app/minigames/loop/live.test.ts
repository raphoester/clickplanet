import {describe, expect, it} from "vitest"
import type {LoopEvent, LoopMatch, LoopTick} from "../../../backends/minigames.ts"
import {LiveBattle, TICK} from "./live.ts"
import {provinceOfGrid} from "./province.ts"
import run from "./goRun.json"

type Recorded = {
    Time: number
    Wants: number[]
    Pilots: {X: number, Y: number, Heading: number, Want: number, Alive: boolean, RespawnAt: number, Tile: number, Kills: number, Deaths: number, Trail: number[] | null, Side: number}[]
    Events: {Kind: string, Pilot: number, Team: number, By: number, X: number, Y: number, At: number, Heading: number, RespawnAt: number, Tiles: number[] | null, Stolen: number}[] | null
}

const LAG = 4
const ticks = run.ticks as Recorded[]

function matchOf(): LoopMatch {
    const {start} = run
    return {
        game: "loop", matchId: "m", board: "earth-2", provinceId: 1, grid: start.grid, teams: ["fr", "de"],
        pilots: [{accountId: "a", team: 0}, {accountId: "b", team: 1}], pilot: 0,
        rules: {speed: start.rules.Speed, turnPerSpeed: start.rules.TurnPerSpeed, roundSeconds: start.rules.RoundSeconds, respawnSeconds: start.rules.RespawnSeconds, selfGrace: start.rules.SelfGrace},
        owners: start.owners, homes: start.homes.map((h) => ({x: h.X, y: h.Y, radius: h.Radius, tile: h.Tile})),
        trails: [[], []], time: 0, heard: 0, watching: false,
    }
}

function tickOf(recorded: Recorded, k: number): LoopTick {
    const events: LoopEvent[] = (recorded.Events ?? []).map((e) => {
        const tiles = e.Tiles ?? []
        if (e.Kind === "capture") return {kind: "capture", pilot: e.Pilot, team: e.Team, x: e.X, y: e.Y, at: e.At, tiles, stolen: e.Stolen}
        if (e.Kind === "cut") return {kind: "cut", pilot: e.Pilot, by: e.By, x: e.X, y: e.Y, at: e.At, respawnAt: e.RespawnAt, lost: tiles}
        return {kind: "respawn", pilot: e.Pilot, x: e.X, y: e.Y, heading: e.Heading, at: e.At, tiles}
    })
    return {
        game: "loop", time: recorded.Time, ack: k + 1, watchers: 0, events,
        pilots: recorded.Pilots.map((p) => ({
            x: p.X, y: p.Y, heading: p.Heading, want: p.Want, alive: p.Alive, respawnAt: p.RespawnAt, tile: p.Tile,
            kills: p.Kills, deaths: p.Deaths, cmd: k + 1, trail: p.Trail ?? [], side: p.Side,
        })),
    }
}

describe("the loop predictor against the Go sim's run", () => {
    it("predicts the own pilot's captures, wall turns and flight as the server played them", () => {
        const match = matchOf()
        const province = provinceOfGrid(match.grid, () => 0)
        expect(province.count).toBe(match.grid.cells.length)
        const battle = new LiveBattle(province, match, () => undefined)
        const errors: number[] = []
        let aliveMismatch = 0
        for (let k = 0; k < LAG; k++) {
            battle.players[0].want = ticks[k].Wants[0]
            battle.step(TICK)
        }
        for (let k = 0; k + LAG < ticks.length; k++) {
            battle.players[0].want = ticks[k + LAG].Wants[0]
            battle.step(TICK)
            battle.receive(tickOf(ticks[k], k), k * TICK)
            const predicted = battle.predictedPilot()!
            const truth = ticks[k + LAG].Pilots[0]
            if (predicted.alive !== truth.Alive) aliveMismatch++
            else if (truth.Alive) errors.push(Math.hypot(predicted.x - truth.X, predicted.y - truth.Y))
        }
        const serverCaptures = ticks.flatMap((t) => (t.Events ?? []).filter((e) => e.Kind === "capture" && e.Pilot === 0).map((e) => [...(e.Tiles ?? [])].sort((a, b) => a - b)))
        const predictedCaptures = battle.events.filter((e) => e.kind === "capture" && e.player === 1).map((e) => e.kind === "capture" ? [...e.tiles].sort((a, b) => a - b) : [])

        expect(ticks.some((t) => t.Pilots[0].Side !== 0)).toBe(true)
        expect(serverCaptures.length).toBeGreaterThanOrEqual(2)
        expect(battle.stats.captures).toBe(serverCaptures.length)
        expect(predictedCaptures).toEqual(serverCaptures)
        expect(Math.max(...errors)).toBeLessThan(0.01)
        expect(aliveMismatch).toBeLessThanOrEqual(2 * LAG)
        expect(battle.stats.corrections).toBe(0)
    })

    it("drops a tick from before the snapshot and never lays a trail tile twice", () => {
        const match = matchOf()
        const battle = new LiveBattle(provinceOfGrid(match.grid, () => 0), match, () => undefined)
        const laying = ticks.findIndex((t) => (t.Pilots[1].Trail ?? []).length > 0)
        const tick = tickOf(ticks[laying], laying)
        battle.receive(tick, 1)
        const trail = battle.players[1].trail.slice()
        expect(trail.length).toBeGreaterThan(0)
        battle.receive({...tick, time: tick.time}, 2)
        battle.resync({...match, time: tick.time, trails: [[], trail]})
        battle.receive({...tick, time: tick.time - TICK}, 3)
        battle.receive({...tick, time: tick.time + TICK}, 4)
        expect(battle.players[1].trail).toEqual(trail)
    })

    it("moves a watcher's camera to the pilot it follows, and keeps each country's colour", () => {
        const match = {...matchOf(), watching: true}
        const battle = new LiveBattle(provinceOfGrid(match.grid, () => 0), match, () => undefined)
        battle.receive(tickOf(ticks[0], 0), 0)
        expect(battle.human.code).toBe("fr")
        battle.follow(1)
        battle.receive(tickOf(ticks[1], 1), TICK)
        expect(battle.human.code).toBe("de")
        expect(battle.human.index).toBe(2)
        expect(battle.players.filter((p) => p.human)).toEqual([battle.human])
    })

    it("keeps its own pilot where it flies when the stream comes back with the match", () => {
        const match = matchOf()
        const battle = new LiveBattle(provinceOfGrid(match.grid, () => 0), match, () => undefined)
        const gap = 12
        const at = 200
        let widest = 0
        let before = {x: 0, y: 0}
        const watch = () => {
            const p = battle.predictedPilot()!
            if (p.alive && before.x !== 0) widest = Math.max(widest, Math.hypot(p.x - before.x, p.y - before.y))
            before = {x: p.x, y: p.y}
        }
        for (let k = 0; k < LAG; k++) {
            battle.players[0].want = ticks[k].Wants[0]
            battle.step(TICK)
        }
        for (let k = 0; k + LAG < ticks.length && k < at + gap + 30; k++) {
            battle.players[0].want = ticks[k + LAG].Wants[0]
            battle.step(TICK)
            watch()
            if (k >= at && k < at + gap) continue
            if (k === at + gap) {
                const trails = ticks[k - 1].Pilots.map((p) => p.Trail ?? [])
                battle.resync({...match, time: ticks[k - 1].Time, heard: k + LAG, trails})
                watch()
            }
            battle.receive(tickOf(ticks[k], k), k * TICK)
            watch()
        }
        expect(ticks.slice(at, at + gap + 30).every((t) => t.Pilots[0].Alive)).toBe(true)
        expect(widest).toBeLessThan(0.5)
    })

    it("counts no correction for ticks heard while the page predicts nothing, as after a reload", () => {
        const match = matchOf()
        const battle = new LiveBattle(provinceOfGrid(match.grid, () => 0), match, () => undefined)
        for (let k = 0; k < 60; k++) battle.receive(tickOf(ticks[k], k), k * TICK)
        expect(battle.stats.corrections).toBe(0)
        expect(battle.predictedPilot()!.x).toBe(ticks[59].Pilots[0].X)
    })
})
