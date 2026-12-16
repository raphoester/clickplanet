import {canActivate, spend} from "./charges.ts"
import {carriedBy, flagsOf} from "./objectives.ts"
import {recovering} from "./autoFire.ts"
import {wrap} from "./motion.ts"
import type {FlagFrame, FlagSetup, Ribbon} from "./types.ts"

// Reserve one route for each carrier and the human. Dispatch the closest
// remaining pilots first. A small switching cost keeps a crossing of two
// ribbons from dragging both packs after the same leader.
export function dispatch(frame: FlagFrame, teamOf: number[], human: number, previous: number[]) {
    const flags = flagsOf(frame)
    const jobs = teamOf.map(() => -1)
    const size = flags.map(() => 0)
    const crews = flags.map(() => new Map<number, number>())
    function assign(i: number, slot: number) {
        jobs[i] = slot
        size[slot]++
        const crew = crews[slot], team = teamOf[i]
        crew.set(team, (crew.get(team) ?? 0) + 1)
    }
    for (const [slot, flag] of flags.entries()) if (flag.carrier >= 0) assign(flag.carrier, slot)
    const pilots = frame.pilots.map((p, i) => {
        const d = flags.map(({hook}) => Math.hypot(p.x - hook.x, p.y - hook.y))
        return {i, d, nearest: i === human ? -1 : Math.min(...d)}
    })
    pilots.sort((a, b) => a.nearest - b.nearest)
    const limit = Math.ceil(pilots.length / flags.length)
    for (const {i, d} of pilots) {
        if (jobs[i] >= 0) continue
        let target = 0, best = Infinity
        for (let slot = 0; slot < flags.length; slot++) {
            const crowded = size[slot] >= limit ? 1000 : 0
            const allies = crews[slot].get(teamOf[i]) ?? 0
            const cost = d[slot] + (i === human ? 0 :
                crowded + 4 * size[slot] + 8 * allies - (previous[i] === slot ? 9 : 0))
            if (cost < best) {
                best = cost
                target = slot
            }
        }
        assign(i, target)
    }
    return jobs
}

// Keep charges until they can change the next encounter. A bot makes one
// choice at a time and uses the same inventory and active-effect checks as a player.
export function useCharge(frame: FlagFrame, flag: Ribbon, setup: FlagSetup, i: number) {
    const {pilots, time} = frame, p = pilots[i]
    if (!p.shieldCharges && !p.gustCharges && !p.fireCharges) return
    const {teamOf} = setup
    const carrying = flag.carrier === i
    let danger = Infinity, linedUp = false
    for (const [j, q] of pilots.entries()) {
        if (teamOf[i] === teamOf[j] || q.spinUntil > time) continue
        const d = Math.hypot(p.x - q.x, p.y - q.y)
        if (!carrying || !carriedBy(frame, j)) danger = Math.min(danger, d)
        if (p.fireCharges && d < 10 && !carriedBy(frame, j) && !recovering(q, time)
            && Math.abs(wrap(Math.atan2(q.y - p.y, q.x - p.x) - p.heading)) < 0.55) linedUp = true
    }
    if (danger < (carrying ? 7 : 5) && canActivate(p, "shield", time) && (!carrying || flag.safeUntil < time + 0.6)) {
        spend(p, "shield", time)
    } else if (linedUp && canActivate(p, "fire", time)) {
        spend(p, "fire", time)
    } else if (canActivate(p, "gust", time)) {
        const d = Math.hypot(flag.hook.x - p.x, flag.hook.y - p.y)
        const behind = Math.abs(wrap(Math.atan2(flag.hook.y - p.y, flag.hook.x - p.x) - p.heading)) < 0.65
        if (carrying ? danger < 10 : d > 5 && d < 25 && behind) spend(p, "gust", time)
    }
}
