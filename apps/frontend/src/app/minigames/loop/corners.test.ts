import {describe, expect, it} from "vitest"
import {Mirror, TICK, type World} from "./live.ts"
import {provinceOfGrid} from "./province.ts"
import {wrap} from "./sim.ts"
import run from "./goCorners.json"

describe("a head aimed into a corner, against the Go sim", () => {
    const {start} = run
    const province = provinceOfGrid(start.grid, () => 0)
    const homes = start.homes.map((h) => ({x: h.X, y: h.Y, radius: h.Radius, tile: h.Tile}))
    const rules = {speed: start.rules.Speed, turnPerSpeed: start.rules.TurnPerSpeed, roundSeconds: start.rules.RoundSeconds, respawnSeconds: start.rules.RespawnSeconds, selfGrace: start.rules.SelfGrace}
    const mirror = new Mirror(province, {teams: ["fr", "de"], pilots: [{accountId: "a", team: 0}, {accountId: "b", team: 1}], homes, rules})

    for (const corner of run.runs) {
        it(`follows the wall out of the corner at ${corner.Want.toFixed(2)} as the server does`, () => {
            const world: World = {
                owner: new Uint8Array(province.count).fill(1), trailOf: new Uint8Array(province.count), teams: [0, 1], time: 0,
                pilots: [
                    {x: corner.X, y: corner.Y, heading: corner.Heading, want: wrap(corner.Want), alive: true, respawnAt: 0, tile: corner.Tile, trail: [], kills: 0, deaths: 0, side: 0},
                    {x: 0, y: 0, heading: 0, want: 0, alive: false, respawnAt: Infinity, tile: 0, trail: [], kills: 0, deaths: 0, side: 0},
                ],
            }
            const p = world.pilots[0]
            let far = 0
            for (const truth of corner.Ticks) {
                mirror.step(world, 0, TICK)
                far = Math.max(far, Math.hypot(p.x - truth.X, p.y - truth.Y))
                expect(p.side).toBe(truth.Side)
            }
            const last = corner.Ticks[corner.Ticks.length - 1]
            const stuck = corner.Ticks[Math.round(8 / TICK) - 1]
            expect(far).toBeLessThan(1e-6)
            expect(Math.hypot(last.X - stuck.X, last.Y - stuck.Y)).toBeGreaterThan(rules.speed)
        })
    }
})
