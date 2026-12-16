import {describe, expect, it} from "vitest"
import {FlagBots} from "./bots.ts"
import {flagsOf} from "./objectives.ts"
import {movePilot} from "./motion.ts"
import {FlagBattle} from "./sim.ts"
import {flagCount, FLAG_HZ, FLAG_RULES, GUST_DURATION, GUST_RADIUS, RECOVERY, type FlagPilot, type FlagSetup, type Point} from "./types.ts"

const {Province} = await import("../loop/province.ts")
const province = new Province({
    angle: 0.21, originX: 0, originY: 0, aMin: -45, aMax: 45, bMin: -40, bMax: 40, largestOnly: true,
    sample: (_a, _b, x, y) => ({
        kind: 0, inside: Math.abs(x) < 30 && Math.abs(y) < 24 && (Math.abs(x) > 5 || y < 14),
    }),
})
const duel: FlagSetup = {teams: ["fr", "us"], teamOf: [0, 1], rules: FLAG_RULES}
const dt = 1 / FLAG_HZ

function distance(a: Point, b: Point) {
    return Math.hypot(a.x - b.x, a.y - b.y)
}

describe("Flag Chase flight", () => {
    it("takes the short turn across π and predicts boosted movement without applying spin", () => {
        const p: FlagPilot = {
            x: 0, y: 0, heading: Math.PI - 0.1, want: -Math.PI + 0.5,
            boosted: true, spinUntil: 1, steals: 0, side: 0, interceptions: 0,
        }
        movePilot(province, p, FLAG_RULES, dt)
        expect(p.heading).toBeCloseTo(-Math.PI - 0.1 + FLAG_RULES.turnRate * dt)
        expect(Math.hypot(p.x, p.y)).toBeCloseTo(FLAG_RULES.speed * FLAG_RULES.boost * dt)
    })

    it("slides out of a corner even with a constant steer into it", () => {
        const p = new FlagBattle(province, duel, 1, 1).frame().pilots[1]
        p.x = 28
        p.y = 22
        p.heading = p.want = Math.PI / 4
        let far = 0
        for (let t = 0; t < 5 * FLAG_HZ; t++) {
            movePilot(province, p, FLAG_RULES, dt)
            expect(province.tileAt(p.x, p.y)).toBeGreaterThanOrEqual(0)
            far = Math.max(far, Math.hypot(p.x - 28, p.y - 22))
        }
        expect(far).toBeGreaterThan(10)
    })

    it("uses the same movement for a human in any seat and leaves previous frames intact", () => {
        const battle = new FlagBattle(province, duel, 1, 7)
        const first = battle.frame(), saved = structuredClone(first)
        const p = {...first.pilots[1], want: 0.6}
        movePilot(province, p, FLAG_RULES, dt)
        battle.step(p.want)
        expect(battle.frame().pilots[1]).toEqual(p)
        expect(battle.frame().time).toBe(dt)
        expect(first).toEqual(saved)
    })
})

describe("Flag Chase possession", () => {
    it("starts all seats level around their own free hook and draws seeded ties once", () => {
        const teams = ["fr", "us", "gb", "es"]
        const teamOf = Array.from({length: 20}, (_, i) => i % 4)
        const setup = {teams, teamOf, rules: FLAG_RULES, playersPerFlag: 6}
        const battle = new FlagBattle(province, setup, -1, 42)
        const f = battle.frame()
        expect(f).toMatchObject({time: 0, carrier: -1, streak: 0, trailCount: 0, trail: []})
        const flags = flagsOf(f)
        expect(flags).toHaveLength(4)
        for (const flag of flags) {
            const seats = f.pilots.filter(p => flags.every(q => distance(p, q.hook) >= distance(p, flag.hook)))
            expect(seats).toHaveLength(5)
            expect(new Set(seats.map(p => teamOf[f.pilots.indexOf(p)])).size).toBe(4)
            for (const p of seats) {
                expect(distance(p, flag.hook)).toBeCloseTo(distance(seats[0], flag.hook))
                expect(province.depth[province.tileAt(p.x, p.y)]).toBeGreaterThan(0)
            }
        }
        const rank = battle.rank()
        expect(rank).toEqual(battle.rank())
        expect(rank).toEqual(new FlagBattle(province, setup, -1, 42).rank())
        expect(new Set(Array.from({length: 10}, (_, seed) =>
            new FlagBattle(province, setup, -1, seed).rank()[0])).size).toBeGreaterThan(1)
    })

    it("picks up on first reach, tows around turns and keeps the newest points throughout a long hold", () => {
        const rules = {...FLAG_RULES, roundSeconds: 40, grace: 40}
        const battle = new FlagBattle(province, {...duel, rules}, -1, 11)
        const initial = battle.frame()
        const arrival = Math.ceil((distance(initial.hook, initial.pilots[0]) - rules.reach) / (rules.speed * dt))
        for (let t = 1; t < arrival; t++) battle.step()
        expect(battle.frame().carrier).toBe(-1)
        battle.step()
        const pickup = battle.frame(), saved = structuredClone(pickup)
        const seat = pickup.carrier
        expect(pickup.scores[seat]).toEqual({ticks: 1, best: 1, interceptions: 0})
        expect(pickup.pilots[seat].steals).toBe(0)
        expect(distance(pickup.hook, pickup.pilots[seat])).toBeCloseTo(1.55)
        const hooks = [pickup.hook], path = [pickup.pilots[seat]]
        for (let t = arrival; t < rules.roundSeconds * FLAG_HZ; t++) {
            battle.step()
            const f = battle.frame()
            hooks.push(f.hook)
            path.push(f.pilots[seat])
            if (t % FLAG_HZ === 0) {
                expect(f.streak).toBe(hooks.length)
                expect(f.halfWidth).toBeCloseTo(0.95 + 0.65 * (1 - Math.exp(-f.streak / 450)))
                expect(f.trailCount).toBe(Math.min(f.streak, 6 + Math.floor(f.streak * 0.36)))
                expect(f.trail).toEqual(hooks.slice(-f.trailCount))
            }
        }
        // At full speed the hook is four complete ticks and part of a fifth behind.
        const turning = path.findIndex((p, i) => i > 5 && Math.abs(p.heading - path[i - 4].heading) > 0.2 &&
            province.depth[province.tileAt(p.x, p.y)] > 3)
        expect(turning).toBeGreaterThan(5)
        expect(distance(hooks[turning], path[turning - 4])).toBeCloseTo(1.55 - 4 * rules.speed * dt)
        const end = battle.frame()
        expect(end.scores[seat].best).toBe(hooks.length)
        expect(end.time).toBe(rules.roundSeconds)
        expect(pickup).toEqual(saved)
        battle.step()
        expect(battle.frame()).toEqual(end)
    })

    it("rearms a collision on the very first solid tick even when trapped against a wall", () => {
        const tiny = new Province({
            angle: 0, originX: 0, originY: 0, aMin: -2, aMax: 2, bMin: -2, bMax: 2, largestOnly: true,
            sample: (a, b) => ({kind: 0, inside: !a && !b}),
        })
        const rules = {...FLAG_RULES, speed: 0, reach: 0}
        const b = new FlagBattle(tiny, {...duel, rules}, 0, 3)
        b.step()
        const first = b.frame().pilots[0].spinUntil
        expect(first).toBeCloseTo(dt + rules.spin)
        const wait = Math.round((rules.spin + RECOVERY) * FLAG_HZ)
        for (let t = 1; t < wait; t++) {
            b.step()
            expect(b.frame().pilots.map(p => p.spinUntil)).toEqual([first, first])
        }
        b.step()
        for (const p of b.frame().pilots) expect(p.spinUntil).toBeCloseTo(first + wait * dt)
    })

    it("splits 16 pilots into three live races and sums concurrent possessions independently", () => {
        expect([4, 8, 9, 16, 17, 20].map(n => flagCount(n))).toEqual([1, 1, 2, 2, 3, 3])
        expect(flagCount(16, 4)).toBe(4)
        expect(flagCount(16, 8)).toBe(2)
        const teams = ["fr", "it", "es", "br"]
        const teamOf = teams.flatMap((_, i) => Array<number>(4).fill(i))
        const b = new FlagBattle(province, {teams, teamOf, rules: FLAG_RULES, playersPerFlag: 6}, -1, 21)
        const ticks = teams.map(() => 0), best = teams.map(() => 0)
        let total = 0, parallel = false
        for (let tick = 0; tick < 40 * FLAG_HZ; tick++) {
            b.step()
            const frame = b.frame(), flags = flagsOf(frame)
            const owners = new Set<number>(), countries = new Set<number>()
            for (const flag of flags) {
                if (flag.carrier < 0) continue
                const team = teamOf[flag.carrier], p = frame.pilots[flag.carrier]
                if (owners.has(flag.carrier) || p.spinUntil > frame.time || p.boosted) throw Error("invalid carrier")
                if (flag.trail.at(-1) !== flag.hook || flag.trail.length !== flag.trailCount) throw Error("broken ribbon")
                owners.add(flag.carrier)
                countries.add(team)
                ticks[team]++
                best[team] = Math.max(best[team], flag.streak)
                total++
            }
            if (countries.size < owners.size) parallel = true
        }
        const {scores} = b.frame()
        expect(total).toBeGreaterThan(3 * 36 * FLAG_HZ)
        expect(parallel).toBe(true)
        expect(scores.map(s => s.ticks)).toEqual(ticks)
        expect(scores.map(s => s.best)).toEqual(best)
    })

    it("resolves the opening rush at sixteen before any ribbon exists", () => {
        const teams = ["fr", "it", "es", "br"]
        const teamOf = teams.flatMap((_, i) => Array<number>(4).fill(i))
        const b = new FlagBattle(province, {teams, teamOf, rules: FLAG_RULES, playersPerFlag: 6}, -1, 21)
        let f = b.frame()
        for (let i = 0; i < 90 && f.pilots.every(p => p.spinUntil === 0); i++) {
            b.step()
            f = b.frame()
        }
        expect(f.carrier).toBe(-1)
        expect(f.trail).toEqual([])
        const rivals = f.pilots.flatMap((p, i) => p.spinUntil > f.time ? [teamOf[i]] : [])
        expect(new Set(rivals).size).toBeGreaterThanOrEqual(2)
        expect(f.scores.every(s => s.interceptions === 0)).toBe(true)
    })

    it("keeps the flag in open space instead of following a bonus to a cliff", () => {
        const battle = new FlagBattle(province, duel, -1, 21)
        let carrying = 0, near = 0
        for (let i = 0; i < 60 * FLAG_HZ; i++) {
            battle.step()
            const frame = battle.frame()
            if (frame.carrier < 0) continue
            const p = frame.pilots[frame.carrier]
            if (province.depth[province.tileAt(p.x, p.y)] <= 3) near++
            carrying++
        }
        expect(carrying).toBeGreaterThan(55 * FLAG_HZ)
        expect(near / carrying).toBeLessThan(0.08)
    })

    it("offers reachable lightning and lets its collector choose when to start a 36-tick burst", () => {
        const b = new FlagBattle(province, duel, -1, 21)
        let prev = b.frame(), drops = 0, hits = 0, expires = 0
        for (let i = 0; i < 60 * FLAG_HZ; i++) {
            b.step()
            const f = b.frame()
            if (f.gust && !prev.gust) {
                drops++
                const d = distance(f.pilots[f.carrier], f.gust)
                expect(d).toBeGreaterThanOrEqual(12)
                expect(d).toBeLessThanOrEqual(16)
                expect(province.tileAt(f.gust.x, f.gust.y)).toBeGreaterThanOrEqual(0)
            }
            f.pilots.forEach((p, j) => {
                const before = prev.pilots[j]
                if (p.pickupKind === "gust" && p.pickupTick !== before.pickupTick) {
                    hits++
                    expect(f.gust).toBeUndefined()
                    expect(distance(prev.gust!, p)).toBeLessThanOrEqual(GUST_RADIUS)
                    expect(p.gustCharges).toBeGreaterThan(0)
                }
                if ((p.gustUntil ?? 0) > (before.gustUntil ?? 0)) {
                    expect(before.gustCharges).toBeGreaterThan(0)
                    expect(p.gustUntil).toBeCloseTo(prev.time + GUST_DURATION)
                }
                if ((before.gustUntil ?? 0) <= prev.time + 1e-9) return
                if (p.spinUntil <= prev.time && province.depth[province.tileAt(before.x, before.y)] > 2) {
                    expect(distance(before, p)).toBeCloseTo(FLAG_RULES.speed * 1.55 * dt)
                }
                if (Math.abs(f.time - before.gustUntil!) < 1e-9) expires++
            })
            prev = f
        }
        expect(drops).toBeGreaterThan(0)
        expect(hits).toBeGreaterThan(0)
        expect(expires).toBeGreaterThan(0)
    })

    it("settles steals, spins and defender credit once per event across a multi-country round", () => {
        const teamOf = [0, 1, 2, 0, 1, 2]
        const battle = new FlagBattle(province, {teams: ["us", "fr", "gb"], teamOf, rules: FLAG_RULES}, -1, 73)
        const held = [0, 0, 0], best = [0, 0, 0]
        let prev = battle.frame(), steals = 0, blocks = 0, clashes = 0, boosts = 0
        for (let tick = 0; tick < FLAG_RULES.roundSeconds * FLAG_HZ; tick++) {
            battle.step()
            const f = battle.frame()
            if (f.carrier < 0) {
                prev = f
                continue
            }
            const team = teamOf[f.carrier]
            held[team]++
            best[team] = Math.max(best[team], f.streak)
            if (f.carrier !== prev.carrier && prev.carrier >= 0) {
                expect(team).not.toBe(teamOf[prev.carrier])
                expect(f.time).toBeGreaterThanOrEqual(prev.safeUntil)
                expect(f.streak).toBe(1)
                expect(f.trail).toEqual([f.hook])
                steals++
            }
            const spun: number[] = []
            f.pilots.forEach((p, i) => {
                if (p.boosted) {
                    boosts++
                    expect(i).not.toBe(f.carrier)
                    expect(p.spinUntil).toBeLessThanOrEqual(f.time)
                }
                if (p.spinUntil > prev.pilots[i].spinUntil) {
                    expect(p.spinUntil - f.time).toBeCloseTo(FLAG_RULES.spin)
                    const previousSpin = prev.pilots[i].spinUntil
                    if (previousSpin) expect(previousSpin + RECOVERY).toBeLessThanOrEqual(f.time + 1e-9)
                    spun.push(i)
                }
            })
            expect(f.pilots[f.carrier].spinUntil).toBeLessThanOrEqual(f.time)
            // The armoured carrier can spin multiple opponents on its own.
            // Away from it, a pair of rivals must have collided with each other.
            if (spun.length === 2 && prev.carrier >= 0 &&
                spun.every(i => distance(prev.pilots[i], prev.pilots[prev.carrier]) > 3)) {
                const [i, j] = spun
                const a = f.pilots[i], b = f.pilots[j]
                expect(teamOf[i]).not.toBe(teamOf[j])
                expect(distance(prev.pilots[i], prev.pilots[j])).toBeLessThanOrEqual(1.65 + 2 * FLAG_RULES.speed * FLAG_RULES.boost * dt)
                expect(distance(a, b)).toBeGreaterThan(0)
                for (const p of [a, b]) expect(province.tileAt(p.x, p.y)).toBeGreaterThanOrEqual(0)
                const defender = spun.find(k => teamOf[k] === teamOf[prev.carrier])
                if (defender === undefined) clashes++
                else {
                    expect(f.pilots[defender].interceptions).toBe(prev.pilots[defender].interceptions + 1)
                    blocks++
                }
            }
            prev = f
        }
        expect(Math.min(steals, boosts, clashes, blocks)).toBeGreaterThan(0)
        expect(prev.pilots.reduce((sum, p) => sum + p.steals, 0)).toBe(steals)
        prev.scores.forEach((score, team) => {
            const interceptions = prev.pilots.reduce((n, p, i) => n + (teamOf[i] === team ? p.interceptions : 0), 0)
            expect(score).toEqual({ticks: held[team], best: best[team], interceptions})
        })
        expect(held[battle.rank()[0]]).toBe(Math.max(...held))
    })
})

describe("Flag Chase bots", () => {
    it("gives a pursuer longer to catch an easier carrier before its next evasive turn", () => {
        function reaction(level: FlagSetup["level"]) {
            const frame = new FlagBattle(province, duel, 0, 3).frame()
            const bots = new FlagBots(province, {...duel, level}, () => 0.5)
            frame.carrier = 1
            bots.steer(frame, 0, 0)
            const p = frame.pilots[1]
            p.want = 10 // Outside the heading range. The next decision will replace it.
            for (let tick = 1; tick <= FLAG_HZ; tick++) {
                frame.time = tick * dt
                bots.steer(frame, 0, tick)
                if (p.want !== 10) return tick
            }
            throw new Error("carrier did not react")
        }
        expect(reaction("easy")).toBeGreaterThan(reaction("normal"))
        expect(reaction("normal")).toBeGreaterThan(reaction("hard"))
    })

    it("replays a seed exactly and gives a simple chase a chance to win", () => {
        function play(seed: number) {
            const rules = {...FLAG_RULES, roundSeconds: 60}
            const battle = new FlagBattle(province, {...duel, rules}, 0, seed)
            const centre = battle.frame().hook
            for (let tick = 0; tick < rules.roundSeconds * FLAG_HZ; tick++) {
                // Correct course five times a second. Chase the hook, then fly
                // straight with a gentle weave and turn home at the coast.
                let want
                if (tick % 6 === 0) {
                    const {pilots, hook, carrier} = battle.frame()
                    const p = pilots[0]
                    const wall = province.tileAt(p.x + Math.cos(p.heading) * 6, p.y + Math.sin(p.heading) * 6) < 0
                    if (carrier !== 0) want = Math.atan2(hook.y - p.y, hook.x - p.x)
                    else if (wall) want = Math.atan2(centre.y - p.y, centre.x - p.x)
                    else want = p.heading + Math.sin(tick * 0.04) * 0.22
                }
                battle.step(want)
            }
            return battle.frame()
        }
        const games = Array.from({length: 12}, (_, seed) => play(seed))
        expect(play(0)).toEqual(games[0])
        expect(games.some(f => f.scores[0].ticks > f.scores[1].ticks)).toBe(true)
        expect(games.some(f => f.scores[0].ticks < f.scores[1].ticks)).toBe(true)
        expect(games.every(f => f.pilots.every(p => p.steals > 0))).toBe(true)
    })
})
