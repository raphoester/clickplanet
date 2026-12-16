import {describe, expect, it} from "vitest"
import {Province} from "../loop/province.ts"
import {Pursuit} from "./pursuit.ts"
import {FlagBattle} from "./sim.ts"
import {FLAG_HZ, FLAG_RULES, type FlagFrame, type FlagPilot} from "./types.ts"

const setup = {
    teams: ["fr", "de", "jp"], teamOf: [0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2], rules: FLAG_RULES,
}
const field = new Province({
    angle: 0, originX: 0, originY: 0, aMin: -60, aMax: 60, bMin: -40, bMax: 40, largestOnly: true,
    sample: (_a, _b, x, y) => ({kind: 0, inside: Math.abs(x) < 36 && Math.abs(y) < 30}),
})

function pilot(x: number, y: number, heading = 0): FlagPilot {
    return {x, y, heading, want: heading, side: 0, boosted: false, spinUntil: 0, steals: 0, interceptions: 0}
}

function eastbound(): FlagFrame {
    return {
        time: 4, carrier: 0, hook: {x: 0, y: 0}, halfWidth: 1, safeUntil: 3, streak: 90,
        pilots: [
            pilot(1.55, 0), pilot(-3, 0), pilot(-8, -5), pilot(-8, 5),
            {...pilot(-8, 0), boosted: true}, pilot(-3, 0), pilot(-12, -6), pilot(-16, 5),
            pilot(-4, 0), pilot(-7, 2), pilot(-9, -3), pilot(-9, 6),
        ],
        scores: setup.teams.map(() => ({ticks: 0, interceptions: 0, best: 0})),
        trailCount: 30, trail: Array.from({length: 30}, (_, i) => ({x: (i - 29) * 0.35, y: 0})),
    }
}

describe("coordinated Flag Chase practice", () => {
    it("leaves a human in the wake and splits the other attackers across both sides", () => {
        const f = eastbound(), plan = new Pursuit(field, setup)
        plan.plan(f, 4, 0)
        expect(plan.target(f, 4, 0)).toBeUndefined()
        const wings = [5, 6, 7].map(i => plan.target(f, i, 0)!)
        expect(wings.every(p => p.x > f.hook.x)).toBe(true)
        expect(wings[1].y).toBeLessThan(-5)
        expect(wings[2].y).toBeGreaterThan(5)
        expect(new Set(wings.map(p => p.y)).size).toBe(3)
        f.pilots[4].spinUntil = f.time + 0.5
        f.pilots[4].boosted = false
        plan.plan(f, 4, FLAG_HZ)
        expect(plan.target(f, 5, 0)).toBeUndefined()
    })

    it("meets a future hook from the side without reading the carrier's next input", () => {
        const f = eastbound(), plan = new Pursuit(field, setup)
        f.pilots[7] = pilot(8, 7.8, -Math.PI / 2)
        plan.plan(f, 4, 0)
        const target = plan.target(f, 7, 0)!
        expect(target.x).toBeCloseTo(0.75 * FLAG_RULES.speed)
        expect(target.y).toBeCloseTo(0)
        f.pilots[0].want = Math.PI
        plan.plan(f, 4, 5)
        expect(plan.target(f, 7, 0)).toEqual(target)
        f.safeUntil = f.time + 1
        expect(plan.target(f, 7, 0)!.y).toBeGreaterThan(5)
    })

    it("uses a visible bend to bet on a different exit and turns before the coast", () => {
        const f = eastbound(), plan = new Pursuit(field, setup)
        plan.plan(f, 4, 0)
        const straight = plan.target(f, 7, 0)!
        f.trail = f.trail.map(({x}) => ({x, y: x * 0.35}))
        plan.plan(f, 4, 5)
        expect(plan.target(f, 7, 0)!.y).toBeLessThan(straight.y)
        f.trail = f.trail.map(({x}) => ({x: x + 32, y: 0}))
        f.hook.x = 32
        f.pilots[0].x += 32
        plan.plan(f, 4, 10)
        const inland = plan.target(f, 7, 0)!
        expect(field.tileAt(inland.x, inland.y)).toBeGreaterThanOrEqual(0)
        expect(Math.abs(inland.y)).toBeGreaterThan(2)
    })

    it("pulls the threatened escort back across the cloth while the opposite side stays open", () => {
        const f = eastbound(), plan = new Pursuit(field, setup)
        f.pilots[7] = pilot(5.25, 5.25, -Math.PI / 2)
        plan.plan(f, -1, 0)
        expect(plan.target(f, 3, 0)!.y).toBeCloseTo(0)
        expect(plan.target(f, 2, 0)!.y).toBeLessThan(-4)
        f.pilots[7].heading = Math.PI / 2
        expect(plan.target(f, 3, 0)!.y).toBeGreaterThan(4)
    })

    it("spreads steals across pilots and keeps the three teams from repeatedly spinning in the tail", () => {
        const battle = new FlagBattle(field, setup, -1, 73)
        let f = battle.frame(), spins = 0, repeats = 0, stealsFromAhead = 0
        const history: FlagFrame[] = []
        for (let i = 0; i < FLAG_HZ * FLAG_RULES.roundSeconds; i++) {
            history.push(f)
            if (history.length > 24) history.shift()
            battle.step()
            const prev = f
            f = battle.frame()
            f.pilots.forEach((p, j) => {
                const end = prev.pilots[j].spinUntil
                if (p.spinUntil <= end) return
                spins++
                if (end > 0 && f.time - end < 2.5) repeats++
            })
            if (f.carrier === prev.carrier || prev.carrier < 0) continue
            const earlier = history[0]
            const leader = earlier.pilots[earlier.carrier], thief = earlier.pilots[f.carrier]
            if ((thief.x - leader.x) * Math.cos(leader.heading) + (thief.y - leader.y) * Math.sin(leader.heading) > 0) stealsFromAhead++
        }
        expect(f.pilots.filter(p => p.steals > 0).length).toBeGreaterThanOrEqual(8)
        expect(stealsFromAhead).toBeGreaterThan(2)
        expect(repeats).toBeLessThan(spins / 3)
        expect(f.scores.every(s => s.interceptions > 0 && s.ticks > 0)).toBe(true)
    })
})
